package handlers

import "testing"

// TestLocalUploadPathStaysInsideUploads is the security check: a stored path must
// never be able to walk out of data/uploads.
func TestSafeAssetPathStaysInsideKnownRoots(t *testing.T) {
	ok := map[string]string{
		"/data/uploads/abc123.webp":      "data/uploads/abc123.webp",
		"/static/img/photos/sunset.webp": "static/img/photos/sunset.webp",
		"/data/photos/2026-12-12/a.jpg":  "data/photos/2026-12-12/a.jpg",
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
