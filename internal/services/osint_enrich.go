package services

import (
	"context"
	"net"
	"strings"
	"time"

	"spider-bot/internal/database"
)

// ReverseDNS resolves the PTR record for an address.
//
// This is the cheapest way to tell a home line from a hosting box: a residential
// ISP usually has no PTR or one that names the provider
// ("ppp-49-228-1-5.revip.asianet.co.th"), while a server names the provider and
// region ("ec2-13-54-1-2.ap-southeast-1.compute.amazonaws.com"). That distinction
// is what "is this a real person or a box?" comes down to.
func (s *GeoService) ReverseDNS(ip string) string {
	ip = strings.TrimSpace(ip)
	if ip == "" || net.ParseIP(ip) == nil {
		return ""
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	names, err := net.DefaultResolver.LookupAddr(ctx, ip)
	if err != nil || len(names) == 0 {
		return ""
	}
	name := strings.TrimSuffix(names[0], ".")
	return name
}

// PTRHostKind classifies the PTR name.
func PTRHostKind(ptr string) string {
	if ptr == "" {
		return ""
	}
	lower := strings.ToLower(ptr)

	hosting := []string{
		"compute.amazonaws", "amazonaws", "googleusercontent", "1e100.net",
		"azure", "cloudapp", "digitalocean", "linode", "vultr", "hetzner",
		"ovh", "scaleway", "oraclecloud", "alibabacloud", "tencent",
		"colocation", "datacenter", "server", "vps", "hosting", "dedicated",
	}
	for _, h := range hosting {
		if strings.Contains(lower, h) {
			return "โฮสต์/ศูนย์ข้อมูล"
		}
	}

	residential := []string{
		"ppp", "dsl", "adsl", "fttx", "fiber", "broadband", "dynamic",
		"pool", "dhcp", "static", "dial", "mobile", "3g", "4g", "5g",
		"ais", "true", "dtac", "3bb", "tot", "cat", "finnix", "inet",
	}
	for _, r := range residential {
		if strings.Contains(lower, r) {
			return "ผู้ใช้ทั่วไป/ISP"
		}
	}

	return "ไม่ระบุ"
}

// EntityLinkFor counts how often this device, IP and phone have been seen, and
// which other campaigns they connect to.
//
// A single record is a data point. The same fingerprint arriving four times across
// three campaigns is a person, and that is the difference between a log and
// intelligence — the same reasoning Maltego applies to entities, done over data we
// already hold instead of external sources.
func EntityLinkFor(recordID, campaignID, ipAddr, deviceJSON, formData string) EntityLink {
	link := EntityLink{}
	if database.DB == nil {
		return link
	}

	// Same device: compare a stable subset of the fingerprint, not the whole blob,
	// because the blob carries per-visit noise (battery, timestamps).
	fp := deviceFingerprint(deviceJSON)
	if fp != "" {
		database.DB.QueryRow(
			`SELECT COUNT(*) FROM data_records
			  WHERE campaign_id = ? AND device_info LIKE ? AND id <> ?`,
			campaignID, "%"+fp+"%", recordID,
		).Scan(&link.SameDeviceRecords)
	}

	if ipAddr != "" {
		database.DB.QueryRow(
			"SELECT COUNT(*) FROM data_records WHERE CAST(ip_address AS TEXT) = ? AND id <> ?",
			ipAddr, recordID,
		).Scan(&link.SameIPRecords)
	}

	if phone := phoneFromFormData(formData); phone != "" {
		database.DB.QueryRow(
			"SELECT COUNT(*) FROM data_records WHERE form_data LIKE ? AND id <> ?",
			"%"+phone+"%", recordID,
		).Scan(&link.SamePhoneRecords)
	}

	// Other campaigns this IP touched: the strongest link between cases.
	if ipAddr != "" {
		rows, err := database.DB.Query(
			`SELECT DISTINCT c.name FROM data_records d
			   JOIN campaigns c ON c.id = d.campaign_id
			  WHERE CAST(d.ip_address AS TEXT) = ? AND d.campaign_id <> ?
			  ORDER BY c.name LIMIT 5`,
			ipAddr, campaignID,
		)
		if err == nil {
			// Closed before returning rather than deferred: SQLite has one
			// connection, and leaving rows open here blocks later queries.
			for rows.Next() {
				var name string
				if rows.Scan(&name) == nil && name != "" {
					link.Campaigns = append(link.Campaigns, name)
				}
			}
			rows.Close()
		}
	}

	link.ReturnVisitor = link.SameDeviceRecords > 0 || link.SameIPRecords > 0
	return link
}

// deviceFingerprint pulls the stable identifiers out of device_info so two visits
// from the same handset match even though the raw blob differs.
func deviceFingerprint(deviceJSON string) string {
	probe := deviceJSON
	// The model line is the most reliable match for a handset; fall back to the
	// platform string when the model is unknown.
	for _, key := range []string{`"model":"`, `"platform":"`} {
		idx := strings.Index(probe, key)
		if idx < 0 {
			continue
		}
		rest := probe[idx+len(key):]
		end := strings.Index(rest, `"`)
		if end <= 0 {
			continue
		}
		value := rest[:end]
		if value != "" && value != "unknown" && value != "ไม่ทราบ" {
			return value
		}
	}
	return ""
}

// phoneFromFormData extracts a phone-like value from the captured form JSON.
func phoneFromFormData(formData string) string {
	if !strings.Contains(formData, "phone") && !strings.Contains(formData, "tel") {
		return ""
	}
	idx := strings.Index(formData, `"phone":"`)
	if idx < 0 {
		idx = strings.Index(formData, `"tel":"`)
	}
	if idx < 0 {
		return ""
	}
	rest := formData[idx:]
	start := strings.Index(rest, `:"`) + 2
	rest = rest[start:]
	end := strings.Index(rest, `"`)
	if end <= 0 {
		return ""
	}
	raw := onlyDigits(rest[:end])
	if len(raw) < 9 {
		return ""
	}
	return raw
}
