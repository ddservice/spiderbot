package services

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"spider-bot/internal/database"
)

// Activity profile: what the system already knows about this device.
//
// A single record says where someone was once. A profile says when they are
// usually online, how long they stayed, which networks they move between, and how
// consistent their device is — the difference between a hit and a subject.
//
// Everything here is derived from records the system already holds; no new source
// and no new permission.

// ActivityProfile summarises a device across visits.
type ActivityProfile struct {
	Visits      int
	FirstSeen   time.Time
	LastSeen    time.Time
	SpanDays    int
	PeakHour    int      // 0-23, the hour they most often appear
	HourBuckets []string // "18:00-21:00" style, top two windows
	Networks    []string // ISP names seen for this device
	Cities      []string // cities from IP or GPS
	AvgAccuracy float64  // mean GPS accuracy where reported
}

// HasData reports whether a profile is worth printing.
func (p ActivityProfile) HasData() bool {
	return p.Visits > 1
}

// Lines renders the profile for the report.
func (p ActivityProfile) Lines() []string {
	if !p.HasData() {
		return nil
	}

	out := []string{fmt.Sprintf("- ประวัติอุปกรณ์: เข้าชม %d ครั้ง ในช่วง %d วัน",
		p.Visits, p.SpanDays)}

	if p.LastSeen.After(p.FirstSeen) {
		out = append(out, fmt.Sprintf("  ครั้งแรก %s · ล่าสุด %s",
			p.FirstSeen.Format("02/01 15:04"), p.LastSeen.Format("02/01 15:04")))
	}

	if len(p.HourBuckets) > 0 {
		out = append(out, "- ช่วงเวลาที่มักใช้งาน: "+strings.Join(p.HourBuckets, ", "))
	}
	if len(p.Networks) > 1 {
		out = append(out, "- เครือข่ายที่เคยใช้: "+strings.Join(p.Networks, ", "))
	}
	if len(p.Cities) > 1 {
		out = append(out, "- พื้นที่ที่เคยพบ: "+strings.Join(p.Cities, ", "))
	}
	return out
}

// ActivityProfileFor builds the profile for the device behind a record.
//
// The match is on the model fingerprint, the same key entity linkage uses: it is
// stable across visits, while the raw device_info blob is not.
func ActivityProfileFor(recordID, campaignID, deviceJSON string) ActivityProfile {
	profile := ActivityProfile{}
	if database.DB == nil {
		return profile
	}

	fp := deviceFingerprint(deviceJSON)
	if fp == "" {
		return profile
	}

	rows, err := database.DB.Query(
		`SELECT CAST(created_at AS TEXT),
		        COALESCE(CAST(location AS TEXT), '{}'),
		        COALESCE(CAST(gps_data AS TEXT), '{}')
		   FROM data_records
		  WHERE campaign_id = ? AND device_info LIKE ?
		  ORDER BY created_at ASC LIMIT 200`,
		campaignID, "%"+fp+"%",
	)
	if err != nil {
		return profile
	}
	defer rows.Close()

	hourCount := make([]int, 24)
	networkSeen := map[string]bool{}
	citySeen := map[string]bool{}
	accSum, accCount := 0.0, 0

	for rows.Next() {
		var createdStr, locStr, gpsStr string
		if rows.Scan(&createdStr, &locStr, &gpsStr) != nil {
			continue
		}
		when := parseRecordTime(createdStr)
		if when.IsZero() {
			continue
		}

		profile.Visits++
		if profile.FirstSeen.IsZero() || when.Before(profile.FirstSeen) {
			profile.FirstSeen = when
		}
		if when.After(profile.LastSeen) {
			profile.LastSeen = when
		}
		hourCount[when.Hour()]++

		if isp := jsonString(locStr, "isp"); isp != "" {
			networkSeen[isp] = true
		}
		if city := jsonString(locStr, "city"); city != "" {
			citySeen[city] = true
		} else if city := jsonString(locStr, "region"); city != "" {
			citySeen[city] = true
		}

		if acc := jsonFloat(gpsStr, "accuracy"); acc > 0 {
			accSum += acc
			accCount++
		}
	}
	if err := rows.Err(); err != nil {
		return profile
	}

	if !profile.FirstSeen.IsZero() && !profile.LastSeen.IsZero() {
		span := profile.LastSeen.Sub(profile.FirstSeen).Hours() / 24
		profile.SpanDays = int(span) + 1
	}
	if accCount > 0 {
		profile.AvgAccuracy = accSum / float64(accCount)
	}

	profile.PeakHour = busiestHour(hourCount)
	profile.HourBuckets = busiestWindows(hourCount)
	profile.Networks = topKeys(networkSeen, 3)
	profile.Cities = topKeys(citySeen, 3)

	return profile
}

// busiestHour returns the hour with the most visits.
func busiestHour(counts []int) int {
	best, bestVal := 0, -1
	for h, c := range counts {
		if c > bestVal {
			best, bestVal = h, c
		}
	}
	return best
}

// busiestWindows groups the day into four windows and returns the two that saw the
// most activity. Windows read better than a bare hour in a chat message.
func busiestWindows(counts []int) []string {
	type window struct {
		label string
		total int
	}
	windows := []window{
		{"06:00–11:59", counts[6] + counts[7] + counts[8] + counts[9] + counts[10] + counts[11]},
		{"12:00–17:59", counts[12] + counts[13] + counts[14] + counts[15] + counts[16] + counts[17]},
		{"18:00–23:59", counts[18] + counts[19] + counts[20] + counts[21] + counts[22] + counts[23]},
		{"00:00–05:59", counts[0] + counts[1] + counts[2] + counts[3] + counts[4] + counts[5]},
	}
	sort.SliceStable(windows, func(i, j int) bool { return windows[i].total > windows[j].total })

	out := make([]string, 0, 2)
	for _, w := range windows {
		if w.total == 0 || len(out) >= 2 {
			break
		}
		out = append(out, fmt.Sprintf("%s (%d ครั้ง)", w.label, w.total))
	}
	return out
}

// topKeys returns up to n keys, sorted for stable output.
func topKeys(set map[string]bool, n int) []string {
	keys := make([]string, 0, len(set))
	for k := range set {
		if strings.TrimSpace(k) != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	if len(keys) > n {
		keys = keys[:n]
	}
	return keys
}

// jsonString reads a string field out of a JSON blob without failing the caller.
func jsonString(blob, key string) string {
	needle := `"` + key + `":"`
	idx := strings.Index(blob, needle)
	if idx < 0 {
		return ""
	}
	rest := blob[idx+len(needle):]
	end := strings.Index(rest, `"`)
	if end <= 0 {
		return ""
	}
	return rest[:end]
}

// jsonFloat reads a numeric field out of a JSON blob.
func jsonFloat(blob, key string) float64 {
	needle := `"` + key + `":`
	idx := strings.Index(blob, needle)
	if idx < 0 {
		return 0
	}
	rest := strings.TrimLeft(blob[idx+len(needle):], " ")
	end := 0
	for end < len(rest) {
		c := rest[end]
		if (c >= '0' && c <= '9') || c == '.' || c == '-' {
			end++
			continue
		}
		break
	}
	if end == 0 {
		return 0
	}
	var v float64
	fmt.Sscanf(rest[:end], "%g", &v)
	return v
}
