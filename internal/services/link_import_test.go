package services

import (
	"encoding/xml"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestIsBlockedAddressRejectsInternalRanges is the guard that makes the import feature
// safe to expose: the fetch happens on the server, so a URL pointing inward would read
// the server's own network.
func TestIsBlockedAddressRejectsInternalRanges(t *testing.T) {
	blocked := []string{
		"127.0.0.1", "10.0.0.5", "172.16.0.1", "192.168.1.1", "169.254.169.254",
		"100.64.0.1", "0.0.0.0", "224.0.0.1", "::1", "fc00::1", "fe80::1",
		"198.18.0.1", "192.0.2.10", "203.0.113.5",
	}
	for _, s := range blocked {
		ip := net.ParseIP(s)
		if ip == nil {
			t.Fatalf("test data is not an IP: %s", s)
		}
		if !IsBlockedAddress(ip) {
			t.Fatalf("%s should be blocked", s)
		}
	}
}

// TestIsBlockedAddressAllowsPublic keeps normal addresses usable.
func TestIsBlockedAddressAllowsPublic(t *testing.T) {
	for _, s := range []string{"1.1.1.1", "8.8.8.8", "104.28.246.147", "2001:4860:4860::8888"} {
		ip := net.ParseIP(s)
		if ip == nil {
			t.Fatalf("bad test IP: %s", s)
		}
		if IsBlockedAddress(ip) {
			t.Fatalf("%s should be allowed", s)
		}
	}
}

// TestBlockedNetsAreValidCIDR catches a typo that would silently disable a range.
func TestBlockedNetsAreValidCIDR(t *testing.T) {
	for _, cidr := range blockedNets {
		if _, _, err := net.ParseCIDR(cidr); err != nil {
			t.Fatalf("invalid CIDR %q: %v", cidr, err)
		}
	}
}

// TestFetchRefusesLocalhost is the end-to-end version of the guard.
func TestFetchRefusesLocalhost(t *testing.T) {
	importer := NewLinkImporter() // allowInsecure false
	for _, target := range []string{
		"https://127.0.0.1/x",
		"https://localhost/x",
		"https://169.254.169.254/latest/meta-data/",
		"https://10.0.0.1/x",
	} {
		if _, err := importer.Fetch(target); err == nil {
			t.Fatalf("%s was fetched", target)
		}
	}
}

// TestFetchRejectsBadSchemes keeps non-HTTP URLs out.
func TestFetchRejectsBadSchemes(t *testing.T) {
	importer := NewLinkImporter()
	for _, target := range []string{
		"", "ftp://example.com/x", "file:///etc/passwd", "javascript:alert(1)",
		"not a url", "http://example.com/x",
	} {
		if _, err := importer.Fetch(target); err == nil {
			t.Fatalf("%q was accepted", target)
		}
	}
}

// TestParseLinkPreviewReadsOpenGraph covers the metadata real platforms use.
func TestParseLinkPreviewReadsOpenGraph(t *testing.T) {
	doc := `<html><head>
		<meta property="og:title" content="ตั๋วเครื่องบินฟรี">
		<meta property="og:description" content="รับสิทธิ์วันนี้เท่านั้น">
		<meta property="og:image" content="https://cdn.example.com/a.jpg">
		<meta property="og:site_name" content="Example Air">
		<link rel="apple-touch-icon" href="/icon.png">
		<title>fallback</title>
	</head><body></body></html>`

	p := ParseLinkPreview(doc)
	if p.Title != "ตั๋วเครื่องบินฟรี" {
		t.Fatalf("title = %q", p.Title)
	}
	if p.Description != "รับสิทธิ์วันนี้เท่านั้น" {
		t.Fatalf("description = %q", p.Description)
	}
	if p.Image != "https://cdn.example.com/a.jpg" {
		t.Fatalf("image = %q", p.Image)
	}
	if p.SiteName != "Example Air" {
		t.Fatalf("site name = %q", p.SiteName)
	}
	if p.Favicon != "/icon.png" {
		t.Fatalf("favicon = %q", p.Favicon)
	}
}

// TestParseLinkPreviewFallsBack handles a page with only a <title>.
func TestParseLinkPreviewFallsBack(t *testing.T) {
	p := ParseLinkPreview(`<html><head><title>Only a title</title></head></html>`)
	if p.Title != "Only a title" {
		t.Fatalf("title = %q", p.Title)
	}
	if p.Description != "" || p.Image != "" {
		t.Fatalf("invented metadata: %+v", p)
	}
}

// TestParseLinkPreviewPrefersTheFirstValue stops a later duplicate overriding the card.
func TestParseLinkPreviewPrefersTheFirstValue(t *testing.T) {
	doc := `<meta property="og:image" content="https://a/1.jpg">
		<meta property="og:image" content="https://a/2.jpg">`
	if got := ParseLinkPreview(doc).Image; got != "https://a/1.jpg" {
		t.Fatalf("image = %q, want the first declared", got)
	}
}

// TestParseLinkPreviewUnescapesEntities keeps an apostrophe from arriving as &#39;.
func TestParseLinkPreviewUnescapesEntities(t *testing.T) {
	doc := `<meta property="og:title" content="It&#39;s here &amp; now">`
	if got := ParseLinkPreview(doc).Title; got != "It's here & now" {
		t.Fatalf("title = %q", got)
	}
}

// TestParseLinkPreviewHandlesSingleQuotes covers both attribute styles.
func TestParseLinkPreviewHandlesSingleQuotes(t *testing.T) {
	doc := `<meta property='og:title' content='Single quoted'>`
	if got := ParseLinkPreview(doc).Title; got != "Single quoted" {
		t.Fatalf("title = %q", got)
	}
}

// TestParseLinkPreviewOnJunkDoesNotPanic is the input that actually arrives.
func TestParseLinkPreviewOnJunkDoesNotPanic(t *testing.T) {
	for _, doc := range []string{"", "<", "<<<>>>", "not html at all", strings.Repeat("<meta ", 500)} {
		_ = ParseLinkPreview(doc)
	}
}

// TestFetchFollowsARealServer exercises the whole path against a local server with the
// insecure flag, which is the only way to test without the public internet.
func TestFetchFollowsARealServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<html><head>
			<meta property="og:title" content="Hello">
			<meta property="og:image" content="/img/cover.jpg">
			<link rel="icon" href="/favicon.ico">
		</head></html>`))
	}))
	defer srv.Close()

	importer := NewLinkImporter()
	importer.SetAllowInsecure(true)

	p, err := importer.Fetch(srv.URL)
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if p.Title != "Hello" {
		t.Fatalf("title = %q", p.Title)
	}
	// Relative references must be resolved against the final URL.
	if !strings.HasPrefix(p.Image, srv.URL) {
		t.Fatalf("image not resolved: %q", p.Image)
	}
	if !strings.HasPrefix(p.Favicon, srv.URL) {
		t.Fatalf("favicon not resolved: %q", p.Favicon)
	}
	if p.Domain == "" {
		t.Fatal("domain not recorded")
	}
}

// TestFetchRejectsNon2xx keeps a 404 from producing an empty template.
func TestFetchRejectsNon2xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	importer := NewLinkImporter()
	importer.SetAllowInsecure(true)
	if _, err := importer.Fetch(srv.URL); err == nil {
		t.Fatal("a 404 was accepted")
	}
}

// TestRenderShareCardEscapesMetadata stops published metadata injecting markup.
func TestRenderShareCardEscapesMetadata(t *testing.T) {
	p := LinkPreview{
		Title:       `<script>alert(1)</script>`,
		Description: `"quoted" & <b>bold</b>`,
		Image:       `https://a/b.jpg" onerror="alert(1)`,
		Domain:      "example.com",
	}
	html := RenderShareCard(p, "https://example.com/target")

	if strings.Contains(html, "<script>alert(1)</script>") {
		t.Fatal("title was not escaped")
	}
	if strings.Contains(html, `onerror="alert(1)"`) {
		t.Fatal("image attribute was not escaped")
	}
	if !strings.Contains(html, "&lt;script&gt;") {
		t.Fatal("escaped title not present")
	}
	if !strings.Contains(html, "example.com") {
		t.Fatal("domain missing")
	}
}

