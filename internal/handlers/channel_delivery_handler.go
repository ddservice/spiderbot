package handlers

import (
	"encoding/json"
	"spider-bot/internal/database"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// ChannelDeliveryHandler handles channel delivery endpoints
type ChannelDeliveryHandler struct {
	deliveryService *services.ChannelDeliveryService
}

func NewChannelDeliveryHandler(deliveryService *services.ChannelDeliveryService) *ChannelDeliveryHandler {
	return &ChannelDeliveryHandler{deliveryService: deliveryService}
}

// SendZeroClickCampaign sends a zero-click campaign via the specified channel
func (h *ChannelDeliveryHandler) SendZeroClickCampaign(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{"success": false, "error": "Authentication required"})
	}

	var req struct {
		CampaignID  string `json:"campaign_id"`
		Channel     string `json:"channel"`     // line | sms | telegram
		DestType    string `json:"dest_type"`   // friend | phone | telegram_chat
		Destination string `json:"destination"` // LINE user ID / phone / telegram chat ID
		Message     string `json:"message"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	if req.CampaignID == "" || req.Channel == "" || req.Destination == "" {
		return c.JSON(fiber.Map{"success": false, "error": "campaign_id, channel, and destination are required"})
	}

	// Validate channel
	switch req.Channel {
	case "line", "sms", "telegram", "email":
	default:
		return c.JSON(fiber.Map{"success": false, "error": "Invalid channel. Use: line, sms, telegram, email"})
	}

	// Get campaign to find the tracking URL
	var campaign database.ZeroClickCampaign
	err := database.DB.QueryRow(
		"SELECT id, name, channel, message, photo_id, status FROM zero_click_campaigns WHERE id = ?",
		req.CampaignID,
	).Scan(&campaign.ID, &campaign.Name, &campaign.Channel, &campaign.Message, &campaign.PhotoID, &campaign.Status)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Campaign not found"})
	}
	if campaign.Status != "active" {
		return c.JSON(fiber.Map{"success": false, "error": "Campaign is not active"})
	}

	// Use the campaign ID as the tracking URL — TrackPixel expects a real campaign ID
	// so pixel_count increments on the correct row.
	payloadURL := "/zero-click/track/pixel/" + campaign.ID.String()

	// Resolve the photo URL for image delivery (LINE/Telegram)
	imageURL := h.deliveryService.ResolvePhotoURL(req.CampaignID)

	// Send via channel
	if err := h.deliveryService.DeliverToChannel(req.CampaignID, req.Channel, req.Destination, payloadURL, req.Message, imageURL); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Failed to deliver: " + err.Error()})
	}

	// Record delivery event
	if _, err := database.DB.Exec(
		"INSERT INTO zero_click_events (id, campaign_id, ip_address, event_type, created_at) VALUES (?, ?, '', 'delivery', CURRENT_TIMESTAMP)",
		uuid.New().String(), req.CampaignID); err != nil {
		log.Error().Err(err).Str("campaign", req.CampaignID).Msg("Failed to record delivery event")
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Campaign sent successfully via " + req.Channel,
		"data": fiber.Map{
			"campaign_id": req.CampaignID,
			"channel":     req.Channel,
			"destination": req.Destination,
			"payload_url": payloadURL,
		},
	})
}

// GetChannelStats returns delivery stats per channel
func (h *ChannelDeliveryHandler) GetChannelStats(c fiber.Ctx) error {
	stats, err := h.deliveryService.GetChannelStats()
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	// Add queue lengths
	queueLengths := h.deliveryService.GetAllQueuedLengths()

	return c.JSON(fiber.Map{
		"success": true,
		"data":    stats,
		"queue":   queueLengths,
	})
}

// ProcessQueue processes queued deliveries for a specific channel
func (h *ChannelDeliveryHandler) ProcessQueue(c fiber.Ctx) error {
	channel := c.Params("channel")
	switch channel {
	case "line", "sms", "telegram", "email":
	default:
		return c.JSON(fiber.Map{"success": false, "error": "Invalid channel"})
	}

	processed := h.deliveryService.ProcessDeliveryQueue(channel)

	return c.JSON(fiber.Map{
		"success":   true,
		"processed": processed,
		"channel":   channel,
	})
}

// GetQueueStatus returns queue status for all channels
func (h *ChannelDeliveryHandler) GetQueueStatus(c fiber.Ctx) error {
	queueLengths := h.deliveryService.GetAllQueuedLengths()

	return c.JSON(fiber.Map{
		"success": true,
		"data":    queueLengths,
	})
}
