package services

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// GeoService performs server-side geolocation enrichment:
//   - LookupIP: IP → country/region/city/ISP/ASN/IP-type (ip-api.com, free tier)
//   - ReverseGeocodeAddress: GPS coordinates → street-level address (Nominatim/OSM)
//
// Both are best-effort: failures degrade gracefully to "unknown" so the victim
// flow and record inserts are never blocked. Results are cached in-process to
// respect the free-tier rate limits (ip-api: 45 req/min, Nominatim: 1 req/s).
type GeoService struct {
	geoIPURL     string // e.g. "http://ip-api.com/json/"
	nominatimURL string // e.g. "https://nominatim.openstreetmap.org/reverse"
	landmarkURL  string // e.g. "https://th.wikipedia.org/w/api.php" ({lang} templated)
	client       *http.Client

	ipMu    sync.Mutex
	ipCache map[string]*ipCacheEntry

	addrMu    sync.Mutex
	addrCache map[string]*addrCacheEntry

	// addrStructCache keeps the parsed breakdown so the report never pays for a
	// second Nominatim call to get the parts of an address it already resolved.
	addrStructCache map[string]*addrStructCacheEntry

	nomMu   sync.Mutex
	nomLast time.Time
}

type ipCacheEntry struct {
	geo     *IPLocation
	expires time.Time
}

type addrStructCacheEntry struct {
	addr    StructuredAddress
	expires time.Time
}

type addrCacheEntry struct {
	address string
	expires time.Time
}

const (
	ipCacheTTL     = 24 * time.Hour
	ipFailCacheTTL = 5 * time.Minute
	addrCacheTTL   = 30 * 24 * time.Hour
	nominatimGap   = 1100 * time.Millisecond // OSM policy: max 1 request/second
)

// IPLocation holds IP-derived geolocation/network facts.
type IPLocation struct {
	Status      string
	Country     string
	CountryCode string
	Region      string
	City        string
	ISP         string
	Org         string
	ASN         string
	ASName      string
	Mobile      bool
	Proxy       bool
	Hosting     bool
	Timezone    string
	Lat         float64
	Lon         float64
	Query       string
	Source      string
}

// NewGeoService builds a GeoService from config. Empty URLs fall back to the
// free public endpoints (ip-api.com free tier is HTTP-only; Nominatim/OSM).
func NewGeoService(geoIPURL, nominatimURL string) *GeoService {
	if strings.TrimSpace(geoIPURL) == "" {
		geoIPURL = "http://ip-api.com/json/"
	}
	if strings.TrimSpace(nominatimURL) == "" {
		nominatimURL = "https://nominatim.openstreetmap.org/reverse"
	}
	return &GeoService{
		geoIPURL:        strings.TrimRight(geoIPURL, "/"),
		nominatimURL:    strings.TrimRight(nominatimURL, "/"),
		client:          &http.Client{Timeout: 6 * time.Second},
		ipCache:         map[string]*ipCacheEntry{},
		addrCache:       map[string]*addrCacheEntry{},
		addrStructCache: map[string]*addrStructCacheEntry{},
	}
}

