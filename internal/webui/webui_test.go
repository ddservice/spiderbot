package webui

import (
	"io"
	"io/fs"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

// Small aliases keep the test readable without importing io/fs everywhere.
func fsReadDir(root fs.FS, name string) ([]string, error) {
	entries, err := fs.ReadDir(root, name)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	return names, nil
}

func fsReadFile(root fs.FS, name string) ([]byte, error) {
	return fs.ReadFile(root, name)
}

// newApp mounts the SPA exactly as cmd/server does.
func newApp(t *testing.T) *fiber.App {
	t.Helper()
	app := fiber.New()
	Serve(app)
	return app
}

func get(t *testing.T, app *fiber.App, path string) (int, string, string) {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return resp.StatusCode, string(body), resp.Header.Get("Cache-Control")
}

// isSPADocument reports whether the body is the SPA shell. It accepts both the
// real Vite build (mounts into #root) and the committed placeholder that keeps
// `go build` working before the first npm build, so the routing tests do not
// depend on which one is present in the checkout.
func isSPADocument(body string) bool {
	if strings.Contains(body, `id="root"`) {
		return true
	}
	return strings.Contains(body, "SPA_PLACEHOLDER")
}

// TestServesIndex covers the entry points, including the trailing-slash case
// that used to redirect forever (Fiber treats /app and /app/ as one route).
func TestServesIndex(t *testing.T) {
	app := newApp(t)

	for _, path := range []string{"/app", "/app/"} {
		status, body, _ := get(t, app, path)
		if status != 200 {
			t.Fatalf("GET %s status = %d, want 200", path, status)
		}
		if !isSPADocument(body) {
			t.Fatalf("GET %s did not return the SPA index", path)
		}
	}
}

// TestSPAFallback proves deep links (LIFF state paths, refreshes) return the
// index instead of a 404.
func TestSPAFallback(t *testing.T) {
	app := newApp(t)

	for _, path := range []string{
		"/app/admin/dashboard",
		"/app/member/campaigns",
		"/app/member/new",
		"/app/?liff.state=%2Fmember%2Fnew",
	} {
		status, body, cache := get(t, app, path)
		if status != 200 {
			t.Fatalf("GET %s status = %d, want 200", path, status)
		}
		if !isSPADocument(body) {
			t.Fatalf("GET %s did not fall back to index", path)
		}
		if cache != "no-cache" {
			t.Fatalf("GET %s cache-control = %q, want no-cache", path, cache)
		}
	}
}

// TestHashedAssetCache verifies real files are served with an immutable cache
// and a JS content type, while index stays uncached.
func TestHashedAssetCache(t *testing.T) {
	app := newApp(t)

	status, _, cache := get(t, app, "/app/index.html")
	if status != 200 {
		t.Fatalf("index status = %d", status)
	}
	if cache != "no-cache" {
		t.Fatalf("index cache-control = %q, want no-cache", cache)
	}

	root := FS()
	entries, err := fsReadDir(root, "assets")
	if err != nil || len(entries) == 0 {
		t.Skip("no built assets in this checkout (placeholder build)")
	}
	name := entries[0]
	status, body, cache := get(t, app, "/app/assets/"+name)
	if status != 200 {
		t.Fatalf("asset status = %d", status)
	}
	if !strings.Contains(cache, "immutable") {
		t.Fatalf("asset cache-control = %q, want immutable", cache)
	}
	if strings.HasSuffix(name, ".js") && strings.Contains(body, "<!DOCTYPE") {
		t.Fatal("asset request fell back to index.html")
	}
}

// TestBuiltFlag keeps the placeholder honest: a placeholder build reports
// Built()=false so callers never advertise a UI that is not there.
func TestBuiltFlag(t *testing.T) {
	root := FS()
	if root == nil {
		t.Fatal("FS() returned nil")
	}
	data, err := fsReadFile(root, "index.html")
	if err != nil {
		t.Fatalf("read index: %v", err)
	}
	placeholder := strings.Contains(string(data), "SPA_PLACEHOLDER")
	if Built() == placeholder {
		t.Fatalf("Built() = %v but placeholder = %v", Built(), placeholder)
	}
}
