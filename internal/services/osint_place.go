package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Nearby landmarks.
//
// A coordinate is data; "อยู่ใกล้วัดหัวลำโพง 240 ม." places the victim in a
// neighbourhood an operator recognises.
//
// The first implementation used Overpass, which had to be abandoned: overpass-api.de
// permanently banned this server's address, overpass.kumi.systems stopped answering,
// and overpass.private.coffee returns a broken-backend error. The public instances of
// a shared volunteer service are not something a production feature should depend on.
//
// Wikipedia's GeoSearch is used instead. It is a long-running public API with a
// generous rate budget, it returns *notable* places rather than every shop (which is
// what makes a landmark useful), and it carries Thai titles from th.wikipedia, so the
// report reads naturally without a translation table.

// POI is one nearby landmark.
type POI struct {
	Name     string  `json:"name"`
	Kind     string  `json:"kind"`
	KindThai string  `json:"kind_th"`
	Distance float64 `json:"distance_m"`
}

// Describe renders one landmark for the report.
func (p POI) Describe() string {
	name := strings.TrimSpace(p.Name)
	kind := strings.TrimSpace(p.KindThai)
	switch {
	case name != "" && kind != "":
		return fmt.Sprintf("%s (%s) · %s", name, kind, formatMeters(p.Distance))
	case name != "":
		return fmt.Sprintf("%s · %s", name, formatMeters(p.Distance))
	case kind != "":
		return fmt.Sprintf("%s · %s", kind, formatMeters(p.Distance))
	default:
		return formatMeters(p.Distance)
	}
}

// landmarkKinds classifies a place by what its name says. Wikipedia has no amenity
// tag, but Thai landmark names are explicit about what they are.
var landmarkKinds = []struct {
	Needles []string
	Kind    string
}{
	{[]string{"วัด", "วรวิหาร", "อาราม"}, "วัด"},
	{[]string{"มัสยิด", "สุเหร่า"}, "มัสยิด"},
	{[]string{"ศาลเจ้า", "ศาลหลักเมือง"}, "ศาลเจ้า"},
	{[]string{"โบสถ์", "คริสตจักร"}, "โบสถ์"},
	{[]string{"โรงเรียน", "วิทยาลัย", "มหาวิทยาลัย", "สถาบัน"}, "สถานศึกษา"},
	{[]string{"โรงพยาบาล", "ศูนย์การแพทย์", "คลินิก"}, "โรงพยาบาล"},
	{[]string{"สถานี", "สถานีรถไฟ", "สถานีขนส่ง", "MRT", "BTS", "รถไฟฟ้า"}, "สถานี"},
	{[]string{"สนามบิน", "ท่าอากาศยาน"}, "สนามบิน"},
	{[]string{"ห้าง", "เซ็นทรัล", "สยาม", "เทอร์มินัล", "พลาซ่า", "มาร์เก็ต", "ตลาด"}, "ห้าง/ตลาด"},
	{[]string{"โรงแรม", "โฮเทล"}, "โรงแรม"},
	{[]string{"สวน", "อุทยาน"}, "สวนสาธารณะ"},
	{[]string{"สนามกีฬา", "สนามฟุตบอล", "สนามหลวง"}, "สนามกีฬา"},
	{[]string{"ธนาคาร", "การไฟฟ้า", "การประปา", "ไปรษณีย์", "ที่ว่าการ", "ศาลากลาง", "สำนักงาน"}, "หน่วยงาน"},
	{[]string{"สะพาน"}, "สะพาน"},
	{[]string{"แม่น้ำ", "คลอง", "ทะเลสาบ", "อ่างเก็บน้ำ"}, "แหล่งน้ำ"},
	{[]string{"ภูเขา", "ดอย", "เขา"}, "ภูเขา"},
	{[]string{"หาด", "ชายหาด", "เกาะ"}, "ชายหาด/เกาะ"},
	{[]string{"อนุสาวรีย์", "อนุสรณ์"}, "อนุสาวรีย์"},
	{[]string{"พิพิธภัณฑ์", "หอศิลป์"}, "พิพิธภัณฑ์"},
}

// ClassifyLandmark infers what a named place is from its title.
func ClassifyLandmark(title string) string {
	for _, entry := range landmarkKinds {
		for _, needle := range entry.Needles {
			if strings.Contains(title, needle) {
				return entry.Kind
			}
		}
	}
	return ""
}

type poiCacheEntry struct {
	pois    []POI
	expires time.Time
}

var (
	poiMu    sync.Mutex
	poiCache = map[string]*poiCacheEntry{}
	poiLast  time.Time
)

const (
	poiTTL     = 6 * time.Hour
	poiGap     = 600 * time.Millisecond
	poiRadius  = 1200 // metres: wide enough to always find something
	poiMaxKeep = 4
)

// SetOverpassURL is kept for compatibility with existing call sites; the landmark
// lookup no longer uses Overpass. Passing a value has no effect beyond allowing a
// proxy to be injected for the Wikipedia endpoint via SetLandmarkBaseURL.
func (g *GeoService) SetOverpassURL(u string) {
	// Deprecated: landmarks now come from Wikipedia GeoSearch.
	_ = u
}

// SetLandmarkBaseURL points the landmark lookup at a different Wikipedia host (tests
// use a local handler).
func (g *GeoService) SetLandmarkBaseURL(u string) {
	if strings.TrimSpace(u) != "" {
		g.landmarkURL = u
	}
}

