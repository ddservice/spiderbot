package services

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// inetColumns are the columns that hold a PostgreSQL `inet` or an `inet`-like
// value. Comparing or COALESCE-ing them against a text literal raises
// "invalid input syntax for type inet" at runtime, which is a 500 for the caller
// and, in the report path, a silently missing notification.
var inetColumns = []string{"ip_address", "webrtc_leak"}

// bareCoalesce matches COALESCE(<inet column>, ” ) with no host()/cast around it.
func bareCoalesce(sql, column string) bool {
	re := regexp.MustCompile(`(?i)coalesce\s*\(\s*` + regexp.QuoteMeta(column) + `\s*,\s*''\s*\)`)
	return re.MatchString(sql)
}

// TestNoBareInetCoalesce is the guard for the production failure:
//
//	read data_record: ERROR: invalid input syntax for type inet: "" (SQLSTATE=22P02)
//	Failed to build full report
//
// Every place that reads an inet column must go through host() or a text cast.
func TestNoBareInetCoalesce(t *testing.T) {
	root := filepath.Join("..", "..", "internal")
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
		sqlText := string(data)
		for _, col := range inetColumns {
			if bareCoalesce(sqlText, col) {
				t.Errorf("%s: COALESCE(%s, '') needs CAST(%s AS TEXT)", path, col, col)
			}
		}
	}
}

// TestHostIsUsedForInetInReport confirms the report query itself is safe.
func TestHostIsUsedForInetInReport(t *testing.T) {
	data, err := os.ReadFile("service.go")
	if err != nil {
		t.Fatalf("read service.go: %v", err)
	}
	src := string(data)

	if !strings.Contains(src, "COALESCE(CAST(ip_address AS TEXT), '')") {
		t.Error("report query should read ip_address through a text cast")
	}
	if !strings.Contains(src, "COALESCE(CAST(webrtc_leak AS TEXT), '')") {
		t.Error("report query should read webrtc_leak through a text cast")
	}
}
