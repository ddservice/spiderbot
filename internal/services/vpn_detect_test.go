package services

import (
	"strings"
	"testing"
)

// TestVPNProviderNamesCloudflareWARP is the case from a real capture: the IP
// databases returned proxy=false for a Cloudflare WARP address, so the report
// claimed no VPN while the GPS sat 690 km from the IP city.
func TestVPNProviderNamesCloudflareWARP(t *testing.T) {
	got := VPNProvider("Cloudflare, Inc.", "", "AS13335 Cloudflare, Inc.")
	if got != "Cloudflare WARP" {
		t.Fatalf("VPNProvider = %q, want Cloudflare WARP", got)
	}
}

// TestVPNProviderCoversCommonServices checks the named list stays useful.
func TestVPNProviderCoversCommonServices(t *testing.T) {
	cases := map[string]string{
		"NordVPN":                 "NordVPN",
		"ExpressVPN Ltd":          "ExpressVPN",
		"Mullvad VPN AB":          "Mullvad",
		"DigitalOcean, LLC":       "DigitalOcean (cloud)",
		"Amazon.com, Inc.":        "AWS (cloud)",
		"OVH SAS":                 "OVH (cloud)",
		"Private Internet Access": "PIA",
	}
	for name, want := range cases {
		if got := VPNProvider(name); got != want {
			t.Fatalf("VPNProvider(%q) = %q, want %q", name, got, want)
		}
	}
}

// TestVPNProviderIgnoresConsumerISPs stops ordinary networks being flagged.
func TestVPNProviderIgnoresConsumerISPs(t *testing.T) {
	for _, name := range []string{
		"Advanced Wireless Network Company Limited",
		"Triple T Broadband",
		"TrueMove H Universal Communication",
		"Total Access Communication",
		"",
	} {
		if got := VPNProvider(name); got != "" {
			t.Fatalf("VPNProvider(%q) = %q, want empty", name, got)
		}
	}
}

// TestVPNReportPrefersNamedProvider keeps the most specific answer first.
func TestVPNReportPrefersNamedProvider(t *testing.T) {
	// Database says clean, WebRTC matches, but the ISP is a VPN: name it.
	got := VPNReport(false, "Cloudflare, Inc.", "", "AS13335 Cloudflare, Inc.", "1.2.3.4", "1.2.3.4")
	if !strings.Contains(got, "Cloudflare WARP") {
		t.Fatalf("named provider lost: %q", got)
	}
	if !strings.HasPrefix(got, "พบ") {
		t.Fatalf("should report that a VPN was found: %q", got)
	}
}

// TestVPNReportFallsBackToFlagThenComparison walks the remaining order.
func TestVPNReportFallsBackToFlagThenComparison(t *testing.T) {
	if got := VPNReport(true, "Some ISP", "", "", "", ""); !strings.Contains(got, "ฐานข้อมูล") {
		t.Fatalf("database flag not surfaced: %q", got)
	}
	if got := VPNReport(false, "Some ISP", "", "", "9.9.9.9", "9.9.9.9"); !strings.Contains(got, "ตรงกัน") {
		t.Fatalf("matching IPs should read as clean: %q", got)
	}
	if got := VPNReport(false, "Some ISP", "", "", "9.9.9.9", "8.8.8.8"); !strings.Contains(got, "ไม่ตรง") {
		t.Fatalf("mismatched IPs should be flagged: %q", got)
	}
	if got := VPNReport(false, "", "", "", "", ""); got != "ไม่พบ" {
		t.Fatalf("unknown case = %q, want ไม่พบ", got)
	}
}

// TestLocationConflictCatchesFarApart is the GPS-vs-IP check using the real
// coordinates from a capture: Patong and Bangkok.
func TestLocationConflictCatchesFarApart(t *testing.T) {
	// Phuket (GPS) vs Bangkok (IP city).
	got := LocationConflict(7.8846, 98.3927, 13.7563, 100.5018)
	if got == "" {
		t.Fatal("should flag a 690 km disagreement")
	}
	if !strings.Contains(got, "VPN") {
		t.Fatalf("should suggest VPN: %q", got)
	}
}

// TestLocationConflictToleratesCityError keeps normal IP inaccuracy quiet.
func TestLocationConflictToleratesCityError(t *testing.T) {
	// 20 km apart: an ordinary IP geolocation error, not a VPN.
	if got := LocationConflict(13.7563, 100.5018, 13.9, 100.5); got != "" {
		t.Fatalf("20 km apart should not be flagged: %q", got)
	}
}

// TestLocationConflictNeedsBothSides avoids claiming a conflict from half data.
func TestLocationConflictNeedsBothSides(t *testing.T) {
	if got := LocationConflict(0, 0, 13.75, 100.5); got != "" {
		t.Fatalf("no GPS should not conflict: %q", got)
	}
	if got := LocationConflict(13.75, 100.5, 0, 0); got != "" {
		t.Fatalf("no IP city should not conflict: %q", got)
	}
}

// TestHaversineRoughlyCorrect keeps the distance honest.
func TestHaversineRoughlyCorrect(t *testing.T) {
	km := haversineKm(13.7563, 100.5018, 7.8846, 98.3927)
	if km < 600 || km > 780 {
		t.Fatalf("Bangkok–Phuket = %.0f km, want 600–780", km)
	}
	if d := haversineKm(0, 0, 0, 0); d != 0 {
		t.Fatalf("same point = %v, want 0", d)
	}
}
