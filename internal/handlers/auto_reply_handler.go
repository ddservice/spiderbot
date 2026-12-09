package handlers

import (
	"encoding/json"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"

	"github.com/gofiber/fiber/v3"
	"github.com/rs/zerolog/log"
)

// AutoReplyHandler handles auto-reply rule endpoints
type AutoReplyHandler struct {
	autoReplyService *services.AutoReplyService
}

func NewAutoReplyHandler(autoReplyService *services.AutoReplyService) *AutoReplyHandler {
	return &AutoReplyHandler{autoReplyService: autoReplyService}
}

// CreateAutoReplyRule handles POST /api/auto-reply/rules
func (h *AutoReplyHandler) CreateAutoReplyRule(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "Authentication required",
		})
	}

	var req services.AutoReplyRuleRequest
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	if req.Name == "" || req.MessageTh == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "name and message_th are required",
		})
	}

	rule, err := h.autoReplyService.CreateAutoReplyRule(userID, req)
	if err != nil {
		log.Error().Err(err).Str("user_id", userID).Msg("Failed to create auto-reply rule")
		return c.JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    rule,
	})
}

// ListAutoReplyRules handles GET /api/auto-reply/rules
func (h *AutoReplyHandler) ListAutoReplyRules(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "Authentication required",
		})
	}

	rules, err := h.autoReplyService.ListAutoReplyRules(userID)
	if err != nil {
		log.Error().Err(err).Str("user_id", userID).Msg("Failed to list auto-reply rules")
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "Failed to list auto-reply rules",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    rules,
	})
}

// GetAutoReplyRule handles GET /api/auto-reply/rules/:id
func (h *AutoReplyHandler) GetAutoReplyRule(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "Authentication required",
		})
	}

	ruleID := c.Params("id")
	rule, err := h.autoReplyService.GetAutoReplyRule(ruleID, userID)
	if err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "Rule not found",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    rule,
	})
}

// UpdateAutoReplyRule handles PUT /api/auto-reply/rules/:id
func (h *AutoReplyHandler) UpdateAutoReplyRule(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "Authentication required",
		})
	}

	ruleID := c.Params("id")
	var req struct {
		Name         string `json:"name"`
		TriggerEvent string `json:"trigger_event"`
		DelaySeconds int    `json:"delay_seconds"`
		MessageTh    string `json:"message_th"`
		MessageEn    string `json:"message_en"`
		Enabled      bool   `json:"enabled"`
	}

	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	err := h.autoReplyService.UpdateAutoReplyRule(ruleID, userID, req.Name, req.TriggerEvent, req.MessageTh, req.MessageEn, req.DelaySeconds, req.Enabled)
	if err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Auto-reply rule updated",
	})
}

// DeleteAutoReplyRule handles DELETE /api/auto-reply/rules/:id
func (h *AutoReplyHandler) DeleteAutoReplyRule(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "Authentication required",
		})
	}

	ruleID := c.Params("id")
	err := h.autoReplyService.DeleteAutoReplyRule(ruleID, userID)
	if err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Auto-reply rule deleted",
	})
}

// ToggleAutoReplyRule handles POST /api/auto-reply/rules/:id/toggle
func (h *AutoReplyHandler) ToggleAutoReplyRule(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "Authentication required",
		})
	}

	ruleID := c.Params("id")
	var req struct {
		Enabled bool `json:"enabled"`
	}

	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	err := h.autoReplyService.ToggleAutoReplyRule(ruleID, userID, req.Enabled)
	if err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Auto-reply rule toggled",
	})
}

// ProcessTrigger handles POST /api/auto-reply/trigger
func (h *AutoReplyHandler) ProcessTrigger(c fiber.Ctx) error {
	var req struct {
		CampaignID string `json:"campaign_id"`
		Trigger    string `json:"trigger"`
	}

	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	if req.CampaignID == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "campaign_id is required",
		})
	}

	if req.Trigger == "" {
		req.Trigger = "hit"
	}

	err := h.autoReplyService.ProcessTrigger(req.CampaignID, req.Trigger)
	if err != nil {
		log.Error().Err(err).Str("campaign_id", req.CampaignID).Msg("Failed to process auto-reply trigger")
		return c.JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Auto-reply triggers processed",
	})
}
