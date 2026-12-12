package handlers

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestNoNullIfOnParameters guards a portability trap that broke the bait endpoint.
//
// NULLIF(?, ”) hands the database a text value for a uuid column, and PostgreSQL
// refuses to cast text to uuid implicitly:
//
//	column "target_id" is of type uuid but expression is of type text
//
// The portable way to send NULL is an untyped nil from Go, which database/sql transmits
// as NULL and SQLite accepts the same way.
func TestNoNullIfOnParameters(t *testing.T) {
	root := filepath.Join("..")
	re := regexp.MustCompile(`(?i)NULLIF\s*\(\s*\?\s*,`)

	var files []string
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") ||
			strings.HasSuffix(path, "_test.go") {
			return nil
		}
		files = append(files, path)
		return nil
	})

	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if loc := re.FindStringIndex(string(data)); loc != nil {
			t.Errorf("%s: NULLIF(?, ...) on a query parameter — pass a nil interface{} instead", path)
		}
	}
}

// TestBaitPickerUsesTheCategory pins the behaviour that makes one call enough.
func TestBaitPickerUsesTheCategory(t *testing.T) {
	data, err := os.ReadFile("bait_handler.go")
	if err != nil {
		t.Fatalf("read bait_handler.go: %v", err)
	}
	src := string(data)

	if !strings.Contains(src, "BaitCategoryCount(category)") {
		t.Error("the handler should validate the category it was given")
	}
	if !strings.Contains(src, "WHERE status = 'active' AND category = ?") {
		t.Error("the template should be selected from the category")
	}
}
