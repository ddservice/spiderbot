package handlers

import (
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"

	"github.com/gofiber/fiber/v3"
)

// LineLinkHandler lets an operator attach their LINE account to the panel user
// they are logged in as.
//
// Why this exists: reports are addressed to the campaign owner's line_id. The
// webhook's auto-registration only creates a separate "LINE User" row, so without
// an explicit link the person who configured everything would never receive a
// report. The flow mirrors device pairing: request a code, send it to the bot.
type LineLinkHandler struct {
	link *services.LineLinkService
}

func NewLineLinkHandler(link *services.LineLinkService) *LineLinkHandler {
	return &LineLinkHandler{link: link}
}

// Status reports whether the current user already has a LINE account attached.
func (h *LineLinkHandler) Status(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	lineID := services.LineIDForUser(userID)

	out := fiber.Map{
		"success": true,
		"linked":  lineID != "",
		"line_id": lineID,
		"user_id": userID,
	}

	if code, expires, found := h.link.PendingCode(userID); found {
		out["pending_code"] = code
		out["expires_at"] = expires.UTC().Format("2006-01-02T15:04:05Z")
	}
	return c.JSON(fiber.Map{"success": true, "data": out})
}

// CreateCode issues a fresh linking code for the current user.
func (h *LineLinkHandler) CreateCode(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false, "error": "not signed in",
		})
	}

	code, expires, err := h.link.NewCode(userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false, "error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"code":       code,
			"expires_at": expires.UTC().Format("2006-01-02T15:04:05Z"),
			"ttl_min":    int(h.link.TTL.Minutes()),
			"how":        "ส่งรหัสนี้เข้าแชท OA ใน LINE ภายในเวลาที่กำหนด",
		},
	})
}
