package handlers

import (
	"encoding/json"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"

	"github.com/gofiber/fiber/v3"
	"github.com/rs/zerolog/log"
)

// BulkSendHandler handles bulk campaign creation endpoints
type BulkSendHandler struct {
	bulkSendService *services.BulkSendService
}

func NewBulkSendHandler(bulkSendService *services.BulkSendService) *BulkSendHandler {
	return &BulkSendHandler{bulkSendService: bulkSendService}
}

// CreateBulkCampaigns handles POST /api/bulk-send/campaigns
func (h *BulkSendHandler) CreateBulkCampaigns(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "Authentication required",
		})
	}

	var req services.BulkSendRequest
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	result, err := h.bulkSendService.CreateBulkCampaigns(userID, req)
	if err != nil {
		log.Error().Err(err).Str("user_id", userID).Msg("Failed to create bulk campaigns")
		return c.JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    result,
	})
}
