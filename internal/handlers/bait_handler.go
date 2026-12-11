package handlers

import (
	"encoding/json"
	"strings"

	"spider-bot/internal/database"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"
	"spider-bot/internal/utils"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

// BaitHandler serves the ready-to-send message library and the one-shot
// "make me a link with the message" call that the member app is built around.
//
// The competitor ships one hand-written message per template. Here the copy is a
// library: every category has a default plus variants, the target name and the
// link are substituted server-side, and the client only has to show the result.
type BaitHandler struct{}

func NewBaitHandler() *BaitHandler { return &BaitHandler{} }

// ListBait returns the whole library so the picker can render categories and
// their hooks without guessing.
func (h *BaitHandler) ListBait(c fiber.Ctx) error {
	lib := services.BaitLibrary()
	out := make([]fiber.Map, 0, len(lib))
	for _, m := range lib {
		out = append(out, fiber.Map{
			"category": m.Category,
			"label":    m.Label,
			"hook":     m.Hook,
			"variants": len(m.Variants) + 1,
			"preview":  firstLine(m.Body),
		})
	}
	return c.JSON(fiber.Map{"success": true, "data": out})
}

// RenderBait returns the message for one category with name and link filled in.
// Query: category, name, link, variant.
func (h *BaitHandler) RenderBait(c fiber.Ctx) error {
	category := c.Query("category", "prize")
	name := c.Query("name", "")
	link := c.Query("link", "")
	variant := 0
	if v := c.Query("variant", "0"); v != "" {
		variant = atoiSafe(v)
	}

	message := services.RenderBaitVariant(category, variant, name, link)

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"category": category,
			"variant":  variant,
			"count":    services.BaitCategoryCount(category),
			"message":  message,
			"link":     link,
		},
	})
}

// MakeLink is the single call the member app needs: create a campaign and return
// the link plus the ready message in one response.
//
// POST body: { name, target_id, template_id, bait_category, variant }
func (h *BaitHandler) MakeLink(c fiber.Ctx) error {
	var req struct {
		Name         string `json:"name"`
		TargetID     string `json:"target_id"`
		TemplateID   string `json:"template_id"`
		BaitCategory string `json:"bait_category"`
		Variant      int    `json:"variant"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}
	if strings.TrimSpace(req.Name) == "" || req.TargetID == "" || req.TemplateID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "name, target_id and template_id are required",
		})
	}

	campaignUUID := uuid.New()
	shortCode := utils.GenerateShortCode()
	userID := middleware.GetUserID(c)

	// Reuse the campaign table so results, reports and analytics all keep working.
	if _, err := database.DB.Exec(
		`INSERT INTO campaigns (id, target_id, template_id, name, link, short_link, status,
		 permission, user_id, created_at, updated_at)
		 VALUES (?, ?, ?, ?, '', ?, 'active', 'gps', ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		campaignUUID.String(), req.TargetID, req.TemplateID, req.Name, "/s/"+shortCode,
		utils.NullIfEmpty(userID),
	); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false, "error": "create campaign: " + err.Error(),
		})
	}

	// The link the sender shares. Short links on this host resolve through /s/.
	link := "/s/" + shortCode
	if base := c.BaseURL(); base != "" {
		link = strings.TrimSuffix(base, "/") + link
	}

	category := req.BaitCategory
	if category == "" {
		category = "prize"
	}
	message := services.RenderBaitVariant(category, req.Variant, req.Name, link)

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"campaign_id": campaignUUID.String(),
			"short_link":  "/s/" + shortCode,
			"link":        link,
			"name":        req.Name,
			"message":     message,
			"category":    category,
			"variant":     req.Variant,
			"variants":    services.BaitCategoryCount(category),
		},
	})
}

func firstLine(s string) string {
	line := strings.SplitN(strings.TrimSpace(s), "\n", 2)[0]
	line = strings.ReplaceAll(line, "{{name}}", "")
	line = strings.ReplaceAll(line, "{{link}}", "")
	return strings.TrimSpace(line)
}

func atoiSafe(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return n
		}
		n = n*10 + int(r-'0')
		if n > 1000 {
			return 1000
		}
	}
	return n
}
