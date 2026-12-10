package services

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLookupIPSuccessAndCache(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"status":"success","country":"Thailand","countryCode":"TH",
			"regionName":"Chiang Mai","city":"Chiang Mai",
			"isp":"Triple T Broadband Public Company Limited","org":"3BB",
			"as":"AS45758","asname":"CAT","mobile":false,"proxy":false,"hosting":false,
			"timezone":"Asia/Bangkok","query":"49.49.23.145"
		}`))
	}))
	defer srv.Close()

	g := NewGeoService(srv.URL, "")

	geo, err := g.LookupIP("49.49.23.145")
	if err != nil {
		t.Fatalf("LookupIP: %v", err)
	}
	if geo.Country != "Thailand" || geo.City != "Chiang Mai" || geo.ASN != "AS45758" {
		t.Fatalf("unexpected geo: %+v", geo)
	}
	if geo.Source != "ip-api" {
		t.Fatalf("source = %q, want ip-api", geo.Source)
	}
	if geo.IPType() != "ISP/องค์กร" {
		t.Fatalf("ip_type = %q", geo.IPType())
	}
	if geo.IPOwner() != "3BB" {
		t.Fatalf("ip_owner = %q, want org 3BB", geo.IPOwner())
	}
	if geo.IPConfidence() != "สูง" {
		t.Fatalf("confidence = %q, want สูง (city+isp)", geo.IPConfidence())
	}
	if geo.IPRadiusKm() != 20 {
		t.Fatalf("radius = %d, want 20 (city level)", geo.IPRadiusKm())
	}

	// Second lookup must be served from cache (no second HTTP hit).
	if _, err := g.LookupIP("49.49.23.145"); err != nil {
		t.Fatalf("cached LookupIP: %v", err)
	}
	if hits != 1 {
		t.Fatalf("server hits = %d, want 1 (cache)", hits)
	}
}

func TestLookupIPPrivateSkipsNetwork(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Write([]byte(`{"status":"success"}`))
	}))
	defer srv.Close()

	g := NewGeoService(srv.URL, "")
	geo, err := g.LookupIP("127.0.0.1")
	if err != nil {
		t.Fatalf("LookupIP private: %v", err)
	}
	if geo.Status != "private" {
		t.Fatalf("status = %q, want private", geo.Status)
	}
	if hits != 0 {
		t.Fatalf("server hits = %d, want 0 for private IP", hits)
	}
}

func TestLookupIPFailureNegativelyCached(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Write([]byte(`{"status":"fail","message":"reserved range"}`))
	}))
	defer srv.Close()

	g := NewGeoService(srv.URL, "")
	if _, err := g.LookupIP("8.8.8.8"); err == nil {
		t.Fatal("expected error for fail status")
	}
	if _, err := g.LookupIP("8.8.8.8"); err == nil {
		t.Fatal("expected cached error on second call")
	}
	if hits != 1 {
		t.Fatalf("server hits = %d, want 1 (negative cache)", hits)
	}
}

func TestReverseGeocodeAddress(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if ua := r.Header.Get("User-Agent"); !strings.Contains(ua, "SpiderBot") {
			t.Errorf("Nominatim requires a descriptive User-Agent, got %q", ua)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"display_name":"106/40 หมู่ 4, ตำบลหนองหอย, อำเภอเมืองเชียงใหม่, เชียงใหม่ 50000, Thailand",
			"address":{"road":"106/40 หมู่ 4","suburb":"ตำบลหนองหอย","city":"อำเภอเมืองเชียงใหม่","state":"จังหวัดเชียงใหม่","postcode":"50000","country":"Thailand","country_code":"TH"}
		}`))
	}))
	defer srv.Close()

	g := NewGeoService("", srv.URL)
	addr, err := g.ReverseGeocodeAddress(18.754288, 99.017181)
	if err != nil {
		t.Fatalf("ReverseGeocodeAddress: %v", err)
	}
	for _, want := range []string{"106/40 หมู่ 4", "ตำบลหนองหอย", "อำเภอเมืองเชียงใหม่", "จังหวัดเชียงใหม่", "50000"} {
		if !strings.Contains(addr, want) {
			t.Fatalf("address %q missing %q", addr, want)
		}
	}

	// Same ~100m cell must be cached.
	if _, err := g.ReverseGeocodeAddress(18.75429, 99.01719); err != nil {
		t.Fatalf("cached ReverseGeocodeAddress: %v", err)
	}
	if hits != 1 {
		t.Fatalf("server hits = %d, want 1 (cache)", hits)
	}
}

