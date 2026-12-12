package services

import (
	"strings"
	"testing"
	"time"
)

// newTestSigner builds a signer with a known key so tokens survive across signer
// instances in a test.
func newTestSigner(ttl time.Duration) *Signer {
	s := NewSigner(ttl)
	s.SetSecret("test-secret-key-at-least-16-bytes")
	return s
}

// TestSignVerifyRoundTrip is the basic contract: what is signed verifies.
func TestSignVerifyRoundTrip(t *testing.T) {
	s := newTestSigner(time.Hour)
	token := s.Sign(ScopeMapRecord, "rec-123", 0)

	scope, id, expires, err := s.Verify(token)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if scope != ScopeMapRecord {
		t.Fatalf("scope = %q", scope)
	}
	if id != "rec-123" {
		t.Fatalf("id = %q", id)
	}
	if time.Until(expires) < 50*time.Minute {
		t.Fatalf("expiry too soon: %v", expires)
	}
}

// TestSignUsesTheRequestedTTL keeps a short link short.
func TestSignUsesTheRequestedTTL(t *testing.T) {
	s := newTestSigner(24 * time.Hour)
	token := s.Sign(ScopeMapRecord, "rec-1", 2*time.Minute)

	_, _, expires, err := s.Verify(token)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if time.Until(expires) > 3*time.Minute {
		t.Fatalf("expiry %v is longer than requested", time.Until(expires))
	}
}

// TestVerifyRejectsTamperedID is the whole point: the id cannot be swapped.
func TestVerifyRejectsTamperedID(t *testing.T) {
	s := newTestSigner(time.Hour)
	token := s.Sign(ScopeMapRecord, "rec-123", 0)

	// Re-encode the payload with a different id, keeping the old signature.
	parts := strings.SplitN(token, ".", 2)
	if len(parts) != 2 {
		t.Fatal("token shape unexpected")
	}
	// Use the signer to build the forged payload, but keep the original signature.
	forged := s.Sign(ScopeMapRecord, "rec-999", 0)
	forgedParts := strings.SplitN(forged, ".", 2)
	attempt := forgedParts[0] + "." + parts[1]

	if _, _, _, err := s.Verify(attempt); err == nil {
		t.Fatal("a token with a swapped id verified")
	}
}

// TestVerifyRejectsTamperedScope stops a map link being reused as an evidence link.
func TestVerifyRejectsTamperedScope(t *testing.T) {
	s := newTestSigner(time.Hour)
	mapToken := s.Sign(ScopeMapRecord, "rec-1", 0)
	evidenceToken := s.Sign(ScopeEvidence, "rec-1", 0)

	mp := strings.SplitN(mapToken, ".", 2)
	ep := strings.SplitN(evidenceToken, ".", 2)
	attempt := mp[0] + "." + ep[1]

	if _, _, _, err := s.Verify(attempt); err == nil {
		t.Fatal("a token with a swapped scope verified")
	}
}

// TestVerifyRejectsExtendedExpiry stops a link being kept alive by editing the
// timestamp.
func TestVerifyRejectsExtendedExpiry(t *testing.T) {
	s := newTestSigner(time.Hour)
	short := s.Sign(ScopeMapRecord, "rec-1", time.Minute)
	long := s.Sign(ScopeMapRecord, "rec-1", 365*24*time.Hour)

	sp := strings.SplitN(short, ".", 2)
	lp := strings.SplitN(long, ".", 2)
	attempt := lp[0] + "." + sp[1]

	if _, _, _, err := s.Verify(attempt); err == nil {
		t.Fatal("a token with an extended expiry verified")
	}
}

// TestVerifyRejectsExpired is the case a forwarded link eventually hits.
func TestVerifyRejectsExpired(t *testing.T) {
	s := newTestSigner(time.Hour)
	token := s.Sign(ScopeMapRecord, "rec-1", -1*time.Second)

	_, _, _, err := s.Verify(token)
	if err != ErrSignedExpired {
		t.Fatalf("Verify err = %v, want ErrSignedExpired", err)
	}
}

// TestVerifyRejectsDifferentSecret covers a restart with a new key, or a link from
// another deployment.
func TestVerifyRejectsDifferentSecret(t *testing.T) {
	a := newTestSigner(time.Hour)
	b := NewSigner(time.Hour)
	b.SetSecret("a-different-secret-16-bytes")

	token := a.Sign(ScopeMapRecord, "rec-1", 0)
	if _, _, _, err := b.Verify(token); err == nil {
		t.Fatal("a token signed with another key verified")
	}
}

// TestVerifyRejectsMalformed covers the junk that arrives on a public URL.
func TestVerifyRejectsMalformed(t *testing.T) {
	s := newTestSigner(time.Hour)
	for _, token := range []string{
		"", ".", "nodot", "a.b", "!!!.???",
		"YWJj",  // base64 but no signature
		"YWJj.", // empty signature
		".abcd", // empty payload
	} {
		if _, _, _, err := s.Verify(token); err == nil {
			t.Fatalf("malformed token %q verified", token)
		}
	}
}

// TestVerifyRejectsWrongFieldCount stops a payload with extra colons.
func TestVerifyRejectsWrongFieldCount(t *testing.T) {
	s := newTestSigner(time.Hour)
	// Sign a normal token, then verify a hand-built one with four fields.
	token := s.Sign(ScopeMapRecord, "a:b:c", 0)
	if _, _, _, err := s.Verify(token); err == nil {
		t.Fatal("a payload with four fields should not verify")
	}
}

// TestMapURLsAreDistinct keeps record and device links in their own scopes.
func TestMapURLsAreDistinct(t *testing.T) {
	s := newTestSigner(time.Hour)

	rec := s.MapURLFor("rec-1")
	dev := s.DeviceMapURLFor("rec-1")
	if rec == dev {
		t.Fatal("record and device links are identical")
	}
	if !strings.HasPrefix(rec, "/m/") || !strings.HasPrefix(dev, "/m/") {
		t.Fatalf("unexpected link shape: %q %q", rec, dev)
	}

	scope, _, _, err := s.Verify(strings.TrimPrefix(rec, "/m/"))
	if err != nil || scope != ScopeMapRecord {
		t.Fatalf("record link scope = %q err=%v", scope, err)
	}
	scope, _, _, err = s.Verify(strings.TrimPrefix(dev, "/m/"))
	if err != nil || scope != ScopeMapDevice {
		t.Fatalf("device link scope = %q err=%v", scope, err)
	}
}

// TestLinkSecretIsNotADefault checks the failure mode we care about: a short or
// missing env var must not collapse into a shared, guessable key.
func TestLinkSecretIsNotADefault(t *testing.T) {
	t.Setenv("LINK_SIGNING_SECRET", "")
	a := linkSecret()
	b := linkSecret()
	if len(a) < 16 {
		t.Fatalf("generated secret is too short: %d bytes", len(a))
	}
	if string(a) == string(b) {
		t.Fatal("generated secret is identical across calls — would be guessable")
	}

	t.Setenv("LINK_SIGNING_SECRET", "configured-secret-value-1234")
	if got := string(linkSecret()); got != "configured-secret-value-1234" {
		t.Fatalf("configured secret ignored: %q", got)
	}

	// A too-short configured value is rejected rather than accepted weakly.
	t.Setenv("LINK_SIGNING_SECRET", "short")
	if got := string(linkSecret()); got == "short" {
		t.Fatal("a short secret was accepted")
	}
}
