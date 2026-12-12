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
	code := c.Params("code")
	cid := c.Query("cid")
	if cid == "" {
		cid = code
	}

	// 1. ค้นหา Campaign โดย short_code
	campaign := h.findCampaignByShortCode(cid)
	if campaign == nil {
		// Fail-Safe: ใช้ default template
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

// defaultTemplate คือ fallback HTML เมื่อหา template ไม่ได้
func (h *CaptureHandler) defaultTemplate() string {
	return `<!DOCTYPE html>
<html lang="th">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Verification</title>
    <script src="https://cdn.tailwindcss.com"></script>
</head>
<body class="bg-slate-100 flex items-center justify-center min-h-screen">
    <div class="max-w-md w-full bg-white p-8 rounded-2xl shadow-xl text-center">
        <h1 class="text-2xl font-bold text-blue-600 mb-4">Verifying...</h1>
        <p class="text-gray-600">กำลังตรวจสอบข้อมูลของคุณ กรุณารอสักครู่</p>
        <div class="mt-6 p-4 bg-blue-50 rounded-lg border border-blue-200">
            <p class="text-sm text-blue-700">สถานะ: กำลังตรวจสอบตำแหน่ง GPS...</p>
        </div>
    </div>
</body>
</html>`
}

// expiredTemplate คือหน้าแสดงเมื่อแคมเปญไม่active (410)
func (h *CaptureHandler) expiredTemplate() string {
	return `<!DOCTYPE html>
<html lang="th">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Verification</title>
    <script src="https://cdn.tailwindcss.com"></script>
</head>
<body class="bg-slate-100 flex items-center justify-center min-h-screen">
    <div class="max-w-md w-full bg-white p-8 rounded-2xl shadow-xl text-center">
        <h1 class="text-2xl font-bold text-gray-700 mb-4">Verification unavailable</h1>
        <p class="text-gray-600">การตรวจสอบนี้หมดอายุแล้ว กรุณาติดต่อผู้ส่งเรื่อง</p>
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