func TestFormatNominatimAddressFallbacks(t *testing.T) {
	// Empty address map → display_name fallback.
	if got := formatNominatimAddress(map[string]string{}, "Some place"); got != "Some place" {
		t.Fatalf("fallback = %q", got)
	}
	// Partial components → only non-empty, deduplicated parts.
	got := formatNominatimAddress(map[string]string{
		"road":     "ถนนห้วยแก้ว",
		"suburb":   "ตำบลหนองหอย",
		"state":    "จังหวัดเชียงใหม่",
		"postcode": "50000",
	}, "ignored")
	if got != "ถนนห้วยแก้ว ตำบลหนองหอย จังหวัดเชียงใหม่ 50000" {
		t.Fatalf("formatted = %q", got)
	}
}

func TestComputeTrustScore(t *testing.T) {
	rich := TrustInputs{
		HasGPS: true, GPSAccuracy: 5,
		HasFrontCam: true, HasBackCam: true,
		IPCountryOK: true, IPCityOK: true,
		HasScreen: true, TouchEnabled: true,
		HasTimezone: true, HasLanguage: true,
		WebRTCMatchIP: true, Online: true,
	}
	score, level := ComputeTrustScore(rich)
	if level != "สูง" || score < 80 {
		t.Fatalf("rich record: score=%d level=%q, want >=80 สูง", score, level)
	}

	sparse := TrustInputs{HasGPS: true, GPSAccuracy: 300}
	score2, level2 := ComputeTrustScore(sparse)
	if level2 != "ต่ำ" || score2 > 30 {
		t.Fatalf("sparse record: score=%d level=%q, want <=30 ต่ำ", score2, level2)
	}

	vpn := rich
	vpn.VPNDetected = true
	score3, _ := ComputeTrustScore(vpn)
	if score3 >= score {
		t.Fatalf("VPN record score %d should be below clean %d", score3, score)
	}
	if score3 < 0 || score3 > 100 {
		t.Fatalf("score out of range: %d", score3)
	}
}

func TestIPLocationHelpersNilSafe(t *testing.T) {
	var l *IPLocation
	if l.IPType() != "ไม่ทราบ" || l.IPOwner() != "ไม่ทราบ" || l.IPConfidence() != "ไม่ทราบ" || l.IPRadiusKm() != 0 {
		t.Fatal("nil IPLocation must degrade to ไม่ทราบ")
	}

	// Country-only resolution → low confidence, 200 km radius.
	countryOnly := &IPLocation{Status: "success", Country: "Thailand"}
	if countryOnly.IPConfidence() != "ต่ำ" || countryOnly.IPRadiusKm() != 200 {
		t.Fatalf("country-only: confidence=%q radius=%d", countryOnly.IPConfidence(), countryOnly.IPRadiusKm())
	}
	hosting := &IPLocation{Status: "success", Hosting: true, ISP: "AWS"}
	if hosting.IPType() != "โฮสต์/ศูนย์ข้อมูล" {
		t.Fatalf("hosting type = %q", hosting.IPType())
	}
	if hosting.IPOwner() != "AWS" {
		t.Fatalf("owner fallback to ISP failed: %q", hosting.IPOwner())
	}
}

func TestGeoServiceDefaults(t *testing.T) {
	g := NewGeoService("", "")
	if g.geoIPURL != "http://ip-api.com/json" {
		t.Fatalf("default geoIPURL = %q", g.geoIPURL)
	}
	if g.nominatimURL != "https://nominatim.openstreetmap.org/reverse" {
		t.Fatalf("default nominatimURL = %q", g.nominatimURL)
	}
}
