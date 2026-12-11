package services

import (
	"strings"
	"testing"
)

// TestConnKindLabelsTheConnection turns the SIM/connection block into the one
// distinction the operator asks about: WiFi or cellular.
func TestConnKindLabelsTheConnection(t *testing.T) {
	cases := map[string]string{
		`{"connectionType":"wifi"}`:     "WiFi",
		`{"connectionType":"cellular"}`: "เครือข่ายมือถือ",
		`{"connectionType":"ethernet"}`: "สาย LAN",
		`{"connectionType":"none"}`:     "ออฟไลน์",
	}
	for input, want := range cases {
		got := connKind(input)
		if !strings.Contains(got, want) {
			t.Fatalf("connKind(%s) = %q, want it to mention %q", input, got, want)
		}
	}
}

// TestConnKindUnknownStaysSilent avoids inventing a connection type: the API that
// reports it is Chromium-only, and empty is the honest answer elsewhere.
func TestConnKindUnknownStaysSilent(t *testing.T) {
	for _, input := range []string{
		``,
		`{}`,
		`{"effectiveType":"4g"}`,
		`{"connectionType":""}`,
		`not-json`,
	} {
		if got := connKind(input); got != "" {
			t.Fatalf("connKind(%q) = %q, want empty", input, got)
		}
	}
}

// TestConnKindHandlesCaseAndWhitespace keeps a wrapped value working.
func TestConnKindHandlesCaseAndWhitespace(t *testing.T) {
	if got := connKind(`{"connectionType":" WiFi "}`); !strings.Contains(got, "WiFi") {
		t.Fatalf("case/space handling failed: %q", got)
	}
}
