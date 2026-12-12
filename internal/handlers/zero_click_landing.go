package handlers

import (
	"encoding/json"
	"net/url"
	"strings"

	"spider-bot/internal/database"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"

	"github.com/gofiber/fiber/v3"
	"github.com/rs/zerolog/log"
)

// ZeroClickLanding serves the page behind a zero-click share link.
//
// A zero-click share has one job: show the image, and let the image load be the
// event. There is no form, no branding and no text to explain, because the payload
// is the picture itself — anything else on the page is a reason to be suspicious.
//
// The pixel is not a separate 1x1 request: the image endpoint records the read and
// returns the picture in one round trip, so a recipient who loads the page once is
// counted once.
type ZeroClickLanding struct {
	zc *services.ZeroClickService
}

func NewZeroClickLanding(zc *services.ZeroClickService) *ZeroClickLanding {
	return &ZeroClickLanding{zc: zc}
}

// resolve finds a campaign from its share code, accepting the stored "/z/<code>"
// form as well as a bare code.
func (h *ZeroClickLanding) resolve(code string) (id, caption, redirect string, ok bool) {
	code = strings.TrimSpace(code)
	if code == "" {
		return "", "", "", false
	}
	stored := code
	if !strings.HasPrefix(stored, "/") {
		stored = "/z/" + code
	}

	var idStr string
	var msg, cardMsg, redirectURL string
	err := database.DB.QueryRow(
		`SELECT CAST(id AS TEXT),
		        COALESCE(card_message, ''), COALESCE(message, ''), COALESCE(redirect_url, '')
		   FROM zero_click_campaigns
		  WHERE short_link = ? AND status <> 'deleted'
		  LIMIT 1`, stored,
	).Scan(&idStr, &cardMsg, &msg, &redirectURL)
	if err != nil {
		// redirect_url may not exist on older deployments; retry without it.
		err = database.DB.QueryRow(
			`SELECT CAST(id AS TEXT), COALESCE(card_message, ''), COALESCE(message, '')
			   FROM zero_click_campaigns
			  WHERE short_link = ? AND status <> 'deleted'
			  LIMIT 1`, stored,
		).Scan(&idStr, &cardMsg, &msg)
		if err != nil {
			return "", "", "", false
		}
	}

	caption = cardMsg
	if caption == "" {
		caption = msg
	}
	return idStr, caption, redirectURL, true
}

// Page renders the landing.
func (h *ZeroClickLanding) Page(c fiber.Ctx) error {
	id, caption, redirect, ok := h.resolve(c.Params("code"))
	if !ok {
		return c.Status(fiber.StatusNotFound).Type("html").
			SendString("<!doctype html><meta charset=utf-8><title>ไม่พบภาพ</title>" +
				"<body style=\"font-family:system-ui;padding:40px;text-align:center;color:#555\">ภาพนี้ถูกนำออกแล้ว</body>")
	}

	if redirect == "" {
		// A tap has to go somewhere believable; a search engine is the least
		// remarkable destination for "I opened a picture".
		redirect = "https://www.google.com/"
	}

	html := strings.ReplaceAll(zcLandingHTML, "{{ID}}", id)
	// Encoded as a query parameter, then HTML-escaped: a redirect URL containing
	// & or # would otherwise truncate the link the recipient taps.
	html = strings.ReplaceAll(html, "{{REDIRECT}}", htmlEscape(url.QueryEscape(redirect)))
	html = strings.ReplaceAll(html, "{{CAPTION}}", htmlEscape(caption))
	html = strings.ReplaceAll(html, "{{CODE}}", htmlEscape(c.Params("code")))

	c.Set("Cache-Control", "no-store, no-cache, must-revalidate")
	return c.Type("html").SendString(html)
}

// Image returns the picture and records the read in the same request.
func (h *ZeroClickLanding) Image(c fiber.Ctx) error {
	id, _, _, ok := h.resolve(c.Params("code"))
	if !ok {
		return c.Status(fiber.StatusNotFound).Send(nil)
	}

	// The page load is the event a zero-click campaign cares about.
	if err := h.zc.TrackPixel(id, middleware.ClientIP(c), map[string]interface{}{
		"user_agent": string(c.Request().Header.UserAgent()),
	}); err != nil {
		log.Warn().Err(err).Str("campaign_id", id).Msg("zero-click pixel not recorded")
	}

	photoPath := h.photoPath(id)
	if photoPath == "" {
		return c.Status(fiber.StatusNotFound).Send(nil)
	}

	c.Set("Cache-Control", "no-store")
	return c.SendFile(photoPath)
}

