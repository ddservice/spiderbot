package handlers

import (
	"encoding/json"
	"errors"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/rs/zerolog/log"
)

// errLineNotConfigured is returned when LINE credentials are missing.
var errLineNotConfigured = errors.New("LINE integration is not configured (set LINE_CHANNEL_ID, LINE_CHANNEL_SECRET, LINE_ACCESS_TOKEN)")

// LineBotHandler handles LINE Bot webhook and API endpoints
type LineBotHandler struct {
	lineBotService *services.LineBotService
}

func NewLineBotHandler(lineBotService *services.LineBotService) *LineBotHandler {
	return &LineBotHandler{lineBotService: lineBotService}
}

// configured reports whether a LINE service was wired up. Used by the endpoints
// that must refuse to pretend they worked (reply, push), not by the webhook.
func (h *LineBotHandler) configured(c fiber.Ctx) bool {
	if h == nil || h.lineBotService == nil {
		c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"success": false, "error": errLineNotConfigured.Error()})
		return false
	}
	return true
}

// Webhook receives LINE Bot webhook events.
//
// This endpoint always answers 200, including when the channel is not configured
// yet. LINE's console "Verify" button demands exactly that: a non-200 makes the
// URL look broken and blocks setup, which is a chicken-and-egg problem — you
// cannot verify the webhook until the channel is configured, and it is hard to
// confirm the URL is right before that.
//
// An unconfigured server has no channel secret, so it cannot verify a signature;
// it acknowledges and does nothing. Once LINE_CHANNEL_ID and LINE_CHANNEL_SECRET
// are set, signatures are enforced for real.
func (h *LineBotHandler) Webhook(c fiber.Ctx) error {
	if h == nil || h.lineBotService == nil {
		log.Warn().
			Str("ip", middleware.ClientIP(c)).
			Msg("LINE webhook acknowledged but LINE is not configured (set LINE_CHANNEL_ID, LINE_CHANNEL_SECRET, LINE_ACCESS_TOKEN)")
		return c.JSON(fiber.Map{
			"success": false,
			"message": "LINE integration is not configured on this server",
		})
	}

	body := c.Body()
	if len(body) == 0 {
		return c.Status(400).JSON(fiber.Map{"success": false, "error": "Empty body"})
	}

	// Everything below this line trusts the payload, so it must be signed by
	// LINE with the channel secret first.
	signature := c.Get("X-Line-Signature")
	if signature == "" {
		log.Warn().Msg("LINE webhook rejected: missing X-Line-Signature")
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"success": false, "error": "Missing X-Line-Signature header"})
	}
	if !h.lineBotService.VerifySignature(body, signature) {
		log.Warn().Str("ip", middleware.ClientIP(c)).Msg("LINE webhook rejected: invalid signature")
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"success": false, "error": "Invalid LINE webhook signature"})
	}

	payload, err := h.lineBotService.HandleWebhook(body)
	if err != nil {
		log.Error().Err(err).Msg("Failed to handle LINE webhook")
		return c.Status(400).JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	// Log event count
	log.Info().Int("events", len(payload.Events)).Msg("LINE webhook processed")

	return c.JSON(fiber.Map{"success": true, "message": "OK"})
}

// ReplyTextReply replies to a LINE webhook event
func (h *LineBotHandler) ReplyText(c fiber.Ctx) error {
	if !h.configured(c) {
		return nil
	}
	_ = middleware.GetUserID(c)
	var req struct {
		ReplyToken string `json:"reply_token"`
		Text       string `json:"text"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	if req.ReplyToken == "" || req.Text == "" {
		return c.JSON(fiber.Map{"success": false, "error": "reply_token and text are required"})
	}

	err := h.lineBotService.ReplyText(req.ReplyToken, req.Text)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Reply sent"})
}

// PushText sends a push message to a LINE user
func (h *LineBotHandler) PushText(c fiber.Ctx) error {
	if !h.configured(c) {
		return nil
	}
	userID := middleware.GetUserID(c)
	var req struct {
		UserID string `json:"user_id"`
		Text   string `json:"text"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	if req.UserID == "" || req.Text == "" {
		return c.JSON(fiber.Map{"success": false, "error": "user_id and text are required"})
	}

	err := h.lineBotService.SendPushMessage(req.UserID, []services.LineReplyMessage{
		{Type: "text", Text: req.Text},
	})
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	log.Info().Str("user_id", req.UserID).Str("sent_by", userID).Msg("Push message sent")

	return c.JSON(fiber.Map{"success": true, "message": "Push sent"})
}

// GetProfile gets LINE user profile
func (h *LineBotHandler) GetProfile(c fiber.Ctx) error {
	if !h.configured(c) {
		return nil
	}
	lineID := c.Params("line_id")
	if lineID == "" {
		return c.JSON(fiber.Map{"success": false, "error": "line_id is required"})
	}

	profile, err := h.lineBotService.GetProfile(lineID)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    profile,
	})
}

// SendNotification sends a campaign notification via LINE
func (h *LineBotHandler) SendNotification(c fiber.Ctx) error {
	if !h.configured(c) {
		return nil
	}
	var req struct {
		UserID       string `json:"user_id"`
		CampaignName string `json:"campaign_name"`
		IPAddress    string `json:"ip_address"`
		Device       string `json:"device"`
		OS           string `json:"os"`
		Lat          string `json:"lat"`
		Lng          string `json:"lng"`
		Accuracy     string `json:"accuracy"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	// Use the existing notification service pattern
	message := "🎣 HIT: " + req.CampaignName + "\n\n" +
		"📱 อุปกรณ์: " + req.OS + " / " + req.Device + "\n" +
		"🌐 IP: " + req.IPAddress + "\n"

	if req.Lat != "" && req.Lng != "" {
		message += "📍 GPS: " + req.Lat + ", " + req.Lng + " (±" + req.Accuracy + " ม.)\n"
	}
	message += "⏰ เวลา: " + time.Now().Format("2006-01-02 15:04:05")

	err := h.lineBotService.SendPushMessage(req.UserID, []services.LineReplyMessage{
		{Type: "text", Text: message},
	})
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Notification sent"})
}

// SendTemplate sends a template message
func (h *LineBotHandler) SendTemplate(c fiber.Ctx) error {
	if !h.configured(c) {
		return nil
	}
	var req struct {
		UserID       string            `json:"user_id"`
		TemplateName string            `json:"template_name"`
		Text         string            `json:"text"`
		Actions      []services.Action `json:"actions"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	err := h.lineBotService.SendTemplateMessage(req.UserID, req.TemplateName, req.Text, req.Actions)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Template sent"})
}

// Health checks LINE Bot integration
func (h *LineBotHandler) Health(c fiber.Ctx) error {
	if h == nil || h.lineBotService == nil {
		return c.JSON(fiber.Map{
			"success": true,
			"data": fiber.Map{
				"line_configured": false,
				"liff_configured": false,
				"channel_id":      "",
				"message":         errLineNotConfigured.Error(),
			},
		})
	}
	accessToken := h.lineBotService.GetAccessToken()
	liFFID := h.lineBotService.GetLIFFID()

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"line_configured": accessToken != "",
			"liff_configured": liFFID != "",
			"channel_id":      h.lineBotService.GetChannelID(),
		},
	})
}
