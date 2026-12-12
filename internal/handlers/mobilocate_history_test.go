package handlers

import (
	"os"
	"strings"
	"testing"
)

// TestHistoryQueryCastsAndScansNullables guards a defect that made the panel show an
// empty track while the database held the whole route.
//
// location_history has four optional numeric columns. Scanning a NULL into a float64
// makes Scan fail, and the loop treated the failure as "skip this row" — so a track
// written correctly came back as zero points. The columns must be declared as Null
// types, and session_id / timestamp must be cast so the targets are plain strings on
// SQLite as well as PostgreSQL.
func TestHistoryQueryCastsAndScansNullables(t *testing.T) {
	data, err := os.ReadFile("mobilocate_handler.go")
	if err != nil {
		t.Fatalf("read mobilocate_handler.go: %v", err)
	}
	src := string(data)

	required := []string{
		"CAST(session_id AS TEXT)",
		`CAST("timestamp" AS TEXT)`,
		"sql.NullFloat64",
	}
	for _, want := range required {
		if !strings.Contains(src, want) {
			t.Errorf("history query is missing %s", want)
		}
	}

	// The declaration is what matters: the columns must be Null types, not bare
	// float64. Their addresses are still taken in the Scan call, which is correct.
	if strings.Contains(src, "var acc, alt, spd, hdg float64") {
		t.Error("history scan declares the optional columns as bare float64")
	}
}

// TestHistoryAssignsOnlyValidValues keeps a NULL from becoming a real zero on the way
// out: a missing altitude is not "0 metres above sea level".
func TestHistoryAssignsOnlyValidValues(t *testing.T) {
	data, err := os.ReadFile("mobilocate_handler.go")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	src := string(data)

	if !strings.Contains(src, "if acc.Valid {") {
		t.Error("accuracy should only be assigned when present")
	}
	if !strings.Contains(src, "if hdg.Valid {") {
		t.Error("heading should only be assigned when present")
	}
}

// TestHistorySkipsAreLogged stops a bad row disappearing without trace.
func TestHistorySkipsAreLogged(t *testing.T) {
	data, err := os.ReadFile("mobilocate_handler.go")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !strings.Contains(string(data), "skipping unreadable location row") {
		t.Error("an unreadable row should be logged, not silently dropped")
	}
}