// photoPath finds the file for the campaign's photo.
func (h *ZeroClickLanding) photoPath(campaignID string) string {
	var thumbJSON string
	var sourceURL *string
	err := database.DB.QueryRow(
		`SELECT COALESCE(CAST(p.thumbnail_paths AS TEXT), ''), p.source_url
		   FROM zero_click_campaigns z
		   JOIN photos p ON p.id = z.photo_id
		  WHERE z.id = ? LIMIT 1`, campaignID,
	).Scan(&thumbJSON, &sourceURL)
	if err != nil {
		// photo_id may be null: fall back to the newest photo so the page still shows
		// something rather than a broken image.
		err = database.DB.QueryRow(
			`SELECT COALESCE(CAST(thumbnail_paths AS TEXT), ''), source_url
			   FROM photos WHERE status <> 'deleted' ORDER BY created_at DESC LIMIT 1`,
		).Scan(&thumbJSON, &sourceURL)
		if err != nil {
			return ""
		}
	}

	if thumbJSON != "" {
		var paths map[string]string
		if json.Unmarshal([]byte(thumbJSON), &paths) == nil {
			for _, key := range []string{"medium", "large", "preview", "small"} {
				if v := paths[key]; v != "" {
					if local := safeAssetPath(v); local != "" {
						return local
					}
				}
			}
		}
	}
	if sourceURL != nil && *sourceURL != "" {
		// A remote source URL cannot be re-served here; the page falls back to the
		// URL directly through the template.
		return ""
	}
	return ""
}

// safeAssetPath turns a stored asset URL into an on-disk path.
//
// Two roots are legitimate: uploaded library images live under /data/uploads, and
// the seeded photo set under /static/img/photos. Anything else — an absolute path,
// a traversal, a remote URL — is refused, so a stored value cannot reach outside
// these directories.
func safeAssetPath(u string) string {
	u = strings.TrimSpace(u)
	if u == "" {
		return ""
	}
	if !strings.HasPrefix(u, "/data/") && !strings.HasPrefix(u, "/static/") {
		return ""
	}

	rel := strings.TrimPrefix(u, "/")
	if rel == "" || strings.Contains(rel, "..") || strings.Contains(rel, "//") {
		return ""
	}
	// A path segment with a percent escape could smuggle a traversal past the checks
	// above once a filesystem decodes it.
	if strings.Contains(rel, "%") {
		return ""
	}
	return rel
}

// htmlEscape is the minimal escape the landing needs.
func htmlEscape(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;",
	)
	return r.Replace(s)
}

// zcLandingHTML is deliberately plain: one image, no chrome.
const zcLandingHTML = `<!DOCTYPE html>
<html lang="th">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, maximum-scale=1, viewport-fit=cover">
<meta name="robots" content="noindex,nofollow">
<meta property="og:image" content="/z/img/{{CODE}}">
<meta property="og:title" content="ภาพ">
<title>ภาพ</title>
<style>
  html,body{margin:0;padding:0;background:#000;height:100%}
  body{display:flex;align-items:center;justify-content:center;min-height:100vh;min-height:100dvh}
  a{display:block;width:100%;height:100%;line-height:0;-webkit-tap-highlight-color:transparent}
  img{width:100%;height:auto;max-height:100vh;max-height:100dvh;object-fit:contain;display:block}
  .cap{
    position:fixed;left:0;right:0;bottom:0;padding:14px 16px calc(14px + env(safe-area-inset-bottom));
    background:linear-gradient(to top,rgba(0,0,0,.72),rgba(0,0,0,0));
    color:#fff;font-family:-apple-system,BlinkMacSystemFont,"Noto Sans Thai",sans-serif;
    font-size:14px;line-height:1.5;pointer-events:none;
  }
  .cap:empty{display:none}
</style>
</head>
<body>
<a href="/zero-click/track/click/{{ID}}?redirect={{REDIRECT}}" rel="noopener">
  <img src="/z/img/{{CODE}}" alt="">
</a>
<div class="cap">{{CAPTION}}</div>
</body>
</html>`