// LookupIP resolves a public IP to geographic/network information.
// Private/loopback addresses are reported without any network call.
func (g *GeoService) LookupIP(ip string) (*IPLocation, error) {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return nil, fmt.Errorf("empty ip")
	}

	// INET columns return addresses with a CIDR suffix (e.g. "1.2.3.4/32").
	// Strip it so the geolocation APIs receive a bare address.
	if idx := strings.IndexByte(ip, '/'); idx >= 0 {
		ip = ip[:idx]
	}

	if isPrivateIP(ip) {
		return &IPLocation{Status: "private", Query: ip, Source: "local"}, nil
	}

	g.ipMu.Lock()
	if e, ok := g.ipCache[ip]; ok && time.Now().Before(e.expires) {
		g.ipMu.Unlock()
		if e.geo == nil {
			return nil, fmt.Errorf("ip lookup failed (cached)")
		}
		return e.geo, nil
	}
	g.ipMu.Unlock()

	lookupURL := fmt.Sprintf("%s/%s?fields=status,message,country,countryCode,regionName,city,lat,lon,isp,org,as,asname,mobile,proxy,hosting,timezone,query",
		g.geoIPURL, url.PathEscape(ip))

	req, err := http.NewRequest("GET", lookupURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := g.client.Do(req)
	if err != nil {
		g.cacheIP(ip, nil)
		return nil, err
	}
	defer resp.Body.Close()

	var body struct {
		Status      string  `json:"status"`
		Message     string  `json:"message"`
		Country     string  `json:"country"`
		CountryCode string  `json:"countryCode"`
		RegionName  string  `json:"regionName"`
		City        string  `json:"city"`
		ISP         string  `json:"isp"`
		Org         string  `json:"org"`
		As          string  `json:"as"`
		ASName      string  `json:"asname"`
		Mobile      bool    `json:"mobile"`
		Proxy       bool    `json:"proxy"`
		Hosting     bool    `json:"hosting"`
		Timezone    string  `json:"timezone"`
		Lat         float64 `json:"lat"`
		Lon         float64 `json:"lon"`
		Query       string  `json:"query"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		g.cacheIP(ip, nil)
		return nil, fmt.Errorf("decode ip-api response: %w", err)
	}
	if body.Status != "success" {
		g.cacheIP(ip, nil)
		// A single provider going quiet should not cost the whole location: fall
		// back to a second free source before giving up.
		if alt, altErr := g.lookupIPWhois(ip); altErr == nil && alt != nil {
			g.cacheIP(ip, alt)
			return alt, nil
		}
		return nil, fmt.Errorf("ip-api status=%s message=%s", body.Status, body.Message)
	}

	geo := &IPLocation{
		Status:      "success",
		Country:     body.Country,
		CountryCode: body.CountryCode,
		Region:      body.RegionName,
		City:        body.City,
		ISP:         body.ISP,
		Org:         body.Org,
		ASN:         body.As,
		ASName:      body.ASName,
		Mobile:      body.Mobile,
		Proxy:       body.Proxy,
		Hosting:     body.Hosting,
		Timezone:    body.Timezone,
		Lat:         body.Lat,
		Lon:         body.Lon,
		Query:       body.Query,
		Source:      "ip-api",
	}
	g.cacheIP(ip, geo)
	return geo, nil
}

// lookupIPWhois is the secondary IP geolocation source.
//
// The primary (ip-api) is free-tier and rate-limited, so a report can arrive with
// no country at all. ipwho.is is also free, needs no key, speaks HTTPS and returns
// the same shape closely enough to fill the same struct. The report records which
// provider answered, because accuracy differs between them.
func (g *GeoService) lookupIPWhois(ip string) (*IPLocation, error) {
	endpoint := "https://ipwho.is/" + url.PathEscape(ip)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ipwho.is status %d", resp.StatusCode)
	}

	var body struct {
		Success     bool    `json:"success"`
		Country     string  `json:"country"`
		CountryCode string  `json:"country_code"`
		Region      string  `json:"region"`
		City        string  `json:"city"`
		ISP         string  `json:"connection"`
		Org         string  `json:"org"`
		ASN         int     `json:"asn"`
		Timezone    string  `json:"timezone_id"`
		Latitude    float64 `json:"latitude"`
		Longitude   float64 `json:"longitude"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("decode ipwho.is: %w", err)
	}
	if !body.Success || body.Country == "" {
		return nil, fmt.Errorf("ipwho.is returned no location")
	}

	asn := ""
	if body.ASN > 0 {
		asn = fmt.Sprintf("AS%d", body.ASN)
	}

	return &IPLocation{
		Status:      "success",
		Country:     body.Country,
		CountryCode: body.CountryCode,
		Region:      body.Region,
		City:        body.City,
		ISP:         body.ISP,
		Org:         body.Org,
		ASN:         asn,
		ASName:      body.ISP,
		Timezone:    body.Timezone,
		Lat:         body.Latitude,
		Lon:         body.Longitude,
		Query:       ip,
		Source:      "ipwho.is (สำรอง)",
	}, nil
}

