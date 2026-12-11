package services

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The local test database is SQLite, but production is PostgreSQL, and the two
// schemas do not agree on every column type. Three separate production failures
// came from that gap:
//
//	COALESCE(user_id, '')          -> invalid input syntax for type uuid
//	COALESCE(ip_address, '')       -> invalid input syntax for type inet
//	COALESCE(touch_enabled, 0)     -> COALESCE types boolean and integer
//
// Each was invisible locally because SQLite is permissive. The fix everywhere is a
// CAST, and this test pins the columns whose type differs by deployment.

// typedColumns lists columns whose declaration differs between the SQLite schema
// used in tests (INTEGER) and PostgreSQL in production (BOOLEAN / INET).
var typedColumns = map[string]string{
	"touch_enabled":   "boolean on PostgreSQL, integer on SQLite",
	"webvpn_detected": "boolean on PostgreSQL, integer on SQLite",
	"ip_address":      "inet on PostgreSQL, text on SQLite",
	"webrtc_leak":     "inet on PostgreSQL, text on SQLite",
	"user_id":         "uuid on PostgreSQL, text on SQLite",
	"campaign_id":     "uuid on PostgreSQL, text on SQLite",
}

// bareLiteralCoalesce matches COALESCE(<column>, <literal>) with no CAST around
// the column, which is what breaks when the two engines disagree.
func bareLiteralCoalesce(sql, column string) bool {
	re := regexp.MustCompile(`(?i)coalesce\s*\(\s*` + regexp.QuoteMeta(column) + `\s*,`)
	return re.MatchString(sql)
}

// TestNoBareCoalesceOnTypedColumns walks the source and fails when one of these
// columns is coalesced without a CAST.
func TestNoBareCoalesceOnTypedColumns(t *testing.T) {
	root := filepath.Join("..")
	var files []string
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		if strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			files = append(files, path)
		}
		return nil
	})
	if len(files) == 0 {
		t.Fatal("no source files found")
	}

	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		src := string(data)
		for col, why := range typedColumns {
			if bareLiteralCoalesce(src, col) {
				t.Errorf("%s: COALESCE(%s, ...) needs CAST(%s AS …) — %s", path, col, col, why)
			}
		}
	}
}

// TestReportQueryCastsEveryTypedColumn pins the exact report query, because it is
// the one that silently swallowed every notification.
func TestReportQueryCastsEveryTypedColumn(t *testing.T) {
	data, err := os.ReadFile("service.go")
	if err != nil {
		t.Fatalf("read service.go: %v", err)
	}
	src := string(data)

	required := []string{
		"CAST(ip_address AS TEXT)",
		"CAST(webrtc_leak AS TEXT)",
		"CAST(touch_enabled AS INTEGER)",
		"CAST(webvpn_detected AS INTEGER)",
	}
	for _, want := range required {
		if !strings.Contains(src, want) {
			t.Errorf("report query is missing %s", want)
		}
	}
}
