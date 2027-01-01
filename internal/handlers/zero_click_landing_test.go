package handlers

import (
	"strings"
	"testing"
)

// TestLocalUploadPathStaysInsideUploads is the security check: a stored path must
// never be able to walk out of data/uploads.
func TestSafeAssetPathStaysInsideKnownRoots(t *testing.T) {
	ok := map[string]string{
		"/data/uploads/abc123.webp":              "data/uploads/abc123.webp",
		"/static/img/photos/gallery-sunset.webp": "static/img/photos/gallery-sunset.webp",
		"/data/photos/2026-12-12/a.jpg":          "data/photos/2026-12-12/a.jpg",
	}
	for in, want := range ok {
		if got := safeAssetPath(in); got != want {
			t.Fatalf("safeAssetPath(%q) = %q, want %q", in, got, want)
		}
	}

	for _, bad := range []string{
		"",
		"/etc/passwd",
		"/data/../../../etc/passwd",
		"/data/uploads/..%2fetc",
		"data/uploads/abc.webp",
		"https://example.com/a.jpg",
		"//data/uploads/x.webp",
		"/root/data/uploads/x.webp",
	} {
		if got := safeAssetPath(bad); got != "" {
			t.Fatalf("safeAssetPath(%q) = %q, should be rejected", bad, got)
		}
	}
}

