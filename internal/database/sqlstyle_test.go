package database

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestNoSQLValueConcatenation enforces parameterised SQL.
//
// Every user-supplied value must travel through a placeholder (?) instead of
// being spliced into the statement text. The two patterns below are the
// signature of the old style:
//
//	"... WHERE id = '" + id + "'"
//	"... VALUES ('" + value + "', ...)"
func TestNoSQLValueConcatenation(t *testing.T) {
	root := filepath.Join("..", "..", "internal")

	// Quotes being opened/closed around a Go expression: the injection smell.
	openQuote := regexp.MustCompile(`'"\s*\+\s*[\w(]`)
	closeQuote := regexp.MustCompile(`[\w)]\s*\+\s*"'\s*[,)]`)

	// Files that legitimately contain such literals.
	allowlist := map[string]bool{
		// Seed data built entirely from compile-time constants.
		filepath.Join(root, "database", "database.go"): true,
	}

	var offenders []string

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		if allowlist[path] {
			return nil
		}

		f, ferr := os.Open(path)
		if ferr != nil {
			return nil
		}
		defer f.Close()

		scanner := bufio.NewScanner(f)
		line := 0
		for scanner.Scan() {
			line++
			text := scanner.Text()
			if openQuote.MatchString(text) || closeQuote.MatchString(text) {
				rel, _ := filepath.Rel(root, path)
				offenders = append(offenders, rel+":"+itoa(line)+"  "+strings.TrimSpace(text))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}

	for _, o := range offenders {
		t.Errorf("SQL value concatenation (use ? placeholders): %s", o)
	}
}

// TestNoBareUUIDCoalesce guards another PostgreSQL-only failure: the
// production schema types id/user FK columns as uuid, and COALESCE(uuid_col,
// ”) makes Postgres resolve the common type to uuid and cast ” to uuid at
// parse time → "invalid input syntax for type uuid: \"\"". UUID columns must
// be CAST(... AS TEXT) first (works on SQLite too, where they are TEXT).
func TestNoBareUUIDCoalesce(t *testing.T) {
	root := filepath.Join("..", "..")
	columns := []string{
		"user_id", "target_id", "template_id", "photo_id", "campaign_id",
		"session_id", "geofence_id", "zero_campaign_id", "created_by",
		"resource_id",
	}
	re := regexp.MustCompile(`COALESCE\(\s*(` + strings.Join(columns, "|") + `)\s*,\s*''\s*\)`)

	var offenders []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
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
		for i, line := range strings.Split(string(src), "\n") {
			if re.MatchString(line) {
				rel, _ := filepath.Rel(root, path)
				offenders = append(offenders, rel+":"+itoa(i+1)+"  "+strings.TrimSpace(line))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}

	for _, o := range offenders {
		t.Errorf("COALESCE on uuid column without CAST(... AS TEXT): %s", o)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

// TestNoBareTimestampCoalesce guards a PostgreSQL-only failure: COALESCE on a
// timestamptz column with a text fallback raises
// "COALESCE types timestamp with time zone and text cannot be matched".
// Timestamps must be CAST(... AS TEXT) first, which also works on SQLite.
func TestNoBareTimestampCoalesce(t *testing.T) {
	root := filepath.Join("..", "..", "internal")
	columns := []string{
		"scheduled_at", "expires_at", "created_at", "updated_at",
		"session_started", "session_ended", "last_triggered",
		"last_health_check", "last_interaction", "last_active_at",
		"registered_at", "timestamp",
	}
	re := regexp.MustCompile(`COALESCE\(\s*(` + strings.Join(columns, "|") + `)\s*,\s*''\s*\)`)

	var offenders []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, rerr := os.ReadFile(path)
		if rerr != nil {
			return nil
		}
		for i, line := range strings.Split(string(src), "\n") {
			if re.MatchString(line) {
				rel, _ := filepath.Rel(root, path)
				offenders = append(offenders, rel+":"+itoa(i+1)+"  "+strings.TrimSpace(line))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	for _, o := range offenders {
		t.Errorf("timestamp COALESCE without CAST(... AS TEXT): %s", o)
	}
}
