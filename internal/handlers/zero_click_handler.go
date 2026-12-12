package handlers

import (
	"encoding/json"
	"spider-bot/internal/database"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// ZeroClickHandler handles zero-click campaign endpoints
type ZeroClickHandler struct {
	zeroClickService *services.ZeroClickService
}

func NewZeroClickHandler(zeroClickService *services.ZeroClickService) *ZeroClickHandler {
	return &ZeroClickHandler{zeroClickService: zeroClickService}
}

// CreateCampaign handles POST /api/zero-click/campaigns
func (h *ZeroClickHandler) CreateCampaign(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    401,
				"message": "Authentication required",
			},
		})
	}

	var req struct {
		Name        string `json:"name"`
		TargetID    string `json:"target_id"`
		Channel     string `json:"channel"`
		Message     string `json:"message"`
		CardMessage string `json:"card_message"`
		PhotoID     string `json:"photo_id"`
	}

	bodyRaw := c.Request().Body()
	if err := json.Unmarshal(bodyRaw, &req); err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    400,
				"message": "Invalid request body",
				"debug":   string(bodyRaw),
				"len":     len(bodyRaw),
			},
		})
	}

	// A target is an organisational label; the channel is what the campaign sends on.
	// Requiring a target meant a zero-click campaign could not be created without first
	// inventing one.
	if req.Name == "" || req.Channel == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    400,
				"message": "name and channel are required",
			},
		})
	}

	validChannels := map[string]bool{
		"line":     true,
		"sms":      true,
		"telegram": true,
	}
	if !validChannels[req.Channel] {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    400,
				"message": "Channel must be: line, sms, or telegram",
			},
		})
	}

	campaign, err := h.zeroClickService.CreateZeroClickCampaign(
		req.Name, req.TargetID, req.Channel,
		req.Message, req.CardMessage, req.PhotoID, userID,
	)
	if err != nil {
		log.Error().Err(err).Str("user_id", userID).Str("name", req.Name).Str("photo_id", req.PhotoID).Msg("Failed to create zero-click campaign")
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    500,
				"message": err.Error(),
			},
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    campaign,
		"message": "Zero-click campaign created successfully",
	})
}

// ListCampaigns handles GET /api/zero-click/campaigns
func (h *ZeroClickHandler) ListCampaigns(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    401,
				"message": "Authentication required",
			},
		})
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "20"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	status := c.Query("status", "")
	channel := c.Query("channel", "")

	campaigns := make([]database.ZeroClickCampaign, 0)
	var total int
	var err error

	if status != "" || channel != "" {
		campaigns, total, err = h.zeroClickService.ListCampaignsWithFilters(userID, status, channel, page, perPage)
	} else {
		campaigns, total, err = h.zeroClickService.ListZeroClickCampaigns(userID, page, perPage)
	}

	if err != nil {
		log.Error().Err(err).Str("user_id", userID).Msg("Failed to list zero-click campaigns")
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    500,
				"message": "Failed to list campaigns",
			},
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    campaigns,
		"meta": fiber.Map{
			"page":        page,
			"per_page":    perPage,
			"total":       total,
			"total_pages": (total + perPage - 1) / perPage,
		},
	})
}

// GetCampaign handles GET /api/zero-click/campaigns/:id
func (h *ZeroClickHandler) GetCampaign(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    401,
				"message": "Authentication required",
			},
		})
	}

	id := c.Params("id")
	if _, err := uuid.Parse(id); err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    400,
				"message": "Invalid campaign ID",
			},
		})
	}

	campaign, err := h.zeroClickService.GetZeroClickCampaign(id)
	if err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    404,
				"message": "Campaign not found",
			},
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    campaign,
	})
}

// UpdateCampaign handles PUT /api/zero-click/campaigns/:id
func (h *ZeroClickHandler) UpdateCampaign(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    401,
				"message": "Authentication required",
			},
		})
	}

	id := c.Params("id")
	if _, err := uuid.Parse(id); err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    400,
				"message": "Invalid campaign ID",
			},
		})
	}

	var req struct {
		Name   string `json:"name"`
		Status string `json:"status"`
	}

	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    400,
				"message": "Invalid request body",
			},
		})
	}

	if req.Status != "" {
		validStatuses := map[string]bool{
			"active": true, "paused": true, "expired": true, "deleted": true,
		}
		if !validStatuses[req.Status] {
			return c.JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    400,
					"message": "Status must be: active, paused, expired, or deleted",
				},
			})
		}
	}

	err := h.zeroClickService.UpdateZeroClickCampaign(id, req.Name, req.Status)
	if err != nil {
		log.Error().Err(err).Str("campaign_id", id).Str("user_id", userID).Msg("Failed to update campaign")
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    500,
				"message": "Failed to update campaign",
			},
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Campaign updated successfully",
	})
}

// DeleteCampaign handles DELETE /api/zero-click/campaigns/:id
func (h *ZeroClickHandler) DeleteCampaign(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    401,
				"message": "Authentication required",
			},
		})
	}

	id := c.Params("id")
	if _, err := uuid.Parse(id); err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    400,
				"message": "Invalid campaign ID",
			},
		})
	}

	err := h.zeroClickService.DeleteZeroClickCampaign(id)
	if err != nil {
		log.Error().Err(err).Str("campaign_id", id).Str("user_id", userID).Msg("Failed to delete campaign")
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    500,
				"message": "Failed to delete campaign",
			},
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Campaign deleted successfully",
	})
}

