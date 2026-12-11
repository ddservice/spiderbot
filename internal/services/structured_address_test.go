package services

import (
	"strings"
	"testing"
)

// TestStructuredAddressBangkokShape is the form Bangkok addresses arrive in: no
// state, the province in "city", the district in "suburb", the subdistrict in
// "quarter". Treating "city" as the district here would merge เขต into จังหวัด.
func TestStructuredAddressBangkokShape(t *testing.T) {
	addr := buildStructuredAddress(map[string]string{
		"house_number":  "281/17",
		"road":          "ซอยสีลม 1",
		"neighbourhood": "ศาลาแดง",
		"quarter":       "แขวงสีลม",
		"suburb":        "เขตบางรัก",
		"city":          "กรุงเทพมหานคร",
		"postcode":      "10500",
		"country_code":  "th",
	}, "", "", nil, "commercial", "commercial")

	if addr.Province != "กรุงเทพมหานคร" {
		t.Fatalf("province = %q, want กรุงเทพมหานคร", addr.Province)
	}
	if addr.District != "เขตบางรัก" {
		t.Fatalf("district = %q, want เขตบางรัก", addr.District)
	}
	if addr.Subdistrict != "แขวงสีลม" {
		t.Fatalf("subdistrict = %q, want แขวงสีลม", addr.Subdistrict)
	}
	if addr.HouseNumber != "281/17" {
		t.Fatalf("house number = %q", addr.HouseNumber)
	}
	if addr.CountryCode != "TH" {
		t.Fatalf("country code = %q, want TH (uppercased)", addr.CountryCode)
	}
}

// TestStructuredAddressUpcountryShape is the other form: a state is present and
// "city" carries the district.
func TestStructuredAddressUpcountryShape(t *testing.T) {
	addr := buildStructuredAddress(map[string]string{
		"road":     "106/40 หมู่ 4",
		"suburb":   "ตำบลหนองหอย",
		"city":     "อำเภอเมืองเชียงใหม่",
		"state":    "จังหวัดเชียงใหม่",
		"postcode": "50000",
	}, "", "", nil, "", "")

	if addr.Province != "จังหวัดเชียงใหม่" {
		t.Fatalf("province = %q", addr.Province)
	}
	if addr.District != "อำเภอเมืองเชียงใหม่" {
		t.Fatalf("district = %q, want the อำเภอ", addr.District)
	}
	if addr.Subdistrict != "ตำบลหนองหอย" {
		t.Fatalf("subdistrict = %q, want the ตำบล", addr.Subdistrict)
	}
}

// TestStructuredAddressFormattedIncludesHouseNumber is the fix that brings us level
// with the competitor: their report shows 106/40, the first implementation dropped it.
func TestStructuredAddressFormattedIncludesHouseNumber(t *testing.T) {
	addr := StructuredAddress{
		HouseNumber: "106/40",
		Road:        "หมู่ 4",
		Subdistrict: "ตำบลหนองหอย",
		District:    "อำเภอเมืองเชียงใหม่",
		Province:    "จังหวัดเชียงใหม่",
		Postcode:    "50000",
	}
	got := addr.Formatted()
	for _, want := range []string{"106/40", "หมู่ 4", "ตำบลหนองหอย", "อำเภอเมืองเชียงใหม่", "จังหวัดเชียงใหม่", "50000"} {
		if !strings.Contains(got, want) {
			t.Fatalf("Formatted() = %q, missing %q", got, want)
		}
	}
}

// TestStructuredAddressDropsRepeats keeps a duplicated part from appearing twice
// (Nominatim sometimes repeats the district in two fields).
func TestStructuredAddressDropsRepeats(t *testing.T) {
	addr := StructuredAddress{District: "บางรัก", Subdistrict: "บางรัก", Province: "กรุงเทพมหานคร"}
	got := addr.Formatted()
	if strings.Count(got, "บางรัก") != 1 {
		t.Fatalf("duplicate part kept: %q", got)
	}
}

// TestStructuredAddressPlaceName covers the landmark-ish case where the fix lands
// on a named place.
func TestStructuredAddressPlaceName(t *testing.T) {
	addr := buildStructuredAddress(map[string]string{
		"city": "กรุงเทพมหานคร", "suburb": "เขตปทุมวัน",
	}, "", "เซ็นทรัลเวิลด์", map[string]string{"name:th": "เซ็นทรัลเวิลด์"}, "shop", "mall")

	if addr.PlaceName != "เซ็นทรัลเวิลด์" {
		t.Fatalf("place name = %q", addr.PlaceName)
	}
	if !strings.Contains(addr.PlaceType, "mall") {
		t.Fatalf("place type = %q", addr.PlaceType)
	}
}

// TestStructuredAddressEmptyWhenNothingParsed refuses to invent an address.
func TestStructuredAddressEmptyWhenNothingParsed(t *testing.T) {
	addr := buildStructuredAddress(map[string]string{}, "", "", nil, "", "")
	if !addr.IsEmpty() {
		t.Fatalf("should be empty: %+v", addr)
	}
	if got := addr.Formatted(); got != "" {
		t.Fatalf("Formatted() = %q, want empty", got)
	}
}

// TestStructuredAddressFallsBackToDisplayName keeps something readable when the
// field names differ from what we expect.
func TestStructuredAddressFallsBackToDisplayName(t *testing.T) {
	addr := buildStructuredAddress(
		map[string]string{"unknown_field": "x"},
		"Somewhere, Thailand", "", nil, "", "")
	if addr.Road != "Somewhere, Thailand" {
		t.Fatalf("fallback = %q", addr.Road)
	}
}
