package services

import (
	"os"
	"strings"
	"testing"
)

// TestReportQueryMatchesScan is the guard for a class of bug that has now bitten
// twice: a column added to buildFullReport's SELECT without a matching Scan
// destination.
//
// The failure mode is quiet in the worst way. The query succeeds, the Scan fails,
// buildFullReport returns an error, and the only symptom is that no notification
// ever arrives — which looks like a LINE problem, not a SQL one. Counting both
// sides here turns a silent runtime failure into a test failure.
func TestReportQueryMatchesScan(t *testing.T) {
	data, err := os.ReadFile("service.go")
	if err != nil {
		t.Fatalf("read service.go: %v", err)
	}
	src := string(data)

	idx := strings.Index(src, "func (s *NotificationService) buildFullReport")
	if idx < 0 {
		t.Fatal("buildFullReport not found")
	}
	body := src[idx:]
	if end := strings.Index(body, "\nfunc "); end > 0 {
		body = body[:end]
	}

	selStart := strings.Index(body, "SELECT")
	scanIdx := strings.Index(body, ".Scan(")
	if selStart < 0 || scanIdx < 0 || scanIdx < selStart {
		t.Fatal("could not locate the SELECT and Scan in buildFullReport")
	}

	selText := body[selStart:scanIdx]
	if q := strings.Index(selText, "`"); q > 0 {
		selText = selText[:q]
	}

	columns := countTopLevelCommas(selText) + 1

	scanText := body[scanIdx:]
	if close := strings.Index(scanText, ")"); close > 0 {
		scanText = scanText[:close]
	}
	destinations := strings.Count(scanText, "&")

	if columns != destinations {
		t.Fatalf("buildFullReport selects %d columns but scans %d destinations", columns, destinations)
	}
}

// TestCountTopLevelCommas makes sure the counter is right before it is trusted to
// police the query. Only commas outside parentheses separate columns.
func TestCountTopLevelCommas(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"a", 0},
		{"a, b", 1},
		{"COALESCE(a, '')", 0},    // comma is nested
		{"COALESCE(a, ''), b", 1}, // one top-level
		{"CAST(a AS TEXT), COALESCE(b, 0), c", 2},               // three items
		{"COALESCE(CAST(a AS TEXT), ''), COALESCE(b, 0), c", 2}, // three items, nested commas
		{"a, b, c, d", 3},
		{"", 0},
	}
	for _, c := range cases {
		if got := countTopLevelCommas(c.in); got != c.want {
			t.Fatalf("countTopLevelCommas(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

// TestReportQueryHasClientPort pins the specific column this guard was written
// alongside: the source port must stay in the report query.
func TestReportQueryHasClientPort(t *testing.T) {
	data, err := os.ReadFile("service.go")
	if err != nil {
		t.Fatalf("read service.go: %v", err)
	}
	src := string(data)
	if !strings.Contains(src, "COALESCE(client_port, 0)") {
		t.Error("report query should select client_port")
	}
	if !strings.Contains(src, "&clientPort") {
		t.Error("report query should scan client_port")
	}
	if !strings.Contains(src, "Source Port") {
		t.Error("report should print the source port line")
	}
}

// countTopLevelCommas counts commas outside parentheses, so COALESCE(a, b) counts
// as one selected column rather than two.
func countTopLevelCommas(s string) int {
	depth, count := 0, 0
	for _, r := range s {
		switch r {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				count++
			}
		}
	}
	return count
}