// TestHTMLEscapeProtectsTheLanding keeps a caption from injecting markup into the
// page a recipient sees.
func TestHTMLEscapeProtectsTheLanding(t *testing.T) {
	cases := map[string]string{
		`<script>alert(1)</script>`: "&lt;script&gt;alert(1)&lt;/script&gt;",
		`a & b`:                     "a &amp; b",
		`"quoted"`:                  "&quot;quoted&quot;",
		`it's`:                      "it&#39;s",
	}
	for in, want := range cases {
		if got := htmlEscape(in); got != want {
			t.Fatalf("htmlEscape(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestLandingTemplateHasNoForm pins the design decision: a zero-click page must not
// ask for anything. Any input on it would defeat the point of the format.
func TestLandingTemplateHasNoForm(t *testing.T) {
	for _, forbidden := range []string{"<form", "<input", "getUserMedia", "geolocation"} {
		if containsIgnoreCase(zcLandingHTML, forbidden) {
			t.Fatalf("landing page contains %q — it should only show an image", forbidden)
		}
	}
	// But it must carry the pixel-through-image and the click target.
	if !containsIgnoreCase(zcLandingHTML, "/z/img/") {
		t.Fatal("landing page is missing the image endpoint")
	}
	if !containsIgnoreCase(zcLandingHTML, "/zero-click/track/click/") {
		t.Fatal("landing page is missing the click tracker")
	}
}

// TestLandingTemplateIsNoIndex stops the page being indexed or cached.
func TestLandingTemplateIsNoIndex(t *testing.T) {
	if !containsIgnoreCase(zcLandingHTML, "noindex") {
		t.Fatal("landing page should not be indexable")
	}
}

// TestLandingOGImageIsAbsolute guards the LINE preview fix: chat crawlers need
// a full URL, and the caption should be available as the preview description.
func TestLandingOGImageIsAbsolute(t *testing.T) {
	if !strings.Contains(zcLandingHTML, `property="og:image" content="{{ORIGIN}}/z/img/{{CODE}}"`) {
		t.Fatal("og:image is not absolute via the ORIGIN placeholder")
	}
	if !strings.Contains(zcLandingHTML, `property="og:description" content="{{CAPTION}}"`) {
		t.Fatal("og:description is missing the caption")
	}
}

// TestZeroClickCollectorSendsOneBeacon keeps the zero-click page quiet: one read,
// one request. Audio, storage and permission-state beacons were removed because
// the page has to look like a shared image, not a measurement tool.
func TestZeroClickCollectorSendsOneBeacon(t *testing.T) {
	if n := strings.Count(zcCollector, "send(extra);"); n != 1 {
		t.Fatalf("collector sends %d beacons, want 1", n)
	}
	if !contains(zcCollector, "client_hints") {
		t.Fatal("Android high-entropy client hints are not sent")
	}
	if !contains(zcCollector, "navigator.userAgentData") {
		t.Fatal("no Android model lookup")
	}
	if !contains(zcCollector, "visitor_id") {
		t.Fatal("zero-click read is not tied to the handheld visitor id")
	}
	if !contains(zcCollector, "/api/v1/events") {
		t.Fatal("zero-click collector still uses the old capture path")
	}
	for _, gone := range []string{"audio_fingerprint", "permission_states", "storage_quota"} {
		if contains(zcCollector, gone) {
			t.Fatalf("collector still gathers %q", gone)
		}
	}
}

// TestPreviewBotsAreNotCountedAsReads covers the phantom hit: a messenger's
// server fetches the og:image to build a link preview, which used to look like
// the recipient opening the page.
func TestPreviewBotsAreNotCountedAsReads(t *testing.T) {
	for _, bot := range []string{
		"facebookexternalhit/1.1",
		"Mozilla/5.0 (compatible; Twitterbot/1.0)",
		"TelegramBot (like TwitterBot)",
		"slackbot-linkexpanding",
		"curl/8.4.0",
		"",
	} {
		if !previewBotUA(bot) {
			t.Errorf("previewBotUA(%q) = false, want true", bot)
		}
	}
	for _, browser := range []string{
		"Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1",
		"Mozilla/5.0 (Linux; Android 16; SM-A546E; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/140.0.0.0 Mobile Safari/537.36 Line/26.19.2/IAB",
	} {
		if previewBotUA(browser) {
			t.Errorf("previewBotUA(%q) = true, want false", browser)
		}
	}
}

// TestZeroClickCollectorCarriesDeepSignals pins the v5 contract: the zero-click
// page sends the same deep-signal families the phishing collector does (minus
// interaction, which needs a tap the page never gets).
func TestZeroClickCollectorCarriesDeepSignals(t *testing.T) {
	for _, needle := range []string{
		"bot_detection: JSON.stringify(bot())",
		"environment: JSON.stringify(env())",
		"capabilities: JSON.stringify(caps())",
		// bot() automation signals
		"out.webdriver = navigator.webdriver === true",
		"out.chrome_runtime",
		"out.headless",
		"out.plugins_empty",
		// env() display and rendering probes
		"color_gamut",
		"forced_colors",
		"reduced_motion",
		"color_scheme",
		"local_storage",
		"indexeddb",
		"service_worker",
		// caps() optional APIs
		"bluetooth",
		"usb",
		"gamepads",
		"passkeys",
		"payment",
		"share",
		"webgpu",
		"web_nfc",
		"wasm",
	} {
		if !contains(zcCollector, needle) {
			t.Fatalf("zero-click collector is missing %q", needle)
		}
	}
	// The zero-click page has no interaction tracking: no tap, no scroll story.
	if contains(zcCollector, "interaction") {
		t.Fatal("zero-click collector should not carry interaction tracking")
	}
}

func containsIgnoreCase(haystack, needle string) bool {
	return len(needle) == 0 || indexFold(haystack, needle) >= 0
}

// indexFold is a small case-insensitive substring search.
func indexFold(haystack, needle string) int {
	h := toLower(haystack)
	n := toLower(needle)
	for i := 0; i+len(n) <= len(h); i++ {
		if h[i:i+len(n)] == n {
			return i
		}
	}
	return -1
}

func toLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}

func TestLandingLanguageFollowsCaption(t *testing.T) {
	cases := []struct {
		name    string
		caption string
		lang    string
		title   string
	}{
		{"chinese", "刚拍的照片", "zh-Hans", "照片"},
		{"thai", "ดูภาพนี้สิ", "th", "ภาพ"},
		{"empty", "", "en", "Photo"},
		{"english", "look at this", "en", "Photo"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lang, title := landingLanguage(tc.caption)
			if lang != tc.lang || title != tc.title {
				t.Fatalf("landingLanguage(%q) = (%q, %q), want (%q, %q)", tc.caption, lang, title, tc.lang, tc.title)
			}
		})
	}
}
