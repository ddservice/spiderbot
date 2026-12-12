package services

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestClassifyLandmarkReadsThaiNames covers the inference that replaces Overpass's
// amenity tags.
func TestClassifyLandmarkReadsThaiNames(t *testing.T) {
	cases := map[string]string{
		"วัดหัวลำโพง":            "วัด",
		"มัสยิดกลาง":             "มัสยิด",
		"โรงเรียนสวนกุหลาบ":      "สถานศึกษา",
		"โรงพยาบาลจุฬาลงกรณ์":    "โรงพยาบาล",
		"สถานีรถไฟหัวลำโพง":      "สถานี",
		"เซ็นทรัล สีลม":          "ห้าง/ตลาด",
		"สวนลุมพินี":             "สวนสาธารณะ",
		"แม่น้ำเจ้าพระยา":        "แหล่งน้ำ",
		"อนุสาวรีย์ชัยสมรภูมิ":   "อนุสาวรีย์",
		"พิพิธภัณฑ์สถานแห่งชาติ": "พิพิธภัณฑ์",
		"ถนนสีลม":                "",
	}
	for title, want := range cases {
		if got := ClassifyLandmark(title); got != want {
			t.Fatalf("ClassifyLandmark(%q) = %q, want %q", title, got, want)
		}
	}
}

// TestPOIDescribeRendersForReaders checks the landmark line reads naturally.
func TestPOIDescribeRendersForReaders(t *testing.T) {
	cases := []struct {
		poi  POI
		want []string
	}{
		{POI{Name: "วัดหัวลำโพง", KindThai: "วัด", Distance: 240}, []string{"วัดหัวลำโพง", "วัด", "ม."}},
		{POI{Name: "เซ็นทรัล สีลม", KindThai: "ห้าง/ตลาด", Distance: 1400}, []string{"เซ็นทรัล", "กม."}},
		{POI{Name: "สะพานตากสิน", Distance: 90}, []string{"สะพานตากสิน", "ม."}},
		{POI{KindThai: "สถานี", Distance: 60}, []string{"สถานี", "ม."}},
	}
	for _, c := range cases {
		got := c.poi.Describe()
		for _, want := range c.want {
			if !strings.Contains(got, want) {
				t.Fatalf("Describe() = %q, missing %q", got, want)
			}
		}
	}
}

// TestIsAdminAreaFiltersRegions keeps "เขตบางรัก" out of the landmark list.
func TestIsAdminAreaFiltersRegions(t *testing.T) {
	for _, title := range []string{
		"เขตบางรัก", "จังหวัดเชียงใหม่", "ตำบลหนองหอย", "อำเภอเมืองเชียงใหม่",
		"Bang Rak District", "Chiang Mai Province",
	} {
		if !isAdminArea(title) {
			t.Fatalf("%q should be filtered as an administrative area", title)
		}
	}
	for _, title := range []string{"วัดหัวลำโพง", "เซ็นทรัล สีลม", "สวนลุมพินี"} {
		if isAdminArea(title) {
			t.Fatalf("%q should not be filtered", title)
		}
	}
}

// TestNearbyPOIGuardsBadInput must not call the network for impossible input.
func TestNearbyPOIGuardsBadInput(t *testing.T) {
	var nilSvc *GeoService
	if got := nilSvc.NearbyPOI(13.75, 100.5); got != nil {
		t.Fatalf("nil service returned %v", got)
	}
	svc := &GeoService{}
	if got := svc.NearbyPOI(0, 0); got != nil {
		t.Fatalf("zero coordinates returned %v", got)
	}
}

// TestNearbyPOIUsesGeoSearch parses a real-shaped Wikipedia response through a local
// server, which is the contract the report depends on.
func TestNearbyPOIUsesGeoSearch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ua := r.Header.Get("User-Agent"); !strings.Contains(ua, "SpiderBot") {
			t.Errorf("Wikipedia requires a descriptive User-Agent, got %q", ua)
		}
		if r.URL.Query().Get("list") != "geosearch" {
			t.Errorf("unexpected list param: %s", r.URL.Query().Get("list"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"query":{"geosearch":[
			{"title":"วัดหัวลำโพง","lat":13.73,"lon":100.53,"dist":180},
			{"title":"เขตบางรัก","lat":13.72,"lon":100.52,"dist":300},
			{"title":"เซ็นทรัล สีลม","lat":13.728,"lon":100.535,"dist":420}
		]}}`))
	}))
	defer srv.Close()

	// Clear the package cache so the test is not served a previous result.
	poiMu.Lock()
	poiCache = map[string]*poiCacheEntry{}
	poiMu.Unlock()

	g := NewGeoService("", "")
	g.SetLandmarkBaseURL(srv.URL + "?lang={lang}")

	pois := g.NearbyPOI(13.7280, 100.5340)
	if len(pois) == 0 {
		t.Fatal("no landmarks returned")
	}
	if pois[0].Name != "วัดหัวลำโพง" {
		t.Fatalf("closest landmark = %q, want วัดหัวลำโพง", pois[0].Name)
	}
	if pois[0].KindThai != "วัด" {
		t.Fatalf("kind = %q, want วัด", pois[0].KindThai)
	}
	for _, p := range pois {
		if p.Name == "เขตบางรัก" {
			t.Fatal("an administrative area leaked into the landmark list")
		}
	}
}

// TestNearbyPOICaches covers the six-hour cache: a second call must not re-request.
func TestNearbyPOICaches(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"query":{"geosearch":[{"title":"วัดอรุณ","lat":13.74,"lon":100.49,"dist":500}]}}`))
	}))
	defer srv.Close()

	poiMu.Lock()
	poiCache = map[string]*poiCacheEntry{}
	poiMu.Unlock()

	g := NewGeoService("", "")
	g.SetLandmarkBaseURL(srv.URL + "?lang={lang}")

	_ = g.NearbyPOI(13.7400, 100.4900)
	first := hits
	_ = g.NearbyPOI(13.7400, 100.4900)

	if hits != first {
		t.Fatalf("cache miss: %d requests after the first call, %d after the second", first, hits)
	}
}

// TestNearbyPOISurvivesBrokenUpstream makes sure a landmark failure costs only the
// line, not the report.
func TestNearbyPOISurvivesBrokenUpstream(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	poiMu.Lock()
	poiCache = map[string]*poiCacheEntry{}
	poiMu.Unlock()

	g := NewGeoService("", "")
	g.SetLandmarkBaseURL(srv.URL + "?lang={lang}")

	if got := g.NearbyPOI(13.75, 100.50); got != nil {
		t.Fatalf("expected nil on upstream error, got %v", got)
	}
}

// TestGeoResultParsing pins the response shape.
func TestGeoResultParsing(t *testing.T) {
	raw := `{"query":{"geosearch":[{"title":"วัด","lat":1.5,"lon":2.5,"dist":42}]}}`
	var body struct {
		Query struct {
			GeoSearch []geoResult `json:"geosearch"`
		} `json:"query"`
	}
	if err := json.Unmarshal([]byte(raw), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(body.Query.GeoSearch) != 1 {
		t.Fatalf("rows = %d", len(body.Query.GeoSearch))
	}
	r := body.Query.GeoSearch[0]
	if r.Title != "วัด" || r.Dist != 42 || r.Lat != 1.5 {
		t.Fatalf("unexpected row: %+v", r)
	}
}
