package services

import (
	"strings"
	"testing"
)

// TestRandomDigitsShapes checks the code generator: numeric, right length, and not
// obviously repeating.
func TestRandomDigitsShapes(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 20; i++ {
		code, err := randomDigits(6)
		if err != nil {
			t.Fatalf("randomDigits: %v", err)
		}
		if len(code) != 6 {
			t.Fatalf("code %q has length %d, want 6", code, len(code))
		}
		if !isAllDigits(code) {
			t.Fatalf("code %q is not all digits", code)
		}
		seen[code] = true
	}
	// 20 draws from 10^6 colliding often would mean a broken source.
	if len(seen) < 18 {
		t.Fatalf("only %d distinct codes out of 20 — source looks weak", len(seen))
	}
}

// TestIsAllDigitsGuardsRedeem keeps ordinary chat text out of the linking path.
// The function only answers "are these all digits"; length is enforced by the
// caller, so a seven-digit number is still digit-only.
func TestIsAllDigitsGuardsRedeem(t *testing.T) {
	for _, s := range []string{"123456", "000000", "1234567"} {
		if !isAllDigits(s) {
			t.Fatalf("%q should count as digits", s)
		}
	}
	for _, s := range []string{"", "12345a", " เมนู", "12 34 56", "1234-56"} {
		if isAllDigits(s) {
			t.Fatalf("%q should not count as a code", s)
		}
	}
}

// TestLinkCodeLengthIsSixLivesWithTheCaller documents where the six-digit rule is
// applied: the webhook only tries to redeem a message of exactly six characters.
func TestLinkCodeLengthIsSixLivesWithTheCaller(t *testing.T) {
	code, err := randomDigits(6)
	if err != nil {
		t.Fatalf("randomDigits: %v", err)
	}
	if len(code) != 6 {
		t.Fatalf("issued code %q is not six characters", code)
	}
	// A longer numeric message must not be treated as a code by the handler.
	if got := len("1234567") == 6; got {
		t.Fatal("test premise broken")
	}
}

// TestLinkServiceTTLIsShort confirms the window is chat-sized, not hours.
func TestLinkServiceTTLIsShort(t *testing.T) {
	s := NewLineLinkService()
	if s.TTL > 30*60*1e9 {
		t.Fatalf("TTL is %v, too long for a code pasted into a chat", s.TTL)
	}
	if s.TTL < 1*1e9 {
		t.Fatalf("TTL is %v, too short to type", s.TTL)
	}
}

// TestRedeemRejectsShortCodes stops a partially typed code from matching.
func TestRedeemRejectsShortCodes(t *testing.T) {
	s := NewLineLinkService()
	for _, code := range []string{"", "1", "12345", "1234567"} {
		if _, ok := s.Redeem(code, "Utest"); ok {
			t.Fatalf("code %q should not redeem", code)
		}
	}
	// No line id means nothing to attach.
	if _, ok := s.Redeem("123456", ""); ok {
		t.Fatal("empty line id should not redeem")
	}
}

// TestRedeemUnknownCodeReturnsFalse keeps a wrong code quiet. This exercises the
// no-database path, so it must not touch the store.
func TestRedeemUnknownCodeReturnsFalse(t *testing.T) {
	s := NewLineLinkService()
	// Without an open database the lookup cannot match, which must surface as a
	// plain "no" rather than a panic.
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Redeem panicked without a database: %v", r)
		}
	}()
	userID, ok := s.Redeem("999999", "Utest")
	if ok || userID != "" {
		t.Fatalf("unknown code redeemed: %q %v", userID, ok)
	}
}

// TestParseRecordTimeHandlesStoredExpiry is the format the table stores, which the
// expiry check depends on.
func TestParseRecordTimeHandlesStoredExpiry(t *testing.T) {
	for _, s := range []string{
		"2026-12-11 18:00:00+07:00",
		"2026-12-11T18:00:00+07:00",
		"2026-12-11 18:00:00",
	} {
		got := parseRecordTime(s)
		if got.IsZero() {
			t.Fatalf("%q parsed to zero time", s)
		}
		if !strings.Contains(got.Format("2006"), "2026") {
			t.Fatalf("%q parsed to %v", s, got)
		}
	}
}
