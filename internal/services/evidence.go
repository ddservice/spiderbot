package services

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Evidence bundles.
//
// A report in a chat is a notification. It is not evidence: it can be edited, it has
// no integrity check, and there is no way to show later that the numbers are the ones
// the server recorded.
//
// A bundle is the same facts in a form that can be handed to someone else and checked:
//
//   - a canonical serialisation, so the same data always hashes to the same value
//   - a SHA-256 over that serialisation
//   - an HMAC-SHA256 signature over the hash, keyed by the server secret
//   - both timestamps, UTC and ICT, because a Thai request is filed in local time and
//     an international one in UTC, and a mismatch between the two is a common reason
//     a request is refused
//
// Credentials are NOT included. The bundle carries a hash of the captured form data,
// which proves the capture happened and lets a holder verify a candidate value against
// it, without the document itself becoming a list of passwords when it is emailed
// around.
//
// What this deliberately is not: a legal instrument. It has no seal, no letterhead and
// no authority. It is a record of what a server observed, and it is signed so that
// claim can be checked — nothing more.

// EvidenceVersion is bumped when the canonical form changes, so an old bundle is never
// silently verified against a new rule set.
const EvidenceVersion = "evidence/1"

// EvidenceBundle is the exportable record.
type EvidenceBundle struct {
	Version string `json:"version"`

	RecordID string `json:"record_id"`
	Campaign string `json:"campaign,omitempty"`

	// Both time forms. A Thai request is filed in local time; an international one
	// uses UTC. Printing only one invites a refusal on a timezone mismatch.
	CapturedAtUTC string `json:"captured_at_utc"`
	CapturedAtICT string `json:"captured_at_ict"`
	CapturedUnix  int64  `json:"captured_unix"`

	IP         string `json:"ip"`
	ClientPort int    `json:"client_port,omitempty"`
	UserAgent  string `json:"user_agent,omitempty"`

	Device   map[string]interface{} `json:"device,omitempty"`
	GPS      map[string]interface{} `json:"gps,omitempty"`
	Location map[string]interface{} `json:"location,omitempty"`
	Address  string                 `json:"address,omitempty"`

	// FormHash proves a capture without storing the secret in the document.
	FormHash      string   `json:"form_sha256,omitempty"`
	FormFieldList []string `json:"form_fields,omitempty"`

	IssuedAt string `json:"issued_at"`
	Issuer   string `json:"issuer,omitempty"`

	PayloadHash string `json:"payload_sha256"`
	Signature   string `json:"signature"`
}

// CanonicalJSON serialises a value with sorted keys and no insignificant whitespace, so
// two implementations of this function agree on the bytes and therefore on the hash.
//
// encoding/json already sorts map keys when marshalling a map, so the work here is to
// normalise the values that would otherwise depend on Go's formatting: numbers.
func CanonicalJSON(v interface{}) ([]byte, error) {
	normalised, err := normaliseValue(v)
	if err != nil {
		return nil, err
	}
	return json.Marshal(normalised)
}

// normaliseValue walks a value and makes it deterministic.
//
// Floats are the risk: Go prints 13.7280 as 13.728, but a float64 that arrived as
// 13.7280000001 would print differently on each side of a comparison. Numbers that are
// integers become int64; others are formatted with a fixed precision that is stable.
func normaliseValue(v interface{}) (interface{}, error) {
	switch t := v.(type) {
	case nil:
		return nil, nil
	case map[string]interface{}:
		out := make(map[string]interface{}, len(t))
		for k, val := range t {
			n, err := normaliseValue(val)
			if err != nil {
				return nil, err
			}
			out[k] = n
		}
		return out, nil
	case []interface{}:
		out := make([]interface{}, len(t))
		for i, val := range t {
			n, err := normaliseValue(val)
			if err != nil {
				return nil, err
			}
			out[i] = n
		}
		return out, nil
	case float64:
		if t == float64(int64(t)) {
			return int64(t), nil
		}
		// Round to six decimals: enough for a coordinate, stable across engines.
		return json.Number(fmt.Sprintf("%.6f", t)), nil
	case float32:
		return normaliseValue(float64(t))
	case int:
		return int64(t), nil
	default:
		return v, nil
	}
}

// signableCopy returns the bundle without its hash and signature, which are what the
// hash is computed over.
func (b EvidenceBundle) signableCopy() map[string]interface{} {
	raw, err := json.Marshal(b)
	if err != nil {
		return map[string]interface{}{}
	}
	var m map[string]interface{}
	if err := json.Unmarshal(raw, &m); err != nil {
		return map[string]interface{}{}
	}
	delete(m, "payload_sha256")
	delete(m, "signature")
	return m
}

// Fill computes the payload hash and signature. Call it once, after every other field
// is set.
func (b *EvidenceBundle) Fill(secret []byte) error {
	payload, err := CanonicalJSON(b.signableCopy())
	if err != nil {
		return err
	}
	sum := sha256.Sum256(payload)
	b.PayloadHash = hex.EncodeToString(sum[:])

	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(b.PayloadHash))
	b.Signature = hex.EncodeToString(mac.Sum(nil))
	return nil
}

// VerifyError explains a failed verification in terms a reader can act on.
type VerifyError struct {
	Reason string
}

func (e VerifyError) Error() string { return e.Reason }

