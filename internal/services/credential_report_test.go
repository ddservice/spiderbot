package services

import (
	"strings"
	"testing"
)

// TestCredentialReportShowsTypedValues is the core promise of the capture
// layer: the operator sees exactly what the victim typed.
func TestCredentialReportShowsTypedValues(t *testing.T) {
	formData := `{"fields":{"username":"somchai@example.com","password":"P@ssw0rd123"},` +
		`"forms":["login"],"submitted":true,"events":9}`

	lines, summary := credentialReport(formData)

	if len(lines) == 0 {
		t.Fatal("no credential lines produced")
	}

	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, "P@ssw0rd123") {
		t.Fatalf("password missing from report:\n%s", joined)
	}
	if !strings.Contains(joined, "somchai@example.com") {
		t.Fatalf("username missing from report:\n%s", joined)
	}
	if !strings.Contains(joined, "กดส่งแล้ว") {
		t.Fatalf("submit state missing:\n%s", joined)
	}
	if !strings.Contains(joined, "login") {
		t.Fatalf("form name missing:\n%s", joined)
	}

	// The summary goes near the top of a long message: it must name the secret
	// without leaking it.
	if !strings.Contains(summary, "password") {
		t.Fatalf("summary does not mention the password field: %q", summary)
	}
	if strings.Contains(summary, "P@ssw0rd123") {
		t.Fatalf("summary leaks the secret: %q", summary)
	}
	if !strings.Contains(summary, "somchai@example.com") {
		t.Fatalf("summary should carry the non-secret value: %q", summary)
	}
}

// TestCredentialReportPasswordFirst checks ordering: the secret is what the
// operator looks for, so it must not be buried under less important fields.
func TestCredentialReportPasswordFirst(t *testing.T) {
	formData := `{"fields":{"email":"a@b.c","search":"x","password":"secret1","pin":"1234"}}`
	lines, _ := credentialReport(formData)
	if len(lines) < 4 {
		t.Fatalf("expected at least 4 lines, got %d", len(lines))
	}
	first := lines[0]
	if !strings.Contains(first, "pin") && !strings.Contains(first, "password") {
		t.Fatalf("first line should be a secret field, got %q", first)
	}
}

// TestCredentialReportMarksUnsubmitted covers the case that matters most: the
// victim typed a password and closed the page without pressing submit.
func TestCredentialReportMarksUnsubmitted(t *testing.T) {
	formData := `{"fields":{"password":"typed-but-not-sent"},"submitted":false,"events":3}`
	lines, _ := credentialReport(formData)
	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, "ยังไม่กดส่ง") {
		t.Fatalf("unsubmitted state not reported:\n%s", joined)
	}
	if !strings.Contains(joined, "typed-but-not-sent") {
		t.Fatalf("value from an unsubmitted form was dropped:\n%s", joined)
	}
}

// TestCredentialReportEmptyStates keeps the report clean when nothing was typed.
func TestCredentialReportEmptyStates(t *testing.T) {
	for _, input := range []string{"", "   ", "{}", `{"fields":{}}`, "not-json"} {
		lines, summary := credentialReport(input)
		if len(lines) != 0 || summary != "" {
			t.Fatalf("input %q produced output: %v / %q", input, lines, summary)
		}
	}
}

// TestCredentialReportSkipsBlankValues avoids a line per untouched field.
func TestCredentialReportSkipsBlankValues(t *testing.T) {
	formData := `{"fields":{"username":"","password":"real-pass","captcha":""}}`
	lines, _ := credentialReport(formData)
	joined := strings.Join(lines, "\n")
	if strings.Contains(joined, "username") {
		t.Fatalf("blank field should be skipped:\n%s", joined)
	}
	if !strings.Contains(joined, "real-pass") {
		t.Fatalf("non-blank field missing:\n%s", joined)
	}
}
