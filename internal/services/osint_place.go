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

// Place intelligence: turning a coordinate into something a person recognises.
//
// A latitude and longitude is data. "อยู่ใกล้ตลาดบางแค 240 ม." is information an
// operator can act on — it places the victim in a specific neighbourhood, which is
// what the competitor's single address line never quite does.
//
// Two free sources, both optional at runtime:
//   - OpenStreetMap Nominatim for the structured address (already used)
//   - Overpass API for nearby landmarks (new here)
//
// Both are rate-limited and cached, and neither failure may cost the report.

// poiTranslations maps OSM tags to the Thai word a reader expects. Only tags that
// show up in Thai neighbourhoods are listed; anything else falls back to the raw
// tag, which is still readable to someone who knows OSM.
var poiTranslations = map[string]string{
	"school": "โรงเรียน", "university": "มหาวิทยาลัย", "college": "วิทยาลัย",
	"hospital": "โรงพยาบาล", "clinic": "คลินิก", "pharmacy": "ร้านขายยา",
	"marketplace": "ตลาด", "supermarket": "ซูเปอร์มาร์เก็ต", "convenience": "ร้านสะดวกซื้อ",
	"restaurant": "ร้านอาหาร", "cafe": "คาเฟ่", "fast_food": "ร้านฟาสต์ฟู้ด",
	"bank": "ธนาคาร", "atm": "ตู้ ATM", "fuel": "ปั๊มน้ำมัน",
	"temple": "วัด", "place_of_worship": "ศาสนสถาน", "mosque": "มัสยิด",
	"police": "สถานีตำรวจ", "fire_station": "สถานีดับเพลิง",
	"bus_station": "สถานีขนส่ง", "train_station": "สถานีรถไฟ",
	"parking": "ที่จอดรถ", "hotel": "โรงแรม", "guest_house": "เกสต์เฮาส์",
	"apartment": "อพาร์ตเมนต์", "residential": "ที่พักอาศัย",
	"office": "สำนักงาน", "industrial": "โรงงาน", "construction": "พื้นที่ก่อสร้าง",
	"park": "สวนสาธารณะ", "playground": "สนามเด็กเล่น", "stadium": "สนามกีฬา",
	"government": "หน่วยงานราชการ", "post_office": "ไปรษณีย์",
	"library": "ห้องสมุด", "cinema": "โรงหนัง", "mall": "ห้างสรรพสินค้า",
	"doctors": "คลินิกแพทย์", "dentist": "ทันตกรรม",
}

// POI is one nearby landmark.
type POI struct {
	Name     string  `json:"name"`
	Kind     string  `json:"kind"`
	KindThai string  `json:"kind_th"`
	Distance float64 `json:"distance_m"`
}

// Describe renders one landmark for the report.
func (p POI) Describe() string {
	label := p.KindThai
	if label == "" {
		label = p.Kind
	}
	name := strings.TrimSpace(p.Name)
	switch {
	case name != "" && label != "":
		return fmt.Sprintf("%s (%s) · %s", name, label, formatMeters(p.Distance))
	case name != "":
		return fmt.Sprintf("%s · %s", name, formatMeters(p.Distance))
	case label != "":
		return fmt.Sprintf("%s · %s", label, formatMeters(p.Distance))
	default:
		return formatMeters(p.Distance)
	}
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
	poiGap     = 1100 * time.Millisecond
	poiRadius  = 500 // metres
	poiMaxKeep = 4
)

// SetOverpassURL points the POI lookup at a different Overpass instance (tests use
// a local handler; self-hosting avoids the public instance's rate limits).
func (g *GeoService) SetOverpassURL(u string) {
	if strings.TrimSpace(u) != "" {
		g.overpassURL = u
	}
}

// NearbyPOI returns the closest landmarks around a coordinate.
//
// Overpass is a shared public resource, so this is throttled to roughly one call
// per second, cached for six hours on a ~100 m grid, and gives up after a short
// timeout. A failure returns nil and the report simply omits the line — a landmark
// list is a bonus, never a dependency.
func (g *GeoService) NearbyPOI(lat, lng float64) []POI {
	if g == nil || lat == 0 || lng == 0 {
		return nil
	}
	endpoint := g.overpassURL
	if endpoint == "" {
		endpoint = "https://overpass-api.de/api/interpreter"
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

	query := fmt.Sprintf(`[out:json][timeout:8];
(
  node(around:%d,%.6f,%.6f)[amenity];
  node(around:%d,%.6f,%.6f)[shop];
  node(around:%d,%.6f,%.6f)[tourism];
  way(around:%d,%.6f,%.6f)[amenity];
);
out center tags %d;`,
		poiRadius, lat, lng,
		poiRadius, lat, lng,
		poiRadius, lat, lng,
		poiRadius, lat, lng,
		poiMaxKeep*3)

	form := url.Values{}
	form.Set("data", query)

	client := g.client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}

	resp, err := client.PostForm(endpoint, form)
	if err != nil {
		poiMu.Lock()
		poiCache[key] = &poiCacheEntry{pois: nil, expires: time.Now().Add(15 * time.Minute)}
		poiMu.Unlock()
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}

	var body struct {
		Elements []struct {
			Lat    float64                     `json:"lat"`
			Lon    float64                     `json:"lon"`
			Center *struct{ Lat, Lon float64 } `json:"center"`
			Tags   map[string]string           `json:"tags"`
		} `json:"elements"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil
	}

	pois := make([]POI, 0, len(body.Elements))
	for _, el := range body.Elements {
		elLat, elLng := el.Lat, el.Lon
		if el.Center != nil && (elLat == 0 || elLng == 0) {
			elLat, elLng = el.Center.Lat, el.Center.Lon
		}
		if elLat == 0 || elLng == 0 {
			continue
		}
		name := el.Tags["name:th"]
		if name == "" {
			name = el.Tags["name"]
		}
		kind := el.Tags["amenity"]
		if kind == "" {
			kind = el.Tags["shop"]
		}
		if kind == "" {
			kind = el.Tags["tourism"]
		}
		if kind == "" {
			continue
		}
		pois = append(pois, POI{
			Name:     name,
			Kind:     kind,
			KindThai: poiTranslations[kind],
			Distance: haversineKm(lat, lng, elLat, elLng) * 1000,
		})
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

// formatMeters keeps distances short and honest (metres under 1 km).
func formatMeters(m float64) string {
	if m < 1000 {
		return strconv.Itoa(int(m)+1) + " ม."
	}
	return strconv.FormatFloat(m/1000, 'f', 1, 64) + " กม."
}
