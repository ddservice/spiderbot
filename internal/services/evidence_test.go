package services

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

var testSecret = []byte("evidence-test-secret-at-least-16")

func sampleEvidence(t *testing.T) EvidenceBundle {
	t.Helper()
	b, err := NewEvidence(EvidenceInputs{
		RecordID:   "rec-1",
		Campaign:   "แคมเปญทดสอบ",
		IP:         "157.85.108.84",
		ClientPort: 52218,
		UserAgent:  "Mozilla/5.0",
		CreatedAt:  time.Date(2026, 12, 12, 3, 46, 49, 0, time.UTC),
		Device:     map[string]interface{}{"model": "SM-A546E", "os": "Android"},
		GPS:        map[string]interface{}{"lat": 13.728, "lng": 100.534, "accuracy": 8.5},
		Location:   map[string]interface{}{"city": "Bangkok"},
		Address:    "281/17 ซอยสีลม 1",
		FormData:   `{"fields":{"phone":"0891234567","otp":"551122"}}`,
		Issuer:     "operator",
	}, testSecret)
	if err != nil {
		t.Fatalf("NewEvidence: %v", err)
	}
	return b
}

// TestEvidenceVerifies is the contract: a freshly issued bundle verifies.
func TestEvidenceVerifies(t *testing.T) {
	b := sampleEvidence(t)
	if err := Verify(b, testSecret); err != nil {
		t.Fatalf("Verify: %v", err)
	}
}

// TestEvidenceCarriesBothTimeForms covers the reason the bundle exists at all: a Thai
// filing uses local time, an international one uses UTC, and a mismatch gets a request
// refused.
func TestEvidenceCarriesBothTimeForms(t *testing.T) {
	b := sampleEvidence(t)
	if b.CapturedAtUTC == "" || b.CapturedAtICT == "" {
		t.Fatalf("missing a timestamp form: utc=%q ict=%q", b.CapturedAtUTC, b.CapturedAtICT)
	}
	if !strings.Contains(b.CapturedAtICT, "+07:00") {
		t.Fatalf("ICT timestamp should carry the offset: %q", b.CapturedAtICT)
	}
	if b.CapturedUnix == 0 {
		t.Fatal("unix timestamp missing")
	}
}

// TestEvidenceDoesNotLeakCredentials is the privacy rule: the document travels, so the
// secret itself must not be inside it.
func TestEvidenceDoesNotLeakCredentials(t *testing.T) {
	b := sampleEvidence(t)
	raw, err := json.Marshal(b)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	text := string(raw)

	for _, secret := range []string{"0891234567", "551122"} {
		if strings.Contains(text, secret) {
			t.Fatalf("bundle contains the captured value %q", secret)
		}
	}
	if b.FormHash == "" {
		t.Fatal("no form hash — the capture cannot be proven at all")
	}
	if len(b.FormFieldList) == 0 {
		t.Fatal("field names should be listed even though values are hashed")
	}
}

// TestEvidenceDetectsAnEditedField is the point of the signature.
func TestEvidenceDetectsAnEditedField(t *testing.T) {
	b := sampleEvidence(t)
	b.IP = "203.0.113.9" // someone edits the source address

	err := Verify(b, testSecret)
	if err == nil {
		t.Fatal("an edited IP verified")
	}
	if !strings.Contains(err.Error(), "hash does not match") {
		t.Fatalf("unhelpful error: %v", err)
	}
}

// TestEvidenceDetectsAForeignSignature separates "edited" from "not ours".
func TestEvidenceDetectsAForeignSignature(t *testing.T) {
	b := sampleEvidence(t)
	if err := Verify(b, []byte("a-different-secret-16-bytes")); err == nil {
		t.Fatal("a bundle verified against another secret")
	} else if !strings.Contains(err.Error(), "signature") {
		t.Fatalf("error should mention the signature: %v", err)
	}
}

// TestEvidenceRejectsAnotherVersion stops an old bundle being checked under new rules.
func TestEvidenceRejectsAnotherVersion(t *testing.T) {
	b := sampleEvidence(t)
	b.Version = "evidence/0"
	if err := Verify(b, testSecret); err == nil {
		t.Fatal("an unknown version verified")
	}
}

// TestEvidenceRejectsMissingHash catches a hand-made document.
func TestEvidenceRejectsMissingHash(t *testing.T) {
	b := sampleEvidence(t)
	b.PayloadHash = ""
	b.Signature = ""
	if err := Verify(b, testSecret); err == nil {
		t.Fatal("a bundle without a hash verified")
	}
}

// TestEvidenceDetectsAnEditedGPS keeps a coordinate from being nudged.
func TestEvidenceDetectsAnEditedGPS(t *testing.T) {
	b := sampleEvidence(t)
	b.GPS["lat"] = 13.9
	if err := Verify(b, testSecret); err == nil {
		t.Fatal("an edited coordinate verified")
	}
}

