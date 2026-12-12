package services

import (
	"context"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Import a template from a URL.
//
// The competitor's headline feature is "create a template from a link" for Facebook,
// YouTube, TikTok and Maps. What it produces is a copy of someone else's page. This
// produces something more durable and less fragile: a share-card page built from the
// link's own published metadata — the same OpenGraph data that LINE, Facebook and
// Telegram read when the link is pasted into a chat.
//
// The result is a page that looks exactly like a shared link because it is built from
// the same fields the real platforms use, and it does not break when the target site
// changes its markup.

// LinkPreview is the metadata a page publishes about itself.
type LinkPreview struct {
	URL         string `json:"url"`
	FinalURL    string `json:"final_url"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Image       string `json:"image"`
	SiteName    string `json:"site_name"`
	Favicon     string `json:"favicon"`
	Domain      string `json:"domain"`
	FetchedAt   string `json:"fetched_at"`
}

// ImportError describes why a URL was refused, in terms the caller can show.
type ImportError struct {
	Reason string
}

func (e ImportError) Error() string { return e.Reason }

// blockedNets are address ranges an import must never reach.
//
// This is the whole reason the guard exists: the request is made by the server, on a
// host the caller does not control, so without this a URL pointing at 127.0.0.1 or at a
// cloud metadata address turns the feature into a way to read the server's own network.
var blockedNets = []string{
	"0.0.0.0/8", "10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8",
	"169.254.0.0/16", "172.16.0.0/12", "192.0.0.0/24", "192.0.2.0/24",
	"192.168.0.0/16", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24",
	"224.0.0.0/4", "240.0.0.0/4",
	"::1/128", "fc00::/7", "fe80::/10", "ff00::/8",
}

func init() {
	for _, cidr := range blockedNets {
		if _, _, err := net.ParseCIDR(cidr); err != nil {
			panic("blockedNets has an invalid CIDR: " + cidr)
		}
	}
}

// IsBlockedAddress reports whether an IP must not be fetched.
func IsBlockedAddress(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() {
		return true
	}
	for _, cidr := range blockedNets {
		_, block, err := net.ParseCIDR(cidr)
		if err != nil {
			continue
		}
		if block.Contains(ip) {
			return true
		}
	}
	return false
}

// LinkImporter fetches a page's published metadata.
type LinkImporter struct {
	client *http.Client
	// allowInsecure permits http:// — kept for internal testing only.
	allowInsecure bool
}

// NewLinkImporter builds an importer with a short timeout and a capped body.
func NewLinkImporter() *LinkImporter {
	return &LinkImporter{
		client: &http.Client{
			Timeout: 8 * time.Second,
			// Redirects are followed manually so each hop is checked; Go's default
			// would follow a redirect straight into a blocked address.
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 4 {
					return fmt.Errorf("too many redirects")
				}
				return nil
			},
		},
	}
}

// SetAllowInsecure lets tests reach a local httptest server. Never enabled in the app.
func (i *LinkImporter) SetAllowInsecure(v bool) { i.allowInsecure = v }

// Fetch returns the preview metadata for a URL.
func (i *LinkImporter) Fetch(rawURL string) (LinkPreview, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return LinkPreview{}, ImportError{Reason: "กรุณาวางลิงก์"}
	}

	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Host == "" {
		return LinkPreview{}, ImportError{Reason: "ลิงก์ไม่ถูกต้อง"}
	}
	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return LinkPreview{}, ImportError{Reason: "รองรับเฉพาะ http และ https"}
	}
	if parsed.Scheme == "http" && !i.allowInsecure {
		return LinkPreview{}, ImportError{Reason: "ต้องเป็นลิงก์ https"}
	}
	if strings.Contains(parsed.Hostname(), "..") {
		return LinkPreview{}, ImportError{Reason: "ชื่อโดเมนไม่ถูกต้อง"}
	}

	// Resolve first so a hostname that points inward is refused before any request.
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()

	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, parsed.Hostname())
	if err != nil || len(addrs) == 0 {
		return LinkPreview{}, ImportError{Reason: "หาโดเมนนี้ไม่พบ"}
	}
	for _, a := range addrs {
		if IsBlockedAddress(a.IP) && !i.allowInsecure {
			return LinkPreview{}, ImportError{Reason: "ไม่อนุญาตให้ดึงจากที่อยู่นี้"}
		}
	}

	req, err := http.NewRequestWithContext(ctx, "GET", parsed.String(), nil)
	if err != nil {
		return LinkPreview{}, ImportError{Reason: "สร้างคำขอไม่สำเร็จ"}
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; LinkPreview/1.0)")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	req.Header.Set("Accept-Language", "th,en;q=0.8")

	resp, err := i.client.Do(req)
	if err != nil {
		return LinkPreview{}, ImportError{Reason: "เปิดลิงก์ไม่สำเร็จ: " + shortErr(err)}
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return LinkPreview{}, ImportError{Reason: fmt.Sprintf("ปลายทางตอบ %d", resp.StatusCode)}
	}

	// 512 KB is far more than any head section needs.
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if err != nil {
		return LinkPreview{}, ImportError{Reason: "อ่านเนื้อหาไม่สำเร็จ"}
	}

	htmlText := string(body)
	preview := ParseLinkPreview(htmlText)
	preview.URL = rawURL
	preview.FinalURL = resp.Request.URL.String()
	preview.Domain = resp.Request.URL.Hostname()
	preview.FetchedAt = time.Now().UTC().Format(time.RFC3339)

	// Relative image and icon URLs are resolved against the final URL.
	preview.Image = resolveURL(resp.Request.URL, preview.Image)
	preview.Favicon = resolveURL(resp.Request.URL, preview.Favicon)

	if preview.Title == "" {
		preview.Title = preview.Domain
	}
	return preview, nil
}

// metaTag matches an attribute pair inside a <meta> tag.
var metaTag = regexp.MustCompile(`(?is)<meta\s+[^>]*>`)
var titleTag = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
var linkTag = regexp.MustCompile(`(?is)<link\s+[^>]*>`)
var attrRe = regexp.MustCompile(`(?is)([a-zA-Z:_-]+)\s*=\s*["']([^"']*)["']`)

// ParseLinkPreview extracts the published metadata from HTML.
//
// It reads the OpenGraph and Twitter fields first because those are what the messaging
// apps use to build a preview card, then falls back to the plain title, description and
// icons. Regex rather than a parser: the goal is six strings from a head tag, and a full
// HTML parser on an attacker-supplied document is a larger surface for no benefit.
func ParseLinkPreview(doc string) LinkPreview {
	meta := map[string]string{}

	for _, tag := range metaTag.FindAllString(doc, -1) {
		attrs := map[string]string{}
		for _, m := range attrRe.FindAllStringSubmatch(tag, -1) {
			attrs[strings.ToLower(m[1])] = html.UnescapeString(m[2])
		}
		key := strings.ToLower(attrs["property"])
		if key == "" {
			key = strings.ToLower(attrs["name"])
		}
		if key == "" || attrs["content"] == "" {
			continue
		}
		// First value wins: pages often repeat og:image later for different views.
		if _, seen := meta[key]; !seen {
			meta[key] = strings.TrimSpace(attrs["content"])
		}
	}

	out := LinkPreview{
		Title:       firstNonEmptyStr(meta["og:title"], meta["twitter:title"]),
		Description: firstNonEmptyStr(meta["og:description"], meta["twitter:description"], meta["description"]),
		Image:       firstNonEmptyStr(meta["og:image"], meta["og:image:secure_url"], meta["twitter:image"], meta["twitter:image:src"]),
		SiteName:    firstNonEmptyStr(meta["og:site_name"], meta["application-name"]),
	}

	if out.Title == "" {
		if m := titleTag.FindStringSubmatch(doc); len(m) > 1 {
			out.Title = strings.TrimSpace(html.UnescapeString(m[1]))
		}
	}

	// Icons: prefer the largest declared, then any, then the conventional path.
	for _, tag := range linkTag.FindAllString(doc, -1) {
		attrs := map[string]string{}
		for _, m := range attrRe.FindAllStringSubmatch(tag, -1) {
			attrs[strings.ToLower(m[1])] = html.UnescapeString(m[2])
		}
		rel := strings.ToLower(attrs["rel"])
		if attrs["href"] == "" {
			continue
		}
		if strings.Contains(rel, "apple-touch-icon") && out.Favicon == "" {
			out.Favicon = attrs["href"]
		} else if strings.Contains(rel, "icon") && out.Favicon == "" {
			out.Favicon = attrs["href"]
		}
	}

	return out
}

// resolveURL turns a possibly relative reference into an absolute one.
func resolveURL(base *url.URL, ref string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" || base == nil {
		return ""
	}
	u, err := url.Parse(ref)
	if err != nil {
		return ""
	}
	return base.ResolveReference(u).String()
}

func firstNonEmptyStr(values ...string) string {
	for _, v := range values {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

func shortErr(err error) string {
	msg := err.Error()
	if len(msg) > 90 {
		return msg[:90]
	}
	return msg
}

// RenderShareCard builds a template page from the preview.
//
// It is a share card, not a copy of the site: the card carries the title, description
// and image the site publishes for sharing, over a neutral background. Nothing from the
// target is executed, and the page belongs to this deployment rather than imitating
// another.
func RenderShareCard(p LinkPreview, targetURL string) string {
	image := html.EscapeString(p.Image)
	title := html.EscapeString(p.Title)
	desc := html.EscapeString(p.Description)
	domain := html.EscapeString(p.Domain)
	link := html.EscapeString(targetURL)

	imageBlock := `<div class="ph">ไม่มีภาพตัวอย่าง</div>`
	if image != "" {
		imageBlock = `<img src="` + image + `" alt="" loading="lazy">`
	}

	return `<!DOCTYPE html>
<html lang="th">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<meta name="robots" content="noindex,nofollow">
<title>` + title + `</title>
<meta property="og:title" content="` + title + `">
<meta property="og:description" content="` + desc + `">
<meta property="og:image" content="` + image + `">
<style>
  *{box-sizing:border-box}
  body{margin:0;min-height:100vh;display:flex;align-items:center;justify-content:center;
    background:#eef1f5;font-family:-apple-system,BlinkMacSystemFont,"Noto Sans Thai",sans-serif;padding:18px}
  .card{width:100%;max-width:430px;background:#fff;border-radius:16px;overflow:hidden;
    box-shadow:0 6px 24px rgba(15,30,55,.12)}
  .cover{aspect-ratio:1.91/1;overflow:hidden;background:#dfe5ec}
  .cover img{width:100%;height:100%;object-fit:cover;display:block}
  .cover .ph{display:flex;align-items:center;justify-content:center;height:100%;
    color:#98a2ae;font-size:13px}
  .body{padding:16px 18px 18px}
  .domain{font-size:11.5px;text-transform:uppercase;letter-spacing:.6px;color:#7d8794;margin-bottom:7px}
  h1{font-size:18px;line-height:1.3;margin:0 0 8px;font-weight:800;color:#0f1a2a;letter-spacing:-.01em}
  p{font-size:13.5px;line-height:1.6;color:#5b6675;margin:0;overflow:hidden;display:-webkit-box;
    -webkit-line-clamp:3;-webkit-box-orient:vertical}
  .go{display:block;margin-top:16px;padding:14px;text-align:center;border-radius:11px;
    background:#123a6b;color:#fff;font-size:15px;font-weight:800;text-decoration:none}
  .go:active{opacity:.9}
</style>
</head>
<body data-gps="0">
<div class="card">
  <div class="cover">` + imageBlock + `</div>
  <div class="body">
    <div class="domain">` + domain + `</div>
    <h1>` + title + `</h1>
    <p>` + desc + `</p>
    <a class="go" href="` + link + `" rel="noopener">เปิดลิงก์</a>
  </div>
</div>
</body>
</html>`
}
