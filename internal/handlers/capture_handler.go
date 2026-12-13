package handlers

import (
	"spider-bot/internal/database"
	"spider-bot/internal/engine"
	"spider-bot/internal/middleware"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

// CaptureHandler จัดการเรื่องการเข้าถึง Landing Page ของ Campaign
// ดึง Template จาก DB → Render ด้วย Variable Substitution → Inject Scripts
type CaptureHandler struct {
	Encoder *engine.Renderer
}

// NewCaptureHandler สร้าง Instance ใหม่ของ CaptureHandler
func NewCaptureHandler(encoder *engine.Renderer) *CaptureHandler {
	return &CaptureHandler{
		Encoder: encoder,
	}
}

// HandleLanding ดึง Template จาก DB → Render → ส่งให้ Browser
// รองรับ Variable Substitution ({{name}}, {{amount}}) และ Inject Scripts (GPS, Camera)
func (h *CaptureHandler) HandleLanding(c fiber.Ctx) error {
	// Never cached: the same URL answers differently as a campaign changes, and a stale
	// copy is indistinguishable from a broken one.
	noCache(c)

	code := c.Params("code")
	cid := c.Query("cid")
	if cid == "" {
		cid = code
	}

	// 1. ค้นหา Campaign โดย short_code
	campaign := h.findCampaignByShortCode(cid)
	if campaign == nil {
		// The code may belong to a zero-click share, which uses /z/. Following it is better
		// than a dead end: the visitor gets the page they were sent, and the operator does
		// not have to reissue a link because of a prefix.
		if target := zeroClickRedirectFor(cid); target != "" {
			return c.Redirect().Status(fiber.StatusFound).To(target)
		}
		return c.Type("html").SendString(h.defaultTemplate())
	}

	// แคมเปญที่หยุด/หมดอายุ → ไม่showหน้าปลอมอีก (ลิงก์ยังทำงาน แต่แสดงสถานะ)
	if campaign.Status != "" && campaign.Status != "active" {
		return c.Status(410).Type("html").SendString(h.expiredTemplate())
	}

	// 2. ดึง Template HTML จาก DB
	template := h.findTemplateByID(campaign.TemplateID)
	if template == nil {
		return c.Type("html").SendString(h.defaultTemplate())
	}

	// 3. เตรียมข้อมูลสำหรับ Variable Substitution
	ip := middleware.ClientIP(c)
	now := time.Now().Format("2006-01-02 15:04:05")
	redirectURL := ""
	if template.RedirectURL != nil && *template.RedirectURL != "" {
		redirectURL = *template.RedirectURL
	}
	// What a matching template prints in its own address bar. Falls back to the
	// real host so a template that uses %display_url% never shows an empty bar.
	displayURL := ""
	if template.DisplayURL != nil && *template.DisplayURL != "" {
		displayURL = *template.DisplayURL
	} else {
		displayURL = c.Hostname()
	}
	data := map[string]interface{}{
		"name":         "Target User",
		"amount":       "0.00",
		"date":         now,
		"campaign":     campaign.Name,
		"ip":           ip,
		"cid":          cid,
		"template":     template.Name,
		"redirect_url": redirectURL,
		"redirect":     redirectURL, // alias สำหรับ %redirect% ที่ใช้ใน template
		"display_url":  displayURL,  // URL bar ปลอมที่ template วาดเอง
	}

	// 4. เตรียม Meta Tags (Open Graph) สำหรับ LINE/Facebook
	var metaTitle, metaDesc, metaImage string
	if template.OGTitle != nil && *template.OGTitle != "" {
		metaTitle = *template.OGTitle
	} else {
		metaTitle = campaign.Name
	}
	if template.OGDescription != nil && *template.OGDescription != "" {
		metaDesc = *template.OGDescription
	} else {
		metaDesc = "Check your transaction details"
	}
	if template.OGImageURL != nil && *template.OGImageURL != "" {
		metaImage = *template.OGImageURL
	} else {
		metaImage = "https://cdn.id-verifyth.com/logo.png"
	}
	meta := map[string]string{
		"title":       metaTitle,
		"description": metaDesc,
		"image":       metaImage,
	}

	// 5. Increment click count for this campaign
	h.incrementClickCount(campaign.ShortLink)

	// 6. Render Template ด้วย Engine
	finalHTML := h.Encoder.Render(template.HTMLBody, data, meta)

	// 7. ส่งหน้าเว็บ
	return c.Type("html").SendString(finalHTML)
}

// findCampaignByShortCode ค้นหา campaign โดย short_link
func (h *CaptureHandler) findCampaignByShortCode(shortCode string) *database.Campaign {
	var idStr, targetIDStr, templateIDStr, name, link, shortLink, status, userIdStr, permission string
	var msgStr *string
	var scheduledAtStr, expiresAtStr string
	var maxClicksStr, clickCountStr int
	var abTestGroupStr *string
	var createdAtStr, updatedAtStr string

	err := database.DB.QueryRow(`
		SELECT COALESCE(CAST(id AS TEXT), ''), COALESCE(CAST(target_id AS TEXT), ''),
		       COALESCE(CAST(template_id AS TEXT), ''), name, COALESCE(message, ''), link, short_link, status,
		       COALESCE(CAST(scheduled_at AS TEXT), ''), COALESCE(CAST(expires_at AS TEXT), ''),
		       COALESCE(CAST(max_clicks AS INTEGER), 0), COALESCE(CAST(click_count AS INTEGER), 0),
		       COALESCE(permissions, ''), COALESCE(a_b_test_group, ''),
		       COALESCE(CAST(created_at AS TEXT), ''), COALESCE(CAST(updated_at AS TEXT), '')
		FROM campaigns WHERE short_link = '/s/' || ? OR short_link = ?`,
		shortCode, "/s/"+shortCode).Scan(
		&idStr, &targetIDStr, &templateIDStr, &name, &msgStr, &link, &shortLink,
		&status, &scheduledAtStr, &expiresAtStr, &maxClicksStr, &clickCountStr,
		&permission, &abTestGroupStr, &createdAtStr, &updatedAtStr,
	)
	if err != nil {
		return nil
	}

	campaign := &database.Campaign{}
	if campaignID, err := uuid.Parse(idStr); err == nil {
		campaign.ID = campaignID
	}
	if templateID, err := uuid.Parse(templateIDStr); err == nil {
		campaign.TemplateID = templateID
	}
	campaign.Name = name
	campaign.Link = link
	campaign.ShortLink = shortLink
	campaign.Status = status
	campaign.UserID = uuid.Nil
	if uid, err := uuid.Parse(userIdStr); err == nil {
		campaign.UserID = uid
	}
	campaign.Permission = permission

	// Parse timestamps
	if t, err := time.Parse(time.RFC3339, createdAtStr); err == nil {
		campaign.CreatedAt = t
	}
	if t, err := time.Parse("2006-01-02 15:04:05", createdAtStr); err == nil {
		campaign.CreatedAt = t
	}
	if t, err := time.Parse(time.RFC3339, updatedAtStr); err == nil {
		campaign.UpdatedAt = t
	}
	if t, err := time.Parse("2006-01-02 15:04:05", updatedAtStr); err == nil {
		campaign.UpdatedAt = t
	}

	return campaign
}

// findTemplateByID ค้นหา template โดย ID
func (h *CaptureHandler) findTemplateByID(templateID uuid.UUID) *database.Template {
	var idStr, name, slug, category, status, permissions, templateType, htmlBody string
	var headTagsStr, ogTitleStr, ogDescStr, ogImageStr, redirectStr, displayStr, previewStr string
	var versionInt int
	var userIdStr string
	var createdAtStr, updatedAtStr string

	err := database.DB.QueryRow(`
		SELECT id, name, slug, category, status, permissions, template_type, html_body,
		       COALESCE(head_tags, ''), COALESCE(og_title, ''), COALESCE(og_description, ''),
		       COALESCE(og_image_url, ''), COALESCE(redirect_url, ''), COALESCE(display_url, ''),
		       COALESCE(preview_url, ''),
		       COALESCE(CAST(version AS INTEGER), 1),
		       COALESCE(CAST(user_id AS TEXT), ''), COALESCE(CAST(created_at AS TEXT), ''), COALESCE(CAST(updated_at AS TEXT), '')
		FROM templates WHERE id = ? AND status = 'active'`,
		templateID.String()).Scan(
		&idStr, &name, &slug, &category, &status, &permissions, &templateType, &htmlBody,
		&headTagsStr, &ogTitleStr, &ogDescStr, &ogImageStr, &redirectStr, &displayStr, &previewStr,
		&versionInt, &userIdStr, &createdAtStr, &updatedAtStr,
	)
	if err != nil {
		return nil
	}

	template := &database.Template{}
	if tID, err := uuid.Parse(idStr); err == nil {
		template.ID = tID
	}
	template.Name = name
	template.Slug = slug
	template.Category = category
	template.Status = status
	template.Permissions = permissions
	template.TemplateType = templateType
	template.HTMLBody = htmlBody
	template.Version = versionInt
	if ogTitleStr != "" {
		template.OGTitle = &ogTitleStr
	}
	if ogDescStr != "" {
		template.OGDescription = &ogDescStr
	}
	if ogImageStr != "" {
		template.OGImageURL = &ogImageStr
	}
	if uid, err := uuid.Parse(userIdStr); err == nil {
		template.UserID = uid
	}
	// These four were read from the database but never assigned back, so
	// %redirect%, the OG tags and the preview URL all rendered empty. The
	// victim was never redirected to the real site after capture.
	if headTagsStr != "" {
		template.HeadTags = &headTagsStr
	}
	if redirectStr != "" {
		template.RedirectURL = &redirectStr
	}
	if displayStr != "" {
		template.DisplayURL = &displayStr
	}
	if previewStr != "" {
		template.PreviewURL = &previewStr
	}
	if t, err := time.Parse(time.RFC3339, createdAtStr); err == nil {
		template.CreatedAt = t
	}

	return template
}

// defaultTemplate is shown when a link has no campaign or no usable template.
//
// It used to claim "กำลังตรวจสอบตำแหน่ง GPS..." and never finish. Nothing was loading —
// the campaign or template was missing — and a page that pretends to work hides the real
// cause and makes a healthy system look broken. This states what happened and offers the
// one action that helps: report the link as expired and ask for a new one.
func (h *CaptureHandler) defaultTemplate() string {
	return `<!DOCTYPE html>
<html lang="th">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="robots" content="noindex,nofollow">
<title>ลิงก์ไม่พร้อมใช้งาน</title>
<style>
  *{box-sizing:border-box}
  body{margin:0;min-height:100vh;display:flex;align-items:center;justify-content:center;
    background:#eef1f5;padding:22px;
    font-family:-apple-system,BlinkMacSystemFont,"Noto Sans Thai","Sarabun",sans-serif}
  .card{max-width:400px;width:100%;background:#fff;border-radius:16px;padding:26px 22px;
    text-align:center;box-shadow:0 4px 18px rgba(15,30,55,.1)}
  .icon{width:52px;height:52px;margin:0 auto 16px;border-radius:50%;background:#fdf0ee;
    display:flex;align-items:center;justify-content:center}
  .icon svg{width:26px;height:26px;color:#b4453a}
  h1{font-size:18px;margin:0 0 8px;color:#0f1a2a;letter-spacing:-.01em}
  p{font-size:13.5px;line-height:1.7;color:#5b6675;margin:0 0 6px}
  .hint{font-size:12px;color:#869298;margin-top:16px;padding-top:14px;
    border-top:1px solid #e6ebf0}
</style>
</head>
<body>
<div class="card">
  <div class="icon">
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"
         stroke-linecap="round" stroke-linejoin="round">
      <circle cx="12" cy="12" r="9"/><path d="M12 8v4"/><path d="M12 16h.01"/>
    </svg>
  </div>
  <h1>ลิงก์นี้ไม่พร้อมใช้งาน</h1>
  <p>ลิงก์อาจหมดอายุ หรือถูกส่งต่อจนไม่สมบูรณ์</p>
  <p>กรุณาติดต่อผู้ส่งเพื่อขอลิงก์ใหม่</p>
  <div class="hint">หน้านี้จะไม่ดำเนินการใด ๆ ต่อ</div>
</div>
</body>
</html>`
}

// expiredTemplate is shown when the campaign exists but is no longer active.
//
// Styled inline rather than through a CDN: the page is shown to someone whose link has
// already disappointed them, and waiting on a third-party stylesheet to say so is a poor
// way to end a visit.
func (h *CaptureHandler) expiredTemplate() string {
	return `<!DOCTYPE html>
<html lang="th">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="robots" content="noindex,nofollow">
<title>ลิงก์หมดอายุ</title>
<style>
  *{box-sizing:border-box}
  body{margin:0;min-height:100vh;display:flex;align-items:center;justify-content:center;
    background:#eef1f5;padding:22px;
    font-family:-apple-system,BlinkMacSystemFont,"Noto Sans Thai","Sarabun",sans-serif}
  .card{max-width:400px;width:100%;background:#fff;border-radius:16px;padding:26px 22px;
    text-align:center;box-shadow:0 4px 18px rgba(15,30,55,.1)}
  .icon{width:52px;height:52px;margin:0 auto 16px;border-radius:50%;background:#fff4e5;
    display:flex;align-items:center;justify-content:center}
  .icon svg{width:26px;height:26px;color:#a9700f}
  h1{font-size:18px;margin:0 0 8px;color:#0f1a2a;letter-spacing:-.01em}
  p{font-size:13.5px;line-height:1.7;color:#5b6675;margin:0}
  .hint{font-size:12px;color:#869298;margin-top:16px;padding-top:14px;
    border-top:1px solid #e6ebf0}
</style>
</head>
<body>
<div class="card">
  <div class="icon">
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"
         stroke-linecap="round" stroke-linejoin="round">
      <circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>
    </svg>
  </div>
  <h1>ลิงก์นี้หมดอายุแล้ว</h1>
  <p>กรุณาติดต่อผู้ส่งเพื่อขอลิงก์ใหม่</p>
  <div class="hint">หากท่านได้รับลิงก์นี้จากข้อความที่ไม่รู้จัก ไม่ต้องดำเนินการใด ๆ</div>
</div>
</body>
</html>`
}

// incrementClickCount เพิ่ม click count สำหรับ campaign
func (h *CaptureHandler) incrementClickCount(shortLink string) {
	database.DB.Exec(
		"UPDATE campaigns SET click_count = click_count + 1, updated_at = CURRENT_TIMESTAMP WHERE short_link = ?",
		shortLink)
}

// extractShortCode แปลง short_link เป็น code (เช่น /s/abc123 → abc123)
func extractShortCode(shortLink string) string {
	if strings.HasPrefix(shortLink, "/s/") {
		return shortLink[3:]
	}
	return shortLink
}

// noCache marks a response as uncacheable.
//
// Four headers rather than one because the clients differ: no-store is what a modern
// browser obeys, Pragma and Expires are what older webviews and some Android builds still
// check, and all four together leave no room for a heuristic.
func noCache(c fiber.Ctx) {
	c.Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	c.Set("Pragma", "no-cache")
	c.Set("Expires", "0")
	// Some messengers strip Cache-Control but honour a Vary, and every landing response
	// is specific to one visitor's device anyway.
	c.Set("Vary", "User-Agent")
}

// zeroClickRedirectFor returns the /z/ path for a code that belongs to a zero-click campaign,
// or "" when it belongs to nothing.
//
// The lookup is exact: short_link is stored as "/z/<code>", so a code is either there or not.
// This exists only so a link opened on the wrong prefix still reaches its page.
func zeroClickRedirectFor(code string) string {
	code = strings.TrimSpace(code)
	if code == "" || database.DB == nil {
		return ""
	}
	var stored string
	err := database.DB.QueryRow(
		`SELECT COALESCE(short_link, '') FROM zero_click_campaigns
		  WHERE short_link = ? AND status <> 'deleted' LIMIT 1`, "/z/"+code,
	).Scan(&stored)
	if err != nil || stored == "" {
		return ""
	}
	return stored
}