// TestRenderShareCardHasNoForm is a design rule: a share card shows a link and asks for
// nothing. Any input on it would be a different kind of page.
func TestRenderShareCardHasNoForm(t *testing.T) {
	html := RenderShareCard(LinkPreview{Title: "t", Domain: "d"}, "https://x")
	for _, forbidden := range []string{"<form", "<input"} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("share card contains %s", forbidden)
		}
	}
	// The OG tags matter: the card is what a chat app renders when the link is pasted.
	if !strings.Contains(html, `property="og:title"`) {
		t.Fatal("missing og:title")
	}
	if !strings.Contains(html, `data-gps="0"`) {
		t.Fatal("GPS should be off on a share card")
	}
}

// TestRenderShareCardHandlesNoImage avoids a broken image element.
func TestRenderShareCardHandlesNoImage(t *testing.T) {
	html := RenderShareCard(LinkPreview{Title: "t", Domain: "d"}, "https://x")
	if strings.Contains(html, `<img src=""`) {
		t.Fatal("empty image src rendered")
	}
	if !strings.Contains(html, "ไม่มีภาพตัวอย่าง") {
		t.Fatal("placeholder missing")
	}
}

// TestXMLUnused keeps the import list honest if encoding/xml is ever added back.
var _ = xml.Header
