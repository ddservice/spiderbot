package services

import (
	"strings"
	"testing"
)

// TestCarrierBrandResolvesThaiOperators covers the names the IP databases return.
// The report should show the brand a person recognises, not only the legal entity.
func TestCarrierBrandResolvesThaiOperators(t *testing.T) {
	cases := []struct {
		names []string
		want  string
	}{
		{[]string{"Advanced Wireless Network Company Limited"}, "AIS"},
		{[]string{"Triple T Broadband Public Company Limited"}, "3BB"},
		{[]string{"TrueMove H Universal Communication"}, "True"},
		{[]string{"Total Access Communication PLC"}, "dtac"},
		{[]string{"", "org", "AS138524 Advanced Wireless Network Company Limited"}, "AIS"},
	}
	for _, c := range cases {
		brand, _ := CarrierBrand(c.names...)
		if brand != c.want {
			t.Fatalf("CarrierBrand(%v) = %q, want %q", c.names, brand, c.want)
		}
	}
}

// TestCarrierBrandUnknownStaysEmpty keeps the report from inventing a brand for an
// unnamed access network.
func TestCarrierBrandUnknownStaysEmpty(t *testing.T) {
	if brand, _ := CarrierBrand("", "Some Local Cable", "AS65000"); brand != "" {
		t.Fatalf("brand = %q, want empty", brand)
	}
}

// TestCarrierReportShowsBothNames is the fix for the disagreement seen in practice:
// one provider says AIS, another says 3BB, because AIS absorbed 3BB. The line shows
// the brand, the legal name and the distinction.
func TestCarrierReportShowsBothNames(t *testing.T) {
	got := CarrierReport(
		"Advanced Wireless Network Company Limited",
		"Triple T Broadband Public Company Limited",
		"AS138524 Advanced Wireless Network Company Limited",
		true,
	)
	if !strings.Contains(got, "AIS") {
		t.Fatalf("brand missing: %q", got)
	}
	if !strings.Contains(got, "Advanced Wireless Network") {
		t.Fatalf("legal name missing: %q", got)
	}
	if !strings.Contains(got, "เครือข่ายมือถือ") {
		t.Fatalf("mobile flag missing: %q", got)
	}
}

// TestCarrierReportNotesMergedOperators keeps the 3BB/AIS and dtac/True history
// visible, because the operator needs to know why two reports disagree.
func TestCarrierReportNotesMergedOperators(t *testing.T) {
	threeBB := CarrierReport("Triple T Broadband", "", "", false)
	if !strings.Contains(threeBB, "รวมกับ AIS") {
		t.Fatalf("3BB note missing: %q", threeBB)
	}

	dtac := CarrierReport("Total Access Communication", "", "", true)
	if !strings.Contains(dtac, "รวมกับ True") {
		t.Fatalf("dtac note missing: %q", dtac)
	}
}

// TestCarrierReportUnknownAdmitsIt keeps the honest case.
func TestCarrierReportUnknownAdmitsIt(t *testing.T) {
	got := CarrierReport("", "", "", false)
	if !strings.Contains(got, "ไม่ทราบ") {
		t.Fatalf("should admit it does not know: %q", got)
	}
}

// TestCarrierReportWithoutBrandUsesName handles ISPs that have no brand mapping.
func TestCarrierReportWithoutBrandUsesName(t *testing.T) {
	got := CarrierReport("Chiang Mai Wireless", "", "", false)
	if !strings.Contains(got, "Chiang Mai Wireless") {
		t.Fatalf("name missing: %q", got)
	}
}
