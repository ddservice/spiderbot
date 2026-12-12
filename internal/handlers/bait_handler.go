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
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "name is required",
		})
	}

	category := strings.TrimSpace(req.BaitCategory)
	if category == "" {
		category = "prize"
	}
	if services.BaitCategoryCount(category) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "unknown bait category: " + category,
		})
	}

	// The template follows the category unless one was named explicitly: a caller asking
	// for a ticket framing should not also have to know which template row to use.
	templateID := strings.TrimSpace(req.TemplateID)
	if templateID == "" {
		var picked string
		err := database.DB.QueryRow(
			`SELECT CAST(id AS TEXT) FROM templates
			  WHERE status = 'active' AND category = ?
			  ORDER BY version DESC LIMIT 1`, category).Scan(&picked)
		if err != nil || picked == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error":   "no active template for category: " + category,
			})
		}
		templateID = picked
	}

	campaignUUID := uuid.New()
	shortCode := utils.GenerateShortCode()
	userID := middleware.GetUserID(c)

	// Reuse the campaign table so results, reports and analytics all keep working.
	var targetArg interface{}
	if t := strings.TrimSpace(req.TargetID); t != "" {
		targetArg = t
	}

	if _, err := database.DB.Exec(
		`INSERT INTO campaigns (id, target_id, template_id, name, link, short_link, status,
		 permissions, user_id, created_at, updated_at)
		 VALUES (?, ?, ?, ?, '', ?, 'active', 'gps', ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		campaignUUID.String(), targetArg, templateID, name, "/s/"+shortCode,
		utils.NullIfEmpty(userID),
	); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false, "error": "create campaign: " + err.Error(),
		})
	}

	// The link the sender shares. Short links on this host resolve through /s/.
	link := "/s/" + shortCode
	if base := publicBaseURL(c); base != "" {
		link = strings.TrimSuffix(base, "/") + link
	}

	message := services.RenderBaitVariant(category, req.Variant, name, link)

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"campaign_id": campaignUUID.String(),
			"short_link":  "/s/" + shortCode,
			"link":        link,
			"name":        name,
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

// publicBaseURL returns the address a recipient should use.
//
// c.BaseURL() reports what the application sees, and behind nginx that is
// http://127.0.0.1:8081 — a link nobody can open. The forwarded host and protocol are
// what the client actually used, so they are preferred, with a configured site URL as
// the final fallback.
func publicBaseURL(c fiber.Ctx) string {
	if host := strings.TrimSpace(c.Get("X-Forwarded-Host")); host != "" {
		proto := strings.TrimSpace(c.Get("X-Forwarded-Proto"))
		if proto == "" {
			proto = "https"
		}
		return proto + "://" + host
	}
	if host := strings.TrimSpace(c.Host()); host != "" &&
		!strings.HasPrefix(host, "127.0.0.1") && !strings.HasPrefix(host, "localhost") {
		proto := strings.TrimSpace(c.Get("X-Forwarded-Proto"))
		if proto == "" {
			proto = "https"
		}
		return proto + "://" + host
	}
	return ""
}
