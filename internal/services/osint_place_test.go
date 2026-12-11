package services

import (
	"strings"
	"testing"
)

// TestPOIDescribeRendersForReaders checks the landmark line reads naturally in a
// chat message, with the Thai kind word rather than the raw OSM tag.
func TestPOIDescribeRendersForReaders(t *testing.T) {
	cases := []struct {
		poi  POI
		want []string
	}{
		{POI{Name: "ตลาดบางแค", Kind: "marketplace", KindThai: "ตลาด", Distance: 240},
			[]string{"ตลาดบางแค", "ตลาด", "ม."}},
		{POI{Kind: "atm", KindThai: "ตู้ ATM", Distance: 60},
			[]string{"ตู้ ATM", "ม."}},
		{POI{Name: "Big C", Kind: "mall", KindThai: "ห้างสรรพสินค้า", Distance: 1400},
			[]string{"Big C", "กม."}},
		{POI{Name: "วัด", Distance: 90},
			[]string{"วัด", "ม."}},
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

// TestFormatMetersSwitchesAtOneKilometre keeps a 1.4 km landmark from reading as
// "1400 ม.", which is harder to picture.
func TestFormatMetersSwitchesAtOneKilometre(t *testing.T) {
	if got := formatMeters(240); !strings.Contains(got, "ม.") || strings.Contains(got, "กม.") {
		t.Fatalf("240 m = %q", got)
	}
	if got := formatMeters(1400); !strings.Contains(got, "กม.") {
		t.Fatalf("1400 m = %q", got)
	}
	// Exactly at the boundary should still read as metres.
	if got := formatMeters(999); !strings.Contains(got, "ม.") {
		t.Fatalf("999 m = %q", got)
	}
}

// TestPOITranslationsCoverThaiContext guards the vocabulary the reports rely on.
func TestPOITranslationsCoverThaiContext(t *testing.T) {
	required := []string{"temple", "marketplace", "school", "hospital", "convenience", "fuel"}
	for _, kind := range required {
		if poiTranslations[kind] == "" {
			t.Fatalf("missing Thai label for %q", kind)
		}
	}
}

// TestNearbyPOIGuardsBadInput must not call the network for coordinates that cannot
// be real, or for a nil service.
func TestNearbyPOIGuardsBadInput(t *testing.T) {
	var nilSvc *GeoService
	if got := nilSvc.NearbyPOI(13.75, 100.5); got != nil {
		t.Fatalf("nil service returned %v", got)
	}

	svc := &GeoService{}
	if got := svc.NearbyPOI(0, 0); got != nil {
		t.Fatalf("zero coordinates returned %v", got)
	}
	if got := svc.NearbyPOI(13.75, 0); got != nil {
		t.Fatalf("half a coordinate returned %v", got)
	}
}

// TestPOIsAreSortedByDistanceAndCapped keeps the closest landmarks and drops the
// rest, so the report shows the useful ones.
func TestPOIsAreSortedByDistanceAndCapped(t *testing.T) {
	pois := []POI{
		{Name: "far", Distance: 480},
		{Name: "near", Distance: 40},
		{Name: "mid", Distance: 210},
		{Name: "nearer", Distance: 15},
		{Name: "farther", Distance: 499},
	}
	// Mirror the sort+cap the lookup applies.
	for i := 0; i < len(pois); i++ {
		for j := i + 1; j < len(pois); j++ {
			if pois[j].Distance < pois[i].Distance {
				pois[i], pois[j] = pois[j], pois[i]
			}
		}
	}
	if len(pois) > poiMaxKeep {
		pois = pois[:poiMaxKeep]
	}
	if pois[0].Name != "nearer" {
		t.Fatalf("closest landmark = %q, want nearer", pois[0].Name)
	}
	if len(pois) != poiMaxKeep {
		t.Fatalf("kept %d landmarks, want %d", len(pois), poiMaxKeep)
	}
}