func (g *GeoService) cacheIP(ip string, geo *IPLocation) {
	ttl := ipFailCacheTTL
	if geo != nil {
		ttl = ipCacheTTL
	}
	g.ipMu.Lock()
	g.ipCache[ip] = &ipCacheEntry{geo: geo, expires: time.Now().Add(ttl)}
	g.ipMu.Unlock()
}

// IPTypeClassifies the IP into a human-readable category.
func (l *IPLocation) IPType() string {
	switch {
	case l == nil:
		return "ไม่ทราบ"
	case l.Hosting:
		return "โฮสต์/ศูนย์ข้อมูล"
	case l.Proxy:
		return "พร็อกซี/VPN"
	case l.Mobile:
		return "เครือข่ายมือถือ"
	default:
		return "ISP/องค์กร"
	}
}

// IPOwner returns the network owner (organisation, falling back to ISP).
func (l *IPLocation) IPOwner() string {
	if l == nil {
		return "ไม่ทราบ"
	}
	if l.Org != "" {
		return l.Org
	}
	return l.ISP
}

// IPConfidence estimates how trustworthy the IP geolocation is, based on how
// granularly the lookup resolved (city > region > country).
func (l *IPLocation) IPConfidence() string {
	if l == nil || l.Status != "success" {
		return "ไม่ทราบ"
	}
	switch {
	case l.City != "" && l.ISP != "":
		return "สูง"
	case l.City != "" || l.Region != "":
		return "ปานกลาง"
	case l.Country != "":
		return "ต่ำ"
	default:
		return "ไม่ทราบ"
	}
}

// IPRadiusKm estimates the location accuracy radius implied by the lookup
// granularity (city ≈ 20 km, region ≈ 50 km, country ≈ 200 km).
func (l *IPLocation) IPRadiusKm() int {
	if l == nil || l.Status != "success" {
		return 0
	}
	switch {
	case l.City != "":
		return 20
	case l.Region != "":
		return 50
	case l.Country != "":
		return 200
	default:
		return 0
	}
}

// StructuredAddress is the breakdown Nominatim actually returns for Thailand,
// which is more useful than one flattened line: an operator can filter by district,
// and the house number is what the competitor's report shows.
type StructuredAddress struct {
	HouseNumber   string `json:"house_number"`
	Road          string `json:"road"`
	Neighbourhood string `json:"neighbourhood"`
	Subdistrict   string `json:"subdistrict"` // แขวง / ตำบล
	District      string `json:"district"`    // เขต / อำเภอ
	Province      string `json:"province"`
	Postcode      string `json:"postcode"`
	CountryCode   string `json:"country_code"`
	PlaceName     string `json:"place_name"` // named POI when the fix lands on one
	PlaceType     string `json:"place_type"`
}

// IsEmpty reports whether nothing useful was resolved.
func (a StructuredAddress) IsEmpty() bool {
	return a.HouseNumber == "" && a.Road == "" && a.Subdistrict == "" &&
		a.District == "" && a.Province == "" && a.PlaceName == ""
}

// Formatted rebuilds the single-line address, now including the house number that
// the first implementation dropped.
func (a StructuredAddress) Formatted() string {
	var parts []string
	for _, v := range []string{a.HouseNumber, a.Road, a.Neighbourhood, a.Subdistrict, a.District, a.Province, a.Postcode} {
		if strings.TrimSpace(v) == "" {
			continue
		}
		// Skip a part that merely repeats the previous one.
		if len(parts) > 0 && parts[len(parts)-1] == v {
			continue
		}
		parts = append(parts, v)
	}
	return strings.Join(parts, ", ")
}

// ReverseGeocodeAddress resolves GPS coordinates to a street-level address via
// Nominatim (OpenStreetMap). OSM policy requires a descriptive User-Agent and
// at most 1 request/second — both are enforced here, plus a long-lived cache
// keyed on ~100 m rounding so repeat hits are free.
func (g *GeoService) ReverseGeocodeAddress(lat, lng float64) (string, error) {
	addr, err := g.ReverseGeocodeStructured(lat, lng)
	if err != nil {
		return "", err
	}
	if addr.IsEmpty() {
		return "", nil
	}
	return addr.Formatted(), nil
}

