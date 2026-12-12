package services

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Signed links.
//
// A location link gets forwarded. It is pasted into a group chat, screenshotted,
// opened days later from a device that should not have it. A permanent URL is
// therefore a data leak with a friendly face, and a guessable one (record ids are
// visible in the panel) is worse.
//
// Every link this package issues carries an expiry and an HMAC over its payload, so
// it cannot be edited to point somewhere else and it stops working on its own.

// ErrSignedExpired is returned when the token is well-formed but past its expiry.
var ErrSignedExpired = errors.New("signed link has expired")

// ErrSignedInvalid covers a bad signature or a malformed token.
var ErrSignedInvalid = errors.New("signed link is invalid")

// Signer issues and verifies short-lived links.
type Signer struct {
	secret []byte
	ttl    time.Duration
}

// linkSecret returns the signing key.
//
// It prefers LINK_SIGNING_SECRET from the environment. When that is unset a random
// key is generated once per process, which means links stop working across a
// restart — annoying, but far better than a hard-coded default that would make
// every deployment in the world sign the same tokens.
func linkSecret() []byte {
	if v := strings.TrimSpace(os.Getenv("LINK_SIGNING_SECRET")); len(v) >= 16 {
		return []byte(v)
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		// Should not happen; fall back to a time-derived key so the process still
		// runs with signatures that are at least per-start.
		return []byte(fmt.Sprintf("fallback-%d", time.Now().UnixNano()))
	}
	return buf
}

// NewSigner builds a signer with a default lifetime for issued links.
func NewSigner(ttl time.Duration) *Signer {
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	return &Signer{secret: linkSecret(), ttl: ttl}
}

// SetSecret overrides the key (used by tests so a token survives a fresh signer).
func (s *Signer) SetSecret(secret string) {
	s.secret = []byte(secret)
}

// TTL reports the lifetime applied to new links.
func (s *Signer) TTL() time.Duration { return s.ttl }

// Sign encodes a scope and an id with an expiry.
//
// The payload is "scope:id:unix" — readable on purpose, so a token can be
// inspected during support without a decoder, while the HMAC is what actually
// guarantees it.
func (s *Signer) Sign(scope, id string, ttl time.Duration) string {
	// Only an explicit zero means "use the default". A negative duration is a
	// deliberate past expiry, which tests and revocation paths rely on.
	if ttl == 0 {
		ttl = s.ttl
	}
	expires := time.Now().Add(ttl).Unix()
	payload := fmt.Sprintf("%s:%s:%d", scope, id, expires)
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(payload))
	sig := hex.EncodeToString(mac.Sum(nil))[:32]

	return base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." + sig
}

// Verify returns the scope, the id and the expiry, or an error.
func (s *Signer) Verify(token string) (scope, id string, expires time.Time, err error) {
	token = strings.TrimSpace(token)
	dot := strings.LastIndex(token, ".")
	if dot <= 0 || dot == len(token)-1 {
		return "", "", time.Time{}, ErrSignedInvalid
	}

	rawPayload, err := base64.RawURLEncoding.DecodeString(token[:dot])
	if err != nil {
		return "", "", time.Time{}, ErrSignedInvalid
	}
	payload := string(rawPayload)
	sig := token[dot+1:]

	mac := hmac.New(sha256.New, s.secret)
	mac.Write(rawPayload)
	want := hex.EncodeToString(mac.Sum(nil))[:32]
	// Constant-time compare: a timing side channel here would let an attacker
	// extend a link's scope by guessing the signature byte by byte.
	if !hmac.Equal([]byte(sig), []byte(want)) {
		return "", "", time.Time{}, ErrSignedInvalid
	}

	parts := strings.Split(payload, ":")
	if len(parts) != 3 {
		return "", "", time.Time{}, ErrSignedInvalid
	}
	exp, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		return "", "", time.Time{}, ErrSignedInvalid
	}
	expires = time.Unix(exp, 0)
	if time.Now().After(expires) {
		return parts[0], parts[1], expires, ErrSignedExpired
	}
	return parts[0], parts[1], expires, nil
}

// Scopes are declared here so a typo cannot silently produce a token that verifies
// against the wrong endpoint.
const (
	ScopeMapRecord = "map"      // the map for one data record
	ScopeMapDevice = "mapdev"   // the map for one mobilocate session
	ScopeEvidence  = "evidence" // the evidence bundle for one record
)

// MapURLFor builds the public path for a record's map.
func (s *Signer) MapURLFor(recordID string) string {
	return "/m/" + s.Sign(ScopeMapRecord, recordID, s.ttl)
}

// DeviceMapURLFor builds the public path for a tracked device.
func (s *Signer) DeviceMapURLFor(sessionID string) string {
	return "/m/" + s.Sign(ScopeMapDevice, sessionID, s.ttl)
}

// Expiry returns when a freshly issued link would expire, for display.
func (s *Signer) Expiry() time.Time {
	return time.Now().Add(s.ttl)
}

// Secret returns the signing key so other documents (evidence bundles) can be signed
// under the same trust root. One key to manage, one key to rotate.
func (s *Signer) Secret() []byte {
	return s.secret
}
