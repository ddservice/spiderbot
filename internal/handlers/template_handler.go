package handlers

import (
	"database/sql"
	"encoding/json"
	"spider-bot/internal/database"
	"spider-bot/internal/engine"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"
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
		"SELECT id, name, slug, category, status, version, description, html_body, head_tags, og_title, og_description, og_image_url, redirect_url, permissions, template_type, preview_url, created_at FROM templates WHERE status = 'active' ORDER BY created_at DESC")
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Database error"})
	}
	defer rows.Close()

	for rows.Next() {
		var idStr, name, slug, category, status, htmlBody, permissions, templateType, createdAtStr string
		var description, headTags, ogTitle, ogDescription, ogImageURL, redirectURL, previewURL sql.NullString
		var version int
		if err := rows.Scan(&idStr, &name, &slug, &category, &status, &version, &description, &htmlBody, &headTags, &ogTitle, &ogDescription, &ogImageURL, &redirectURL, &permissions, &templateType, &previewURL, &createdAtStr); err != nil {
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

func (h *TemplateHandler) UpdateTemplate(c fiber.Ctx) error {
	slug := c.Params("slug")
	var req struct {
		Name        string `json:"name"`
		HTMLBody    string `json:"html_body"`
		Description string `json:"description"`
		Category    string `json:"category"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}
	_, execErr := database.DB.Exec(
		"UPDATE templates SET name = ?, html_body = ?, description = ?, updated_at = CURRENT_TIMESTAMP WHERE slug = ?",
		req.Name, req.HTMLBody, req.Description, slug)
	if execErr != nil {
		return c.JSON(fiber.Map{"success": false, "error": execErr.Error()})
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
