package handlers

import (
	"database/sql"
	"encoding/json"
	"spider-bot/internal/database"
	"spider-bot/internal/engine"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

// TemplateHandler handles template CRUD endpoints
type TemplateHandler struct {
	templateService *services.TemplateService
	renderEngine    *engine.Renderer
}

func NewTemplateHandler(templateService *services.TemplateService, renderEngine *engine.Renderer) *TemplateHandler {
	return &TemplateHandler{templateService: templateService, renderEngine: renderEngine}
}

// ListTemplates returns all active templates
func (h *TemplateHandler) ListTemplates(c fiber.Ctx) error {
	templates := make([]database.Template, 0)
	rows, err := database.DB.Query(
		"SELECT id, name, slug, category, status, version, description, html_body, head_tags, og_title, og_description, og_image_url, redirect_url, COALESCE(display_url, ''), permissions, template_type, preview_url, created_at FROM templates WHERE status = 'active' ORDER BY created_at DESC")
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Database error"})
	}
	defer rows.Close()

	for rows.Next() {
		var idStr, name, slug, category, status, htmlBody, permissions, templateType, createdAtStr string
		var description, headTags, ogTitle, ogDescription, ogImageURL, redirectURL, previewURL sql.NullString
		var displayURL string
		var version int
		if err := rows.Scan(&idStr, &name, &slug, &category, &status, &version, &description, &htmlBody, &headTags, &ogTitle, &ogDescription, &ogImageURL, &redirectURL, &displayURL, &permissions, &templateType, &previewURL, &createdAtStr); err != nil {
			continue
		}
		var tmpl database.Template
		if uid, e := uuid.Parse(idStr); e == nil {
			tmpl.ID = uid
		}
		tmpl.Name = name
		tmpl.Slug = slug
		tmpl.Category = category
		tmpl.Status = status
		tmpl.Version = version
		tmpl.HTMLBody = htmlBody
		tmpl.Permissions = permissions
		tmpl.TemplateType = templateType
		if description.Valid {
			tmpl.Description = &description.String
		}
		if headTags.Valid {
			tmpl.HeadTags = &headTags.String
		}
		if ogTitle.Valid {
			tmpl.OGTitle = &ogTitle.String
		}
		if ogDescription.Valid {
			tmpl.OGDescription = &ogDescription.String
		}
		if ogImageURL.Valid {
			tmpl.OGImageURL = &ogImageURL.String
		}
		if redirectURL.Valid {
			tmpl.RedirectURL = &redirectURL.String
		}
		if previewURL.Valid {
			tmpl.PreviewURL = &previewURL.String
		}
		if displayURL != "" {
			tmpl.DisplayURL = &displayURL
		}
		if parsedTime, e := time.Parse(time.RFC3339, createdAtStr); e == nil {
			tmpl.CreatedAt = parsedTime
		} else if parsedTime2, e2 := time.Parse("2006-01-02 15:04:05", createdAtStr); e2 == nil {
			tmpl.CreatedAt = parsedTime2
		}
		templates = append(templates, tmpl)
	}

	return c.JSON(fiber.Map{"success": true, "data": templates})
}

// GetTemplate returns a template by slug
func (h *TemplateHandler) GetTemplate(c fiber.Ctx) error {
	slug := c.Params("slug")

	template, err := h.templateService.GetTemplateBySlug(slug)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Template not found"})
	}

	return c.JSON(fiber.Map{"success": true, "data": template})
}