// GenerateShareLink handles POST /api/zero-click/campaigns/:id/share
func (h *ZeroClickHandler) GenerateShareLink(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    401,
				"message": "Authentication required",
			},
		})
	}

	id := c.Params("id")
	if _, err := uuid.Parse(id); err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    400,
				"message": "Invalid campaign ID",
			},
		})
	}

	shortCode, err := h.zeroClickService.GenerateShareLink(id)
	if err != nil {
		log.Error().Err(err).Str("campaign_id", id).Str("user_id", userID).Msg("Failed to generate share link")
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    500,
				"message": "Failed to generate share link",
			},
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"short_code": shortCode,
			"share_url":  "/z/" + shortCode,
		},
		"message": "Share link generated successfully",
	})
}

// TrackPixel handles GET /zero-click/track/pixel/:id (public tracking endpoint)
func (h *ZeroClickHandler) TrackPixel(c fiber.Ctx) error {
	id := c.Params("id")
	ipAddr := middleware.ClientIP(c)
	_ = ipAddr

	query := c.Request().URI().QueryArgs()
	data := make(map[string]interface{})
	if ua := query.Peek("ua"); len(ua) > 0 {
		data["user_agent"] = string(ua)
	}
	if di := query.Peek("device"); len(di) > 0 {
		data["device_info"] = string(di)
	}
	if loc := query.Peek("loc"); len(loc) > 0 {
		data["location"] = string(loc)
	}

	err := h.zeroClickService.TrackPixel(id, ipAddr, data)
	if err != nil {
		log.Error().Err(err).Str("campaign_id", id).Msg("Failed to track pixel")
	}

	return c.Type("gif").Send([]byte{
		0x47, 0x49, 0x46, 0x38, 0x39, 0x61, 0x01, 0x00,
		0x01, 0x00, 0x80, 0x00, 0x00, 0xff, 0xff, 0xff,
		0x00, 0x00, 0x00, 0x21, 0xf9, 0x04, 0x01, 0x00,
		0x00, 0x00, 0x00, 0x2c, 0x00, 0x00, 0x00, 0x00,
		0x01, 0x00, 0x01, 0x00, 0x00, 0x02, 0x02, 0x44,
		0x01, 0x00, 0x3b,
	})
}

// TrackClick handles GET /zero-click/track/click/:id (public tracking endpoint)
func (h *ZeroClickHandler) TrackClick(c fiber.Ctx) error {
	id := c.Params("id")
	ipAddr := middleware.ClientIP(c)
	_ = ipAddr

	err := h.zeroClickService.TrackClick(id, ipAddr)
	if err != nil {
		log.Error().Err(err).Str("campaign_id", id).Msg("Failed to track click")
	}

	redirectURL := c.Query("redirect", "")
	if redirectURL != "" {
		_ = c.Redirect().Status(302).To(redirectURL)
		return nil
	}

	return c.Type("gif").Send([]byte{
		0x47, 0x49, 0x46, 0x38, 0x39, 0x61, 0x01, 0x00,
		0x01, 0x00, 0x80, 0x00, 0x00, 0xff, 0xff, 0xff,
		0x00, 0x00, 0x00, 0x21, 0xf9, 0x04, 0x01, 0x00,
		0x00, 0x00, 0x00, 0x2c, 0x00, 0x00, 0x00, 0x00,
		0x01, 0x00, 0x01, 0x00, 0x00, 0x02, 0x02, 0x44,
		0x01, 0x00, 0x3b,
	})
}

// TrackShare handles GET /zero-click/track/share/:id (public tracking endpoint)
func (h *ZeroClickHandler) TrackShare(c fiber.Ctx) error {
	id := c.Params("id")

	err := h.zeroClickService.TrackShare(id)
	if err != nil {
		log.Error().Err(err).Str("campaign_id", id).Msg("Failed to track share")
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Share tracked",
	})
}

// GetCampaignStats handles GET /api/zero-click/campaigns/:id/stats
func (h *ZeroClickHandler) GetCampaignStats(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    401,
				"message": "Authentication required",
			},
		})
	}

	id := c.Params("id")
	if _, err := uuid.Parse(id); err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    400,
				"message": "Invalid campaign ID",
			},
		})
	}

	stats, err := h.zeroClickService.GetCampaignStats(id)
	if err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    404,
				"message": "Campaign not found or no stats available",
			},
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    stats,
	})
}

// GetCampaignAnalytics handles GET /api/zero-click/campaigns/:id/analytics
func (h *ZeroClickHandler) GetCampaignAnalytics(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    401,
				"message": "Authentication required",
			},
		})
	}

	id := c.Params("id")
	if _, err := uuid.Parse(id); err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    400,
				"message": "Invalid campaign ID",
			},
		})
	}

	events, err := h.zeroClickService.GetCampaignAnalytics(id)
	if err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    404,
				"message": "Campaign not found or no events available",
			},
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    events,
		"count":   len(events),
	})
}

// ListRecentEvents handles GET /api/zero-click/events/recent
func (h *ZeroClickHandler) ListRecentEvents(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    401,
				"message": "Authentication required",
			},
		})
	}

	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	if limit < 1 || limit > 100 {
		limit = 50
	}

	events, err := h.zeroClickService.ListRecentEvents(limit)
	if err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    500,
				"message": "Failed to retrieve recent events",
			},
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    events,
		"count":   len(events),
	})
}

// CrossChannelComparison handles GET /api/zero-click/comparison
func (h *ZeroClickHandler) CrossChannelComparison(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    401,
				"message": "Authentication required",
			},
		})
	}

	channelStats, err := h.zeroClickService.GetCampaignsByChannel()
	if err != nil {
		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    500,
				"message": "Failed to get channel statistics",
			},
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    channelStats,
		"message": "Channel comparison retrieved successfully",
	})
}
