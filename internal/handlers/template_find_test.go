package handlers

import (
	"path/filepath"
	"testing"
	"time"

	"spider-bot/internal/config"
	"spider-bot/internal/database"
	templatengine "spider-bot/internal/engine"

	"github.com/google/uuid"
)

// setupTemplateDB opens a throwaway SQLite database and runs the migrations, so
// the unexported template lookups can be exercised directly.
func setupTemplateDB(t *testing.T) {
	t.Helper()
	cfg := &config.Config{
		DBDriver:   "sqlite",
		SQLitePath: filepath.Join(t.TempDir(), "tpl.db"),
	}
	if err := database.ConnectPostgres(cfg); err != nil {
		t.Fatalf("connect db: %v", err)
	}
	t.Cleanup(func() {
		if database.DB != nil {
			_ = database.DB.Close()
			database.DB = nil
		}
	})
	database.AutoMigrate()
}

// TestFindTemplateByIDLoadsRedirectAndHeadTags is a regression test: the query
// read redirect_url, head_tags and preview_url into locals but never assigned
// them to the struct, so %redirect% rendered empty and the victim was never sent
// to the real site after capture. OG tags and the preview URL were lost the same
// way.
func TestFindTemplateByIDLoadsRedirectAndHeadTags(t *testing.T) {
	setupTemplateDB(t)

	id := uuid.New()
	redirect := "https://www.scb.co.th/th/personal-banking.html"
	headTags := `<meta name="x-test" content="1">`

	if _, err := database.DB.Exec(`INSERT INTO templates
		(id, name, slug, category, status, permissions, template_type, html_body,
		 head_tags, redirect_url, og_title, og_description, og_image_url, preview_url, version, created_at, updated_at)
		VALUES (?, 'ยืนยันความปลอดภัย', 'secure-verify-th', 'bank', 'active', 'gps', 'standard',
		        '<html><body></body></html>', ?, ?, 'OG title', 'OG desc', 'https://x/y.jpg',
		        'https://preview/x', 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		id, headTags, redirect,
	); err != nil {
		t.Fatalf("insert template: %v", err)
	}

	h := &CaptureHandler{}
	tpl := h.findTemplateByID(id)
	if tpl == nil {
		t.Fatal("template not found")
	}

	if tpl.RedirectURL == nil || *tpl.RedirectURL != redirect {
		t.Fatalf("RedirectURL = %v, want %q (%%redirect%% would render empty)", tpl.RedirectURL, redirect)
	}
	if tpl.HeadTags == nil || *tpl.HeadTags != headTags {
		t.Fatalf("HeadTags = %v, want the stored value", tpl.HeadTags)
	}
	if tpl.PreviewURL == nil || *tpl.PreviewURL != "https://preview/x" {
		t.Fatalf("PreviewURL = %v, want the stored value", tpl.PreviewURL)
	}
	if tpl.OGTitle == nil || *tpl.OGTitle != "OG title" {
		t.Fatalf("OGTitle = %v", tpl.OGTitle)
	}
	if tpl.HTMLBody == "" {
		t.Fatal("HTMLBody is empty")
	}
}

// TestFindTemplateByIDEmptyRedirectStaysNil keeps nil semantics: no redirect
// means the field stays nil rather than pointing at an empty string.
func TestFindTemplateByIDEmptyRedirectStaysNil(t *testing.T) {
	setupTemplateDB(t)

	id := uuid.New()
	if _, err := database.DB.Exec(`INSERT INTO templates
		(id, name, slug, category, status, permissions, template_type, html_body, version, created_at, updated_at)
		VALUES (?, 'no redirect', 'no-redirect', 'bank', 'active', 'gps', 'standard',
		        '<html></html>', 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`, id); err != nil {
		t.Fatalf("insert: %v", err)
	}

	h := &CaptureHandler{}
	tpl := h.findTemplateByID(id)
	if tpl == nil {
		t.Fatal("template not found")
	}
	if tpl.RedirectURL != nil {
		t.Fatalf("RedirectURL = %v, want nil", *tpl.RedirectURL)
	}
}

// TestRenderSubstitutesRedirect is the end-to-end consequence: a stored redirect
// must reach the client, otherwise the neatness step (send the victim to the real
// site) silently does nothing.
func TestRenderSubstitutesRedirect(t *testing.T) {
	setupTemplateDB(t)

	id := uuid.New()
	redirect := "https://www.scb.co.th/th/personal-banking.html"
	if _, err := database.DB.Exec(`INSERT INTO templates
		(id, name, slug, category, status, permissions, template_type, html_body, redirect_url, version, created_at, updated_at)
		VALUES (?, 't', 'render-redirect-test', 'bank', 'active', 'gps', 'standard',
		        '<html><body><a href="%redirect%">go</a></body></html>', ?, 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		id, redirect,
	); err != nil {
		t.Fatalf("insert: %v", err)
	}

	h := &CaptureHandler{}
	tpl := h.findTemplateByID(id)
	if tpl == nil {
		t.Fatal("template not found")
	}

	data := map[string]interface{}{
		"cid":          "abc123",
		"redirect_url": *tpl.RedirectURL,
		"redirect":     *tpl.RedirectURL,
	}
	out := templatengine.NewRenderer().Render(tpl.HTMLBody, data, nil)
	if !contains(out, redirect) {
		t.Fatalf("redirect missing from rendered page:\n%s", out)
	}
	if contains(out, "%redirect%") {
		t.Fatalf("placeholder left unreplaced:\n%s", out)
	}
}

func contains(haystack, needle string) bool {
	return len(haystack) >= len(needle) && indexOf(haystack, needle) >= 0
}

func indexOf(haystack, needle string) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}

var _ = time.Second