// geoResult is one row from the GeoSearch list.
type geoResult struct {
	Title string  `json:"title"`
	Lat   float64 `json:"lat"`
	Lon   float64 `json:"lon"`
	Dist  float64 `json:"dist"`
}

// NearbyPOI returns the closest notable places around a coordinate.
//
// Thai Wikipedia is asked first because its titles are what a Thai reader expects;
// English supplies the large landmarks that have no Thai article. Each source is
// throttled, cached for six hours on a ~100 m grid, and failure returns nil — a
// landmark list is a bonus, never a dependency of the report.
func (g *GeoService) NearbyPOI(lat, lng float64) []POI {
	if g == nil || lat == 0 || lng == 0 {
		return nil
	}

	key := fmt.Sprintf("%.3f,%.3f", lat, lng)
	poiMu.Lock()
	if e, ok := poiCache[key]; ok && time.Now().Before(e.expires) {
		pois := e.pois
		poiMu.Unlock()
		return pois
	}
	if wait := poiGap - time.Since(poiLast); wait > 0 {
		poiMu.Unlock()
		time.Sleep(wait)
		poiMu.Lock()
	}
	poiLast = time.Now()
	poiMu.Unlock()

	collected := map[string]POI{}

	for _, lang := range []string{"th", "en"} {
		if len(collected) >= poiMaxKeep {
			break
		}
		for _, r := range g.wikiGeoSearch(lang, lat, lng) {
			title := strings.TrimSpace(r.Title)
			if title == "" {
				continue
			}
			// Skip administrative areas: "เขตบางรัก" is not a landmark.
			if isAdminArea(title) {
				continue
			}
			if _, seen := collected[title]; seen {
				continue
			}
			dist := r.Dist
			if dist == 0 && (r.Lat != 0 || r.Lon != 0) {
				dist = haversineKm(lat, lng, r.Lat, r.Lon) * 1000
			}
			collected[title] = POI{
				Name:     title,
				Kind:     "wikipedia",
				KindThai: ClassifyLandmark(title),
				Distance: dist,
			}
		}
	}

	pois := make([]POI, 0, len(collected))
	for _, p := range collected {
		pois = append(pois, p)
	}
	if len(pois) == 0 {
		// Cache the miss briefly so a dead upstream is not retried on every report,
		// and return nil rather than an empty slice: the caller prints nothing.
		poiMu.Lock()
		poiCache[key] = &poiCacheEntry{pois: nil, expires: time.Now().Add(15 * time.Minute)}
		poiMu.Unlock()
		return nil
	}

	sort.Slice(pois, func(i, j int) bool { return pois[i].Distance < pois[j].Distance })
	if len(pois) > poiMaxKeep {
		pois = pois[:poiMaxKeep]
	}

	poiMu.Lock()
	poiCache[key] = &poiCacheEntry{pois: pois, expires: time.Now().Add(poiTTL)}
	poiMu.Unlock()

	return pois
}

// wikiGeoSearch performs one GeoSearch request.
func (g *GeoService) wikiGeoSearch(lang string, lat, lng float64) []geoResult {
	base := g.landmarkURL
	if base == "" {
		base = fmt.Sprintf("https://%s.wikipedia.org/w/api.php", lang)
	} else {
		base = strings.ReplaceAll(base, "{lang}", lang)
	}

	q := url.Values{}
	q.Set("action", "query")
	q.Set("list", "geosearch")
	q.Set("gscoord", fmt.Sprintf("%.6f|%.6f", lat, lng))
	q.Set("gsradius", strconv.Itoa(poiRadius))
	q.Set("gslimit", "10")
	q.Set("format", "json")

	client := g.client
	if client == nil {
		client = &http.Client{Timeout: 8 * time.Second}
	}

	req, err := http.NewRequest("GET", base+"?"+q.Encode(), nil)
	if err != nil {
		return nil
	}
	req.Header.Set("User-Agent", "SpiderBot-FishingV5/5.0 (id-verifyth.com)")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}

	var body struct {
		Query struct {
			GeoSearch []geoResult `json:"geosearch"`
		} `json:"query"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil
	}
	return body.Query.GeoSearch
}

// isAdminArea filters out results that are an administrative region rather than a
// place someone would name as a landmark.
func isAdminArea(title string) bool {
	// Thai administrative words lead the name ("เขตบางรัก"); English ones trail it
	// ("Bang Rak District"). Both shapes have to be matched or half the world slips
	// through.
	thaiPrefixes := []string{
		"จังหวัด", "อำเภอ", "ตำบล", "แขวง", "เขต", "เทศบาล", "องค์การบริหาร",
	}
	for _, needle := range thaiPrefixes {
		if strings.HasPrefix(title, needle) {
			return true
		}
	}

	enSuffixes := []string{
		"District", "Province", "Subdistrict", "Amphoe", "Tambon", "Prefecture",
	}
	lower := strings.ToLower(title)
	for _, needle := range enSuffixes {
		if strings.HasSuffix(lower, strings.ToLower(needle)) {
			return true
		}
	}
	return false
}

// formatMeters keeps distances short and honest (metres under 1 km).
func formatMeters(m float64) string {
	if m < 1000 {
		return strconv.Itoa(int(m)+1) + " ม."
	}
	return strconv.FormatFloat(m/1000, 'f', 1, 64) + " กม."
}
