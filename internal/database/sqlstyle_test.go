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
