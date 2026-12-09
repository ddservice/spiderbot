package handlers

import (
	"encoding/json"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/rs/zerolog/log"
)

// WebhookHandler handles webhook CRUD and trigger endpoints
type WebhookHandler struct {
	webhookService *services.WebhookService
}

func NewWebhookHandler(webhookService *services.WebhookService) *WebhookHandler {
	return &WebhookHandler{webhookService: webhookService}
}

func (h *WebhookHandler) ShowWebhooks(c fiber.Ctx) error {
	return c.SendFile("templates/pages/admin/webhooks.html")
}

// ListWebhooksAPI returns all webhooks for current user (API endpoint)
func (h *WebhookHandler) ListWebhooksAPI(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	webhooks, err := h.webhookService.ListWebhooks(userID)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	result := make([]fiber.Map, 0)
	for _, w := range webhooks {
		result = append(result, fiber.Map{
			"id":               w.ID.String(),
			"name":             w.Name,
			"url":              w.URL,
			"events":           w.Events,
			"enabled":          w.Enabled,
			"secret":           w.Secret,
			"failed_attempts":  w.FailedAttempts,
			"last_triggered":   w.LastTriggered,
			"last_status_code": w.LastStatusCode,
			"created_at":       w.CreatedAt,
			"updated_at":       w.UpdatedAt,
		})
	}

	return c.JSON(fiber.Map{"success": true, "data": result})
}

// ListWebhooks returns all webhooks for current user
func (h *WebhookHandler) ListWebhooks(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	log.Info().Str("user_id", userID).Str("path", string(c.Request().URI().Path())).Msg("ListWebhooks called")
	webhooks, err := h.webhookService.ListWebhooks(userID)
	if err != nil {
		log.Error().Err(err).Str("user_id", userID).Msg("ListWebhooks service error")
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	log.Info().Int("count", len(webhooks)).Str("user_id", userID).Msg("ListWebhooks result")

	result := make([]fiber.Map, 0)
	for _, w := range webhooks {
		result = append(result, fiber.Map{
			"id":               w.ID.String(),
			"name":             w.Name,
			"url":              w.URL,
			"events":           w.Events,
			"enabled":          w.Enabled,
			"secret":           w.Secret,
			"failed_attempts":  w.FailedAttempts,
			"last_triggered":   w.LastTriggered,
			"last_status_code": w.LastStatusCode,
			"created_at":       w.CreatedAt,
			"updated_at":       w.UpdatedAt,
		})
	}

	return c.JSON(fiber.Map{"success": true, "data": result})
}

// CreateWebhook creates a new webhook
func (h *WebhookHandler) CreateWebhook(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	var req struct {
		Name   string `json:"name"`
		URL    string `json:"url"`
		Events string `json:"events"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	w, err := h.webhookService.CreateWebhook(userID, req.Name, req.URL, req.Events)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"id": w.ID.String(), "secret": w.Secret}})
}

// UpdateWebhook updates an existing webhook
func (h *WebhookHandler) UpdateWebhook(c fiber.Ctx) error {
	webhookID := c.Params("id")
	var req struct {
		Name    string `json:"name"`
		URL     string `json:"url"`
		Events  string `json:"events"`
		Enabled *bool  `json:"enabled"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	w, err := h.webhookService.UpdateWebhook(webhookID, req.Name, req.URL, req.Events, req.Enabled)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{
		"id": w.ID.String(), "name": w.Name, "url": w.URL,
		"events": w.Events, "enabled": w.Enabled,
	}})
}

// DeleteWebhook deletes a webhook
func (h *WebhookHandler) DeleteWebhook(c fiber.Ctx) error {
	webhookID := c.Params("id")
	err := h.webhookService.DeleteWebhook(webhookID)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Webhook deleted"})
}

// TriggerWebhook tests a webhook by sending a sample event
func (h *WebhookHandler) TriggerWebhook(c fiber.Ctx) error {
	webhookID := c.Params("id")
	eventType := c.FormValue("event_type", "hit")
	data := make(map[string]interface{})
	if err := json.Unmarshal(c.Request().Body(), &data); err != nil {
		data = map[string]interface{}{
			"type":        eventType,
			"campaign_id": "test-campaign",
			"ip_address":  "127.0.0.1",
			"timestamp":   time.Now().Unix(),
			"device":      fiber.Map{"browser": "Chrome", "os": "Android"},
		}
	}

	err := h.webhookService.TriggerWebhook(webhookID, eventType, data)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Webhook triggered successfully"})
}

// TriggerWebhookByName sends to webhooks matching a campaign event
func (h *WebhookHandler) TriggerCampaignWebhook(c fiber.Ctx) error {
	var req struct {
		CampaignID string                 `json:"campaign_id"`
		EventType  string                 `json:"event_type"`
		Data       map[string]interface{} `json:"data"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		if req.CampaignID == "" {
			req.CampaignID = "unknown"
		}
		if req.EventType == "" {
			req.EventType = "hit"
		}
		if req.Data == nil {
			req.Data = make(map[string]interface{})
		}
	}

	err := h.webhookService.TriggerCampaignWebhookAPI(req.EventType, req.Data)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Webhooks triggered"})
}
