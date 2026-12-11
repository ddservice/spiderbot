package services

import (
	"strings"
	"testing"
)

// TestPhoneIntelThaiMobile covers the common case an operator sees.
func TestPhoneIntelThaiMobile(t *testing.T) {
	cases := []struct {
		raw     string
		want    string
		carrier string
	}{
		{"0812345678", "0812345678", "AIS"},
		{"081-234-5678", "0812345678", "AIS"},
		{"+66812345678", "0812345678", "AIS"},
		{"66812345678", "0812345678", "AIS"},
		{"0891234567", "0891234567", "True"},
	}
	for _, c := range cases {
		got := PhoneIntelOf(c.raw)
		if got.Normalized != c.want {
			t.Fatalf("PhoneIntelOf(%q).Normalized = %q, want %q", c.raw, got.Normalized, c.want)
		}
		if !got.Valid {
			t.Fatalf("PhoneIntelOf(%q) should be valid", c.raw)
		}
		if got.Carrier != c.carrier {
			t.Fatalf("PhoneIntelOf(%q).Carrier = %q, want %q", c.raw, got.Carrier, c.carrier)
		}
	}
}

// TestPhoneIntelStatesTheMNPCaveat is the honesty rule: after number portability
// the prefix no longer proves the current carrier, and the report must say so.
func TestPhoneIntelStatesTheMNPCaveat(t *testing.T) {
	got := PhoneIntelOf("0812345678")
	if !strings.Contains(got.Note, "MNP") {
		t.Fatalf("note should mention number portability: %q", got.Note)
	}
	if !strings.Contains(got.Describe(), "ค่ายเดิม") {
		t.Fatalf("describe should say the carrier is historic: %q", got.Describe())
	}
}

// TestPhoneIntelRejectsImplausible avoids dressing up a junk value.
func TestPhoneIntelRejectsImplausible(t *testing.T) {
	for _, raw := range []string{"", "123", "123456789012345678", "abcdef"} {
		got := PhoneIntelOf(raw)
		if got.Valid {
			t.Fatalf("PhoneIntelOf(%q) should not be valid", raw)
		}
		if got.Valid && got.Carrier != "" {
			t.Fatalf("invalid number should not claim a carrier")
		}
	}
}

// TestAnalyzeCredentialFlagsJunk is the pipal-style judgement: a made-up value must
// not be presented as a usable credential.
func TestAnalyzeCredentialFlagsJunk(t *testing.T) {
	junk := []string{"123456", "000000", "password", "abc123", "111111", "1234"}
	for _, v := range junk {
		q := AnalyzeCredential(v)
		if q.LooksReal {
			t.Fatalf("%q was judged real: %s", v, q.Describe())
		}
		if q.CommonHit == "" && len(q.Reasons) == 0 {
			t.Fatalf("%q got no reason for being doubted", v)
		}
	}
}

// TestAnalyzeCredentialAcceptsPlausible keeps a genuine-looking password usable.
func TestAnalyzeCredentialAcceptsPlausible(t *testing.T) {
	for _, v := range []string{"P@ssw0rd123", "MyD0g!sCute", "Somchai2569x"} {
		q := AnalyzeCredential(v)
		if !q.LooksReal {
			t.Fatalf("%q should look real: %s", v, q.Describe())
		}
		if q.CommonHit != "" {
			t.Fatalf("%q matched the common list", v)
		}
	}
}

// TestAnalyzeCredentialSequenceDetection covers runs and repeats specifically.
func TestAnalyzeCredentialSequenceDetection(t *testing.T) {
	if q := AnalyzeCredential("987654"); q.LooksReal {
		t.Fatalf("descending run judged real: %s", q.Describe())
	}
	if q := AnalyzeCredential("aaaaaaa"); q.LooksReal {
		t.Fatalf("repeated characters judged real: %s", q.Describe())
	}
	if !isSequential("12345") || !isSequential("54321") {
		t.Fatal("sequential detection broken")
	}
	if isSequential("13579") {
		t.Fatal("13579 is not sequential")
	}
}

// TestShannonEntropy makes sure the measure is not inverted or zero for real input.
func TestShannonEntropy(t *testing.T) {
	if e := shannon("aaaaaaaa"); e != 0 {
		t.Fatalf("single char entropy = %v, want 0", e)
	}
	mixed := shannon("P@ssw0rd123")
	repeated := shannon("aaaaaaaa")
	if mixed <= repeated {
		t.Fatalf("mixed entropy %v should exceed repeated %v", mixed, repeated)
	}
	if mixed < 1 || mixed > 5 {
		t.Fatalf("mixed entropy %v is outside a sane range", mixed)
	}
}

// TestEntityLinkLines reads clearly in both cases.
func TestEntityLinkLines(t *testing.T) {
	fresh := EntityLink{SameDeviceRecords: 1, SameIPRecords: 1, ReturnVisitor: false}
	lines := fresh.Lines()
	if len(lines) != 1 || !strings.Contains(lines[0], "ผู้เข้าชมใหม่") {
		t.Fatalf("fresh visitor lines = %v", lines)
	}

	known := EntityLink{SameDeviceRecords: 4, SameIPRecords: 3, ReturnVisitor: true,
		Campaigns: []string{"รางวัล A", "การ์ด B"}}
	lines = known.Lines()
	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, "ผู้เข้าชมซ้ำ") {
		t.Fatalf("return visitor not reported: %v", lines)
	}
	if !strings.Contains(joined, "รางวัล A") {
		t.Fatalf("campaign linkage missing: %v", lines)
	}
}

// TestOnlyDigits strips formatting but keeps order.
func TestOnlyDigits(t *testing.T) {
	if got := onlyDigits("081-234 5678"); got != "0812345678" {
		t.Fatalf("onlyDigits = %q", got)
	}
	if got := onlyDigits("abc"); got != "" {
		t.Fatalf("onlyDigits(abc) = %q", got)
	}
}

// TestOneTimeCodeVerdictIsShapeBased keeps an OTP from being judged with password
// criteria: every valid 6-digit code would otherwise read as "suspicious" because
// it uses a single character class by design.
func TestOneTimeCodeVerdictIsShapeBased(t *testing.T) {
	cases := map[string]string{
		"482913":   "6 หลัก",
		"1234":     "4 หลัก",
		"12345678": "ยาวกว่าปกติ",
		"12ab34":   "อักขระอื่นปน",
		"":         "ไม่ใช่ตัวเลข",
	}
	for value, want := range cases {
		if got := oneTimeCodeVerdict(value); !strings.Contains(got, want) {
			t.Fatalf("oneTimeCodeVerdict(%q) = %q, want it to mention %q", value, got, want)
		}
	}
}

// TestCredentialLinesSeparateOTPFromPassword proves the split happens in the report.
func TestCredentialLinesSeparateOTPFromPassword(t *testing.T) {
	form := `{"fields":{"otp":"482913","password":"P@ssw0rd123"},"submitted":true}`
	lines := credentialQualityLines(form)
	joined := strings.Join(lines, "\n")

	if strings.Contains(joined, "คุณภาพOTP") {
		t.Fatalf("OTP should not get a quality verdict: %s", joined)
	}
	if !strings.Contains(joined, "OTP: 6 หลัก") {
		t.Fatalf("OTP shape not reported: %s", joined)
	}
	if !strings.Contains(joined, "คุณภาพรหัสผ่าน") {
		t.Fatalf("password quality missing: %s", joined)
	}
	if !strings.Contains(joined, "ดูเหมือนรหัสจริง") {
		t.Fatalf("strong password misjudged: %s", joined)
	}
}
