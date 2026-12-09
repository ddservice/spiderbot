package database

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestNoSQLiteOnlySQLInSources guards the portability work: the production
// database is PostgreSQL, which does not understand SQLite-only syntax.
//
// Without Docker/Postgres available in CI this static check is the cheapest
// way to keep regressions from sneaking back in.
func TestNoSQLiteOnlySQLInSources(t *testing.T) {
	root := filepath.Join("..", "..")

	badPatterns := []struct {
		name string
		re   *regexp.Regexp
	}{
		{"datetime('now')", regexp.MustCompile(`datetime\('now'`)},
		{"AUTOINCREMENT outside adaptSchema", regexp.MustCompile(`AUTOINCREMENT`)},
		{"postgres-only $N placeholder", regexp.MustCompile(`\$\d`)},
	}

	// adaptSchema legitimately contains the AUTOINCREMENT token it rewrites.
	allowlist := map[string]bool{
		filepath.Join(root, "internal", "database", "database.go"):      true,
		filepath.Join(root, "internal", "database", "database_test.go"): true,
	}

	offenders := map[string][]string{}
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			base := filepath.Base(path)
			if base == ".git" || base == "node_modules" || base == ".local-archive" || base == "mobile" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, rerr := os.ReadFile(path)
		if rerr != nil {
			return nil
		}
		text := string(src)
		for _, bp := range badPatterns {
			if !bp.re.MatchString(text) {
				continue
			}
			if bp.name == "AUTOINCREMENT outside adaptSchema" && allowlist[path] {
				continue
			}
			if bp.name == "datetime('now')" && strings.HasSuffix(path, "database_test.go") {
				continue
			}
			offenders[bp.name] = append(offenders[bp.name], path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}

	for pattern, files := range offenders {
		for _, f := range files {
			rel, _ := filepath.Rel(root, f)
			t.Errorf("%s found in %s", pattern, rel)
		}
	}
}
