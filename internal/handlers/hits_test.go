package handlers

import "testing"

// TestCleanIPStripsTheMask covers the PostgreSQL inet text form.
//
// CAST(inet AS TEXT) yields "1.2.3.4/32", which reads as a subnet and makes
// "ip:port" look wrong once the port is appended.
func TestCleanIPStripsTheMask(t *testing.T) {
	cases := map[string]string{
		"157.85.108.84/32": "157.85.108.84",
		"10.0.0.0/8":       "10.0.0.0",
		"203.0.113.9":      "203.0.113.9",
		"":                 "",
		"2001:db8::1/128":  "2001:db8::1",
		"2001:db8::1":      "2001:db8::1",
	}
	for in, want := range cases {
		if got := cleanIP(in); got != want {
			t.Fatalf("cleanIP(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestCleanIPLeavesLeadingSlashAlone stops a path-like value being mangled.
func TestCleanIPLeavesLeadingSlashAlone(t *testing.T) {
	if got := cleanIP("/weird"); got != "/weird" {
		t.Fatalf("cleanIP(/weird) = %q", got)
	}
}