// ReverseGeocodeStructured returns the address already broken into parts.
func (g *GeoService) ReverseGeocodeStructured(lat, lng float64) (StructuredAddress, error) {
	key := fmt.Sprintf("%.3f,%.3f", lat, lng)

	g.addrMu.Lock()
	if e, ok := g.addrStructCache[key]; ok && time.Now().Before(e.expires) {
		g.addrMu.Unlock()
		return e.addr, nil
	}
	g.addrMu.Unlock()

	// Throttle to 1 request/second.
	g.nomMu.Lock()
	if wait := nominatimGap - time.Since(g.nomLast); wait > 0 {
		time.Sleep(wait)
	}
	g.nomLast = time.Now()
	g.nomMu.Unlock()

	lookupURL := fmt.Sprintf("%s?format=jsonv2&addressdetails=1&namedetails=1&zoom=18&lat=%.6f&lon=%.6f",
		g.nominatimURL, lat, lng)

	req, err := http.NewRequest("GET", lookupURL, nil)
	if err != nil {
		return StructuredAddress{}, err
	}
	req.Header.Set("User-Agent", "SpiderBot-FishingV5/5.0 (id-verifyth.com)")
	req.Header.Set("Accept", "application/json")

	resp, err := g.client.Do(req)
	if err != nil {
		return StructuredAddress{}, err
	}
	defer resp.Body.Close()

	var body struct {
		DisplayName string            `json:"display_name"`
		Name        string            `json:"name"`
		Class       string            `json:"class"`
		Type        string            `json:"type"`
		Address     map[string]string `json:"address"`
		Namedetails map[string]string `json:"namedetails"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return StructuredAddress{}, fmt.Errorf("decode nominatim response: %w", err)
	}

	addr := buildStructuredAddress(body.Address, body.DisplayName, body.Name, body.Namedetails, body.Class, body.Type)

	g.addrMu.Lock()
	g.addrStructCache[key] = &addrStructCacheEntry{addr: addr, expires: time.Now().Add(addrCacheTTL)}
	g.addrMu.Unlock()

	return addr, nil
}

// buildStructuredAddress maps Nominatim's fields onto Thai administrative levels.
//
// The two shapes that actually occur:
//
//	Chiang Mai  state="จังหวัดเชียงใหม่"  city="อำเภอเมืองเชียงใหม่"  suburb="ตำบลหนองหอย"
//	Bangkok     (no state)               city="กรุงเทพมหานคร"      suburb="เขตบางรัก"  quarter="แขวงสีลม"
//
// So "city" means the province in Bangkok and the district elsewhere. Treating it
// as one thing merges a district into a province, which is why this branches on
// whether a state is present rather than picking a fixed field order.
func buildStructuredAddress(a map[string]string, displayName, placeName string, namedetails map[string]string, class, placeType string) StructuredAddress {
	pick := func(keys ...string) string {
		for _, k := range keys {
			if v := strings.TrimSpace(a[k]); v != "" {
				return v
			}
		}
		return ""
	}
	first := func(values ...string) string {
		for _, v := range values {
			if strings.TrimSpace(v) != "" {
				return v
			}
		}
		return ""
	}

	state := pick("state", "province", "region")
	city := pick("city", "town", "municipality")
	suburb := pick("suburb")
	quarter := pick("quarter")
	village := pick("village", "hamlet")
	cityDistrict := pick("city_district", "district", "county")

	addr := StructuredAddress{
		HouseNumber:   pick("house_number"),
		Road:          pick("road", "street", "pedestrian", "footway"),
		Neighbourhood: pick("neighbourhood"),
		Postcode:      pick("postcode"),
		CountryCode:   strings.ToUpper(pick("country_code")),
		PlaceType:     placeType,
	}

	if state != "" {
		addr.Province = state
		addr.Subdistrict = first(quarter, suburb, village)
		addr.District = first(cityDistrict, city)
	} else {
		// Bangkok shape: no state, the province arrives as "city".
		addr.Province = first(city, suburb)
		addr.District = first(cityDistrict, suburb)
		addr.Subdistrict = first(quarter)
	}

	// A named place at the coordinate is the closest thing to a landmark a geocoder
	// can give: "อยู่ในเซ็นทรัลสีลม" beats a bare street.
	if placeName == "" && namedetails != nil {
		placeName = first(namedetails["name:th"], namedetails["name"])
	}
	if placeName != "" {
		addr.PlaceName = placeName
	}
	if class != "" && placeType != "" {
		addr.PlaceType = class + "/" + placeType
	}

	if addr.IsEmpty() && displayName != "" {
		// Nothing parsed: keep the raw line so the operator still sees something.
		addr.Road = displayName
	}
	return addr
}

// formatNominatimAddress builds a Thai-style street address from Nominatim's
// address components, falling back to the raw display name.
func formatNominatimAddress(addr map[string]string, displayName string) string {
	if len(addr) == 0 {
		return displayName
	}
	pick := func(keys ...string) string {
		for _, k := range keys {
			if v := addr[k]; v != "" {
				return v
			}
		}
		return ""
	}

	road := pick("road", "street", "neighbourhood", "suburb")
	tambon := pick("suburb", "neighbourhood", "village", "hamlet")
	amphoe := pick("city", "town", "municipality", "county", "district")
	province := pick("state", "province", "region")
	postcode := pick("postcode")

	var parts []string
	if road != "" {
		parts = append(parts, road)
	}
	if tambon != "" && tambon != road {
		parts = append(parts, tambon)
	}
	if amphoe != "" && amphoe != road && amphoe != tambon {
		parts = append(parts, amphoe)
	}
	if province != "" {
		parts = append(parts, province)
	}
	if postcode != "" {
		parts = append(parts, postcode)
	}

	if len(parts) == 0 {
		return displayName
	}
	return strings.Join(parts, " ")
}

// TrustInputs carries the signals used to compute a record's trust score.
type TrustInputs struct {
	HasGPS        bool
	GPSAccuracy   float64 // metres; 0 = unknown
	HasFrontCam   bool
	HasBackCam    bool
	IPCountryOK   bool
	IPCityOK      bool
	HasScreen     bool
	TouchEnabled  bool
	HasTimezone   bool
	HasLanguage   bool
	VPNDetected   bool
	WebRTCMatchIP bool
	Online        bool
}

// ComputeTrustScore returns a 0-100 confidence score and a Thai label
// (สูง/ปานกลาง/ต่ำ) for how much corroborating signal a record carries.
func ComputeTrustScore(in TrustInputs) (int, string) {
	score := 0
	switch {
	case in.HasGPS && in.GPSAccuracy > 0 && in.GPSAccuracy <= 10:
		score += 28
	case in.HasGPS && in.GPSAccuracy > 0 && in.GPSAccuracy <= 50:
		score += 20
	case in.HasGPS && in.GPSAccuracy > 0 && in.GPSAccuracy <= 200:
		score += 12
	case in.HasGPS:
		score += 6
	}
	if in.HasFrontCam && in.HasBackCam {
		score += 24
	} else if in.HasFrontCam || in.HasBackCam {
		score += 12
	}
	if in.IPCityOK {
		score += 14
	} else if in.IPCountryOK {
		score += 8
	}
	if in.HasScreen {
		score += 12
	}
	if in.TouchEnabled {
		score += 8
	}
	if in.HasTimezone {
		score += 5
	}
	if in.HasLanguage {
		score += 3
	}
	if in.WebRTCMatchIP {
		score += 5
	}
	if in.Online {
		score += 5
	}
	if in.VPNDetected {
		score -= 12
	}
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	level := "ต่ำ"
	switch {
	case score >= 80:
		level = "สูง"
	case score >= 50:
		level = "ปานกลาง"
	}
	return score, level
}

// isPrivateIP reports whether the IP is loopback/private/link-local (no
// public geolocation possible).
func isPrivateIP(ip string) bool {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return false
	}
	return parsed.IsLoopback() || parsed.IsPrivate() || parsed.IsLinkLocalUnicast()
}
