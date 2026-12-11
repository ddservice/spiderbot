package services

import (
	"strings"
	"testing"
)

// TestAnalyzeEmailParsesWithoutDNS keeps the parse path testable offline, which is
// also the path the report uses when the resolver is unavailable.
func TestAnalyzeEmailParsesWithoutDNS(t *testing.T) {
	e := AnalyzeEmail("Somchai.W@Example.COM", false)
	if !e.Valid {
		t.Fatalf("should be valid: %+v", e)
	}
	if e.Local != "somchai.w" {
		t.Fatalf("local = %q", e.Local)
	}
	if e.Domain != "example.com" {
		t.Fatalf("domain = %q", e.Domain)
	}
	if !strings.Contains(e.Note, "รูปแบบ") {
		t.Fatalf("note should say only the shape was checked: %q", e.Note)
	}
}

// TestAnalyzeEmailRejectsMalformed covers the values a victim mis-types.
func TestAnalyzeEmailRejectsMalformed(t *testing.T) {
	for _, raw := range []string{
		"", "no-at-sign", "user@", "@domain.com", "user@nodot", "user@ space.com",
	} {
		e := AnalyzeEmail(raw, false)
		if e.Valid {
			t.Fatalf("AnalyzeEmail(%q) should be invalid", raw)
		}
	}
}

// TestAnalyzeEmailFlagsDisposable is the useful signal: a throwaway mailbox means
// the operator should not spend effort on that identity.
func TestAnalyzeEmailFlagsDisposable(t *testing.T) {
	e := AnalyzeEmail("victim@mailinator.com", false)
	if !e.Valid || !e.Disposable {
		t.Fatalf("should be flagged disposable: %+v", e)
	}
	if !strings.Contains(e.Note, "ชั่วคราว") {
		t.Fatalf("note = %q", e.Note)
	}
}

// TestAnalyzeEmailFlagsRoleAccount keeps shared mailboxes out of the person bucket.
func TestAnalyzeEmailFlagsRoleAccount(t *testing.T) {
	for _, raw := range []string{"admin@example.com", "info@example.com", "support+th@example.com"} {
		e := AnalyzeEmail(raw, false)
		if !e.Role {
			t.Fatalf("AnalyzeEmail(%q) should be a role account", raw)
		}
	}
	// A normal name must not be misread as a role.
	if e := AnalyzeEmail("admin.kanha@example.com", false); e.Role {
		t.Fatalf("personal address flagged as role: %+v", e)
	}
}

// TestEmailDescribeStatesScope stops the report from implying the mailbox was
// verified — only the domain can be checked without sending mail.
func TestEmailDescribeStatesScope(t *testing.T) {
	e := AnalyzeEmail("somchai@example.com", false)
	lines := strings.Join(e.Describe(), "\n")
	if !strings.Contains(lines, "somchai@example.com") {
		t.Fatalf("address missing: %s", lines)
	}
	if !strings.Contains(lines, "example.com") {
		t.Fatalf("domain missing: %s", lines)
	}
	if !strings.Contains(lines, "รูปแบบ") {
		t.Fatalf("scope not stated: %s", lines)
	}
}

// TestEmailFromFormData finds the address however the field is named.
func TestEmailFromFormData(t *testing.T) {
	cases := map[string]string{
		`{"fields":{"email":"a@b.com"}}`:  "a@b.com",
		`{"fields":{"e-mail":"c@d.com"}}`: "c@d.com",
		`{"fields":{"mail":"e@f.com"}}`:   "e@f.com",
		`{"fields":{"username":"nope"}}`:  "",
		`{"fields":{"email":"bad@nope"}}`: "bad@nope",
	}
	for form, want := range cases {
		if got := emailFromFormData(form); got != want {
			t.Fatalf("emailFromFormData(%s) = %q, want %q", form, got, want)
		}
	}
}

// TestDisposableListHasNoEmptyEntries keeps the map honest (a typo would silently
// match nothing).
func TestDisposableListHasNoEmptyEntries(t *testing.T) {
	for domain, v := range disposableDomains {
		if !v || !strings.Contains(domain, ".") || strings.Contains(domain, " ") {
			t.Fatalf("bad disposable entry %q", domain)
		}
	}
	for role, v := range roleAccounts {
		if !v || role == "" || strings.Contains(role, " ") {
			t.Fatalf("bad role entry %q", role)
		}
	}
}