// TestCanonicalJSONIsStable is what makes a hash meaningful: the same data must
// serialise to the same bytes regardless of map iteration order.
func TestCanonicalJSONIsStable(t *testing.T) {
	a := map[string]interface{}{"b": 2, "a": 1, "c": map[string]interface{}{"z": 1, "y": 2}}
	first, err := CanonicalJSON(a)
	if err != nil {
		t.Fatalf("CanonicalJSON: %v", err)
	}
	for i := 0; i < 20; i++ {
		again, err := CanonicalJSON(a)
		if err != nil {
			t.Fatalf("CanonicalJSON: %v", err)
		}
		if string(again) != string(first) {
			t.Fatalf("unstable under re-serialisation:\n%s\n%s", first, again)
		}
	}
	// Keys must be sorted.
	if !strings.HasPrefix(string(first), `{"a":1,"b":2,`) {
		t.Fatalf("keys are not sorted: %s", first)
	}
}

// TestCanonicalJSONNormalisesNumbers stops 13.7280 and 13.728 hashing differently.
func TestCanonicalJSONNormalisesNumbers(t *testing.T) {
	a, _ := CanonicalJSON(map[string]interface{}{"lat": 13.7280})
	b, _ := CanonicalJSON(map[string]interface{}{"lat": 13.728})
	if string(a) != string(b) {
		t.Fatalf("%s != %s", a, b)
	}

	// A whole number becomes an integer so 1 and 1.0 agree.
	c, _ := CanonicalJSON(map[string]interface{}{"n": 1.0})
	if string(c) != `{"n":1}` {
		t.Fatalf("1.0 serialised as %s", c)
	}
}

// TestCanonicalJSONHandlesNestedArrays covers the device blob, which holds lists.
func TestCanonicalJSONHandlesNestedArrays(t *testing.T) {
	v := map[string]interface{}{"fonts": []interface{}{"Arial", "Tahoma"}, "ok": true}
	got, err := CanonicalJSON(v)
	if err != nil {
		t.Fatalf("CanonicalJSON: %v", err)
	}
	if !strings.Contains(string(got), `"fonts":["Arial","Tahoma"]`) {
		t.Fatalf("nested array mishandled: %s", got)
	}
}

// TestHashSecretIsReproducible is what lets a holder check a candidate value.
func TestHashSecretIsReproducible(t *testing.T) {
	raw := []byte(`{"fields":{"otp":"551122"}}`)
	first := HashSecret(raw)
	if first == "" {
		t.Fatal("empty hash")
	}
	if HashSecret(raw) != first {
		t.Fatal("hash is not reproducible")
	}
	if HashSecret([]byte(`{"fields":{"otp":"111111"}}`)) == first {
		t.Fatal("different values hashed the same")
	}
	if HashSecret(nil) != "" {
		t.Fatal("nil input should hash to empty")
	}
}

// TestHumanSummaryStatesItsLimits keeps the printed record honest: it must not read as
// a legal instrument.
func TestHumanSummaryStatesItsLimits(t *testing.T) {
	lines := strings.Join(sampleEvidence(t).HumanSummary(), "\n")

	for _, want := range []string{"EVIDENCE RECORD", "Captured UTC", "Captured ICT", "Payload SHA256", "Signature"} {
		if !strings.Contains(lines, want) {
			t.Fatalf("summary missing %q", want)
		}
	}
	if !strings.Contains(lines, "no legal authority") {
		t.Fatal("summary must state that it carries no legal authority")
	}
	if strings.Contains(lines, "0891234567") {
		t.Fatal("summary leaked the captured value")
	}
}

// TestEvidenceRoundTripsThroughJSON is how a bundle actually travels: it is serialised,
// sent, and verified on the other side.
func TestEvidenceRoundTripsThroughJSON(t *testing.T) {
	b := sampleEvidence(t)
	raw, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var received EvidenceBundle
	if err := json.Unmarshal(raw, &received); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if err := Verify(received, testSecret); err != nil {
		t.Fatalf("verification after a round trip: %v", err)
	}
}

// TestEvidenceWithoutFormIsStillValid covers a record where nothing was typed.
func TestEvidenceWithoutFormIsStillValid(t *testing.T) {
	b, err := NewEvidence(EvidenceInputs{
		RecordID:  "rec-2",
		IP:        "1.2.3.4",
		CreatedAt: time.Now(),
	}, testSecret)
	if err != nil {
		t.Fatalf("NewEvidence: %v", err)
	}
	if b.FormHash != "" {
		t.Fatal("form hash should be empty when nothing was captured")
	}
	if err := Verify(b, testSecret); err != nil {
		t.Fatalf("Verify: %v", err)
	}
}

// TestEvidenceOmitsZeroPort keeps an unknown port out of the document rather than
// printing ":0", which reads as a real value.
func TestEvidenceOmitsZeroPort(t *testing.T) {
	b := sampleEvidence(t)
	b.ClientPort = 0
	if err := b.Fill(testSecret); err != nil {
		t.Fatalf("Fill: %v", err)
	}
	raw, _ := json.Marshal(b)
	if strings.Contains(string(raw), `"client_port"`) {
		t.Fatalf("zero port was serialised: %s", raw)
	}
}