// Verify checks a bundle's integrity and signature.
//
// It reports the specific failure rather than a bare false, because "the signature does
// not match" and "a field was edited" are different problems with different answers.
func Verify(b EvidenceBundle, secret []byte) error {
	if b.Version != EvidenceVersion {
		return VerifyError{Reason: "unknown bundle version: " + b.Version}
	}
	if b.PayloadHash == "" || b.Signature == "" {
		return VerifyError{Reason: "bundle has no hash or signature"}
	}

	payload, err := CanonicalJSON(b.signableCopy())
	if err != nil {
		return VerifyError{Reason: "cannot serialise bundle: " + err.Error()}
	}
	sum := sha256.Sum256(payload)
	if hex.EncodeToString(sum[:]) != b.PayloadHash {
		return VerifyError{Reason: "payload hash does not match the contents — a field was changed after the bundle was issued"}
	}

	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(b.PayloadHash))
	if !hmac.Equal([]byte(hex.EncodeToString(mac.Sum(nil))), []byte(b.Signature)) {
		return VerifyError{Reason: "signature does not match — the bundle was not issued by this server"}
	}
	return nil
}

// HashSecret returns the hash a holder can compare a candidate value against.
//
// The form hash is a plain SHA-256 of the canonical form JSON with no salt on purpose:
// verification has to be possible by someone who only has the bundle, and a salted hash
// nobody can recompute proves nothing.
func HashSecret(canonicalFormJSON []byte) string {
	if len(canonicalFormJSON) == 0 {
		return ""
	}
	sum := sha256.Sum256(canonicalFormJSON)
	return hex.EncodeToString(sum[:])
}

// BuildEvidence assembles a bundle from a record.
type EvidenceInputs struct {
	RecordID   string
	Campaign   string
	IP         string
	ClientPort int
	UserAgent  string
	CreatedAt  time.Time
	Device     map[string]interface{}
	GPS        map[string]interface{}
	Location   map[string]interface{}
	Address    string
	FormData   string
	Issuer     string
}

// NewEvidence builds and signs a bundle.
func NewEvidence(in EvidenceInputs, secret []byte) (EvidenceBundle, error) {
	b := EvidenceBundle{
		Version:    EvidenceVersion,
		RecordID:   in.RecordID,
		Campaign:   in.Campaign,
		IP:         in.IP,
		ClientPort: in.ClientPort,
		UserAgent:  in.UserAgent,
		Device:     in.Device,
		GPS:        in.GPS,
		Location:   in.Location,
		Address:    in.Address,
		IssuedAt:   time.Now().UTC().Format(time.RFC3339),
		Issuer:     in.Issuer,
	}

	if !in.CreatedAt.IsZero() {
		b.CapturedAtUTC = in.CreatedAt.UTC().Format(time.RFC3339)
		b.CapturedAtICT = in.CreatedAt.In(time.FixedZone("ICT", 7*3600)).Format("2006-01-02 15:04:05 -07:00")
		b.CapturedUnix = in.CreatedAt.Unix()
	}

	// Hash the captured form rather than embedding it: the bundle travels.
	if strings.TrimSpace(in.FormData) != "" && in.FormData != "{}" {
		fields := FormFields(in.FormData)
		names := make([]string, 0, len(fields))
		for k := range fields {
			if strings.TrimSpace(fields[k]) != "" {
				names = append(names, k)
			}
		}
		sort.Strings(names)
		b.FormFieldList = names

		var parsed interface{}
		if err := json.Unmarshal([]byte(in.FormData), &parsed); err == nil {
			if canonical, err := CanonicalJSON(parsed); err == nil {
				b.FormHash = HashSecret(canonical)
			}
		}
	}

	// A zero port is left out of the JSON entirely, so it must not appear in the hash
	// either — omitempty already handles that, and Fill hashes what is there.
	if err := b.Fill(secret); err != nil {
		return EvidenceBundle{}, err
	}
	return b, nil
}

// HumanSummary renders the bundle as lines a person can read, for the top of a printed
// export or a chat message.
func (b EvidenceBundle) HumanSummary() []string {
	lines := []string{
		"EVIDENCE RECORD",
		"",
		"Record ID    : " + b.RecordID,
	}
	if b.Campaign != "" {
		lines = append(lines, "Campaign     : "+b.Campaign)
	}
	lines = append(lines,
		"Captured UTC : "+b.CapturedAtUTC,
		"Captured ICT : "+b.CapturedAtICT,
	)
	if b.IP != "" {
		ip := b.IP
		if b.ClientPort > 0 {
			ip = fmt.Sprintf("%s:%d", b.IP, b.ClientPort)
		}
		lines = append(lines, "Source       : "+ip)
	}
	if b.Address != "" {
		lines = append(lines, "Address      : "+b.Address)
	}
	if len(b.FormFieldList) > 0 {
		lines = append(lines, "Fields seen  : "+strings.Join(b.FormFieldList, ", ")+" (values hashed, not included)")
	}
	lines = append(lines,
		"",
		"Payload SHA256 : "+b.PayloadHash,
		"Signature      : "+b.Signature,
		"Issued at      : "+b.IssuedAt,
	)
	if b.Issuer != "" {
		lines = append(lines, "Issued by      : "+b.Issuer)
	}
	lines = append(lines,
		"",
		"This record states what one server observed. It carries no legal authority;",
		"it is evidence that can be checked, not a document that compels anyone.",
	)
	return lines
}
