package handlers

import (
	"encoding/json"
	"strings"

	"spider-bot/internal/database"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"
	"spider-bot/internal/utils"

	"github.com/gofiber/fiber/v3"
)

// Template import from a link.
//
// The competitor offers "create a template from a link" for Facebook, YouTube, TikTok
// and Maps, and what it produces is a copy of the target page. This produces a share
// card built from the metadata the page publishes for sharing — the same OpenGraph
// fields LINE and Facebook read — which stays correct when the target changes its
// markup, and which belongs to this deployment instead of imitating another site.
type TemplateImportHandler struct {
	importer *services.LinkImporter
}

func NewTemplateImportHandler(importer *services.LinkImporter) *TemplateImportHandler {
	return &TemplateImportHandler{importer: importer}
}

// Preview fetches the metadata and returns the rendered page without saving anything.
//
// Preview first is deliberate: the operator sees exactly what the card will look like
// before a template exists, so a wrong or empty link never becomes a campaign.
func (h *TemplateImportHandler) Preview(c fiber.Ctx) error {
	var req struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "error": "invalid body"})
	}

	preview, err := h.importer.Fetch(req.URL)
	if err != nil {
		// A refused URL is a normal outcome, not a server error: it is reported as a
		// reason the operator can act on.
		return c.JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	targetURL := preview.FinalURL
	if targetURL == "" {
		targetURL = req.URL
	}
	htmlBody := services.RenderShareCard(preview, targetURL)

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"preview": preview,
			"html":    htmlBody,
			"suggested": fiber.Map{
				"name":           preview.Title,
				"slug":           slugFromDomain(preview.Domain),
				"category":       "social",
				"og_title":       preview.Title,
				"og_description": preview.Description,
				"og_image_url":   preview.Image,
				"redirect_url":   targetURL,
				"display_url":    preview.Domain,
			},
		},
	})
}

// Save stores the previewed card as a template.
func (h *TemplateImportHandler) Save(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	var req struct {
		URL        string `json:"url"`
		Name       string `json:"name"`
		Slug       string `json:"slug"`
		Category   string `json:"category"`
		RedirectTo string `json:"redirect_url"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "error": "invalid body"})
	}
	if strings.TrimSpace(req.Slug) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "error": "slug is required"})
	}

	// Re-fetch rather than trusting HTML posted by the caller: a client could otherwise
	// store arbitrary markup under the import path, and the card is cheap to rebuild.
	preview, err := h.importer.Fetch(req.URL)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	targetURL := req.RedirectTo
	if strings.TrimSpace(targetURL) == "" {
		targetURL = preview.FinalURL
		if strings.TrimSpace(targetURL) == "" {
			targetURL = req.URL
		}
	}
	htmlBody := services.RenderShareCard(preview, targetURL)

	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = preview.Title
	}
	category := strings.TrimSpace(req.Category)
	if category == "" {
		category = "social"
	}

	// The slug must be unique; a duplicate is a conflict the caller can resolve, not a
	// silent overwrite of someone else's template.
	var existing int
	if err := database.DB.QueryRow(
		"SELECT COUNT(*) FROM templates WHERE slug = ?", req.Slug).Scan(&existing); err == nil && existing > 0 {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"success": false, "error": "slug already exists: " + req.Slug,
		})
	}

	var displayURL *string
	if preview.Domain != "" {
		displayURL = &preview.Domain
	}
	var ogImage *string
	if preview.Image != "" {
		ogImage = &preview.Image
	}
	var ogDesc *string
	if preview.Description != "" {
		ogDesc = &preview.Description
	}

	_, err = database.DB.Exec(
		`INSERT INTO templates (name, slug, category, description, html_body, og_title, og_description,
		    og_image_url, redirect_url, display_url, permissions, template_type, status, version, user_id, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'gps', 'social', 'active', 1, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		name, req.Slug, category, preview.Description, htmlBody,
		utils.NullIfEmpty(preview.Title), ogDesc, ogImage,
		utils.NullIfEmpty(targetURL), displayURL, utils.NullIfEmpty(userID),
	)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false, "error": "cannot save: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"slug":     req.Slug,
			"name":     name,
			"category": category,
			"preview":  preview,
		},
	})
}

// slugFromDomain builds a readable default slug.
func slugFromDomain(domain string) string {
	d := strings.ToLower(strings.TrimSpace(domain))
	if d == "" {
		return "link-import"
	}
	var b strings.Builder
	prevDash := false
	for _, r := range d {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			prevDash = false
		default:
			if !prevDash {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "link-import"
	}
	return out
}
