package services

import (
	"strings"
	"testing"
)

// TestCarrierLineUsesIPLookup locks the honesty of the network line: a web page
// cannot read the SIM, so the carrier always comes from the IP geolocation and
// the report must say so rather than implying it came from the handset.
func TestCarrierLineUsesIPLookup(t *testing.T) {
	unknown := "ไม่ทราบ"

	if got := carrierLine("AIS", "", "true", unknown); !strings.Contains(got, "AIS") {
		t.Fatalf("carrier not shown: %q", got)
	} else if !strings.Contains(got, "เครือข่ายมือถือ") {
		t.Fatalf("mobile flag not reflected: %q", got)
	}

	// Falls back to the org name when the ISP field is empty.
	if got := carrierLine("", "True Corporation", "", unknown); !strings.Contains(got, "True Corporation") {
		t.Fatalf("org fallback failed: %q", got)
	}

	// Never invents a carrier.
	if got := carrierLine("", "", "", unknown); !strings.Contains(got, unknown) {
		t.Fatalf("should admit it does not know: %q", got)
	}
}

// TestModelLineStatesItsSource keeps the report readable: "unknown" from a UA
// string means something different from a missing client hint.
func TestModelLineStatesItsSource(t *testing.T) {
	if got := modelLine("SM-S918B", "client-hints"); !strings.Contains(got, "client hints") {
		t.Fatalf("client-hints source not stated: %q", got)
	}
	if got := modelLine("iPhone", ""); !strings.Contains(got, "User-Agent") {
		t.Fatalf("UA source not stated: %q", got)
	}
	if got := modelLine("", ""); !strings.Contains(got, "เบราว์เซอร์ไม่เปิดเผย") {
		t.Fatalf("empty model should explain why: %q", got)
	}
	if got := modelLine("unknown", "client-hints"); strings.Contains(got, "unknown") {
		t.Fatalf("raw 'unknown' should be translated: %q", got)
	}
}