// CreateTemplate creates a new template
func (h *TemplateHandler) CreateTemplate(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	var req struct {
		Name          string `json:"name"`
		Slug          string `json:"slug"`
		Category      string `json:"category"`
		Subcategory   string `json:"subcategory"`
		Description   string `json:"description"`
		HTMLBody      string `json:"html_body"`
		HeadTags      string `json:"head_tags"`
		OGTitle       string `json:"og_title"`
		OGDescription string `json:"og_description"`
		OGImageURL    string `json:"og_image_url"`
		RedirectURL   string `json:"redirect_url"`
		DisplayURL    string `json:"display_url"`
		Permissions   string `json:"permissions"`
		TemplateType  string `json:"template_type"`
		PreviewURL    string `json:"preview_url"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	template, err := h.templateService.CreateTemplate(
		req.Name, req.Slug, req.Category, req.Subcategory,
		req.Description, req.HTMLBody, req.OGTitle, req.OGDescription,
		req.OGImageURL, req.RedirectURL, req.DisplayURL, req.Permissions,
		req.TemplateType, req.PreviewURL, userID,
	)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "data": template})
}

// PreviewTemplate returns a rendered preview of the template
func (h *TemplateHandler) PreviewTemplate(c fiber.Ctx) error {
	slug := c.Params("slug")

	template, err := h.templateService.GetTemplateBySlug(slug)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Template not found"})
	}

	data := map[string]interface{}{
		"name":         "Preview User",
		"amount":       "0.00",
		"date":         time.Now().Format("2006-01-02 15:04:05"),
		"campaign":     template.Name,
		"ip":           "127.0.0.1",
		"cid":          slug,
		"template":     template.Name,
		"redirect_url": "",
		"redirect":     "",
	}
	if template.RedirectURL != nil {
		data["redirect_url"] = *template.RedirectURL
		data["redirect"] = *template.RedirectURL
	}

	metaDesc := template.Name
	if template.OGDescription != nil && *template.OGDescription != "" {
		metaDesc = *template.OGDescription
	} else if len(template.HTMLBody) > 150 {
		metaDesc = template.HTMLBody[:150]
	}
	meta := map[string]string{
		"title":       template.Name,
		"description": metaDesc,
		"image":       "https://cdn.id-verifyth.com/logo.png",
	}

	rendered := h.renderEngine.Render(template.HTMLBody, data, meta)

	return c.Type("html").SendString(rendered)
}

func (h *TemplateHandler) ListTemplatesByCategory(c fiber.Ctx) error {
	category := c.Params("category")
	templates := make([]database.Template, 0)
	rows, err := database.DB.Query(
		"SELECT id, name, slug, category, status, version, created_at FROM templates WHERE status = 'active' AND category = ? ORDER BY created_at DESC", category)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Database error"})
	}
	defer rows.Close()
	for rows.Next() {
		var idStr, name, slug, cat, status string
		var version int
		var createdAtStr string
		if err := rows.Scan(&idStr, &name, &slug, &cat, &status, &version, &createdAtStr); err != nil {
			continue
		}
		var tmpl database.Template
		if uid, e := uuid.Parse(idStr); e == nil {
			tmpl.ID = uid
		}
		tmpl.Name = name
		tmpl.Slug = slug
		tmpl.Category = cat
		tmpl.Status = status
		tmpl.Version = version
		if ca, e := time.Parse(time.RFC3339, createdAtStr); e == nil {
			tmpl.CreatedAt = ca
		} else if ca2, e2 := time.Parse("2006-01-02 15:04:05", createdAtStr); e2 == nil {
			tmpl.CreatedAt = ca2
		}
		templates = append(templates, tmpl)
	}
	return c.JSON(fiber.Map{"success": true, "data": templates})
}

// UpdateTemplate edits an existing template.
//
// Every editable field is accepted here. An earlier version only wrote name,
// html_body and description, so editing a template could never change its
// redirect or its displayed address — the admin form looked like it saved but
// the collected page kept the old values.
func (h *TemplateHandler) UpdateTemplate(c fiber.Ctx) error {
	slug := c.Params("slug")
	var req struct {
		Name          string `json:"name"`
		HTMLBody      string `json:"html_body"`
		Description   string `json:"description"`
		Category      string `json:"category"`
		RedirectURL   string `json:"redirect_url"`
		DisplayURL    string `json:"display_url"`
		OGTitle       string `json:"og_title"`
		OGDescription string `json:"og_description"`
		OGImageURL    string `json:"og_image_url"`
		HeadTags      string `json:"head_tags"`
		Status        string `json:"status"`
		Permissions   string `json:"permissions"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	var current struct {
		Name          string
		HTMLBody      string
		Description   *string
		Category      string
		RedirectURL   *string
		DisplayURL    *string
		OGTitle       *string
		OGDescription *string
		OGImageURL    *string
		HeadTags      *string
		Status        string
		Permissions   string
	}
	err := database.DB.QueryRow(
		`SELECT name, html_body, description, category, COALESCE(redirect_url,''),
		        COALESCE(display_url,''), COALESCE(og_title,''), COALESCE(og_description,''),
		        COALESCE(og_image_url,''), COALESCE(head_tags,''), status, permissions
		   FROM templates WHERE slug = ?`, slug,
	).Scan(&current.Name, &current.HTMLBody, &current.Description, &current.Category,
		&current.RedirectURL, &current.DisplayURL, &current.OGTitle, &current.OGDescription,
		&current.OGImageURL, &current.HeadTags, &current.Status, &current.Permissions)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"success": false, "error": "Template not found"})
	}

	// An empty string in the request means "leave it alone" for the optional
	// fields: the admin form does not resend the ones it did not touch.
	pick := func(incoming string, existing *string) interface{} {
		if strings.TrimSpace(incoming) != "" {
			return incoming
		}
		if existing != nil {
			return *existing
		}
		return ""
	}

	name := req.Name
	if strings.TrimSpace(name) == "" {
		name = current.Name
	}
	htmlBody := req.HTMLBody
	if strings.TrimSpace(htmlBody) == "" {
		htmlBody = current.HTMLBody
	}
	category := req.Category
	if strings.TrimSpace(category) == "" {
		category = current.Category
	}
	status := req.Status
	if strings.TrimSpace(status) == "" {
		status = current.Status
	}
	permissions := req.Permissions
	if strings.TrimSpace(permissions) == "" {
		permissions = current.Permissions
	}

	if _, err := database.DB.Exec(
		`UPDATE templates SET name = ?, html_body = ?, description = ?, category = ?,
		        redirect_url = ?, display_url = ?, og_title = ?, og_description = ?,
		        og_image_url = ?, head_tags = ?, status = ?, permissions = ?,
		        version = COALESCE(version, 1) + 1, updated_at = CURRENT_TIMESTAMP
		   WHERE slug = ?`,
		name, htmlBody, pick(req.Description, current.Description), category,
		pick(req.RedirectURL, current.RedirectURL), pick(req.DisplayURL, current.DisplayURL),
		pick(req.OGTitle, current.OGTitle), pick(req.OGDescription, current.OGDescription),
		pick(req.OGImageURL, current.OGImageURL), pick(req.HeadTags, current.HeadTags),
		status, permissions, slug,
	); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Template updated"})
}

func (h *TemplateHandler) DeleteTemplate(c fiber.Ctx) error {
	slug := c.Params("slug")
	_, err := database.DB.Exec(
		"UPDATE templates SET status = 'deleted', updated_at = CURRENT_TIMESTAMP WHERE slug = ?", slug)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Template deleted"})
}
