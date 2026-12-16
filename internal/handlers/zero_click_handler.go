package handlers

import (
	"encoding/json"
	"spider-bot/internal/database"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// ZeroClickHandler handles zero-click campaign endpoints
type ZeroClickHandler struct {
	zeroClickService    *services.ZeroClickService
	notificationService *services.NotificationService
}

func NewZeroClickHandler(zeroClickService *services.ZeroClickService, notificationService *services.NotificationService) *ZeroClickHandler {
	return &ZeroClickHandler{zeroClickService: zeroClickService, notificationService: notificationService}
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
		Name              string `json:"name"`
		TargetID          string `json:"target_id"`
		Channel           string `json:"channel"`
		Message           string `json:"message"`
		CardMessage       string `json:"card_message"`
		PhotoID           string `json:"photo_id"`
		LandingCampaignID string `json:"landing_campaign_id"`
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
		req.Message, req.CardMessage, req.PhotoID, req.LandingCampaignID, userID,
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
	} else if h.notificationService != nil {
		h.notificationService.NotifyZeroClickEvent(id, ipAddr, "click")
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

// GetCampaignAudit returns the post-click audit view for one zero-click campaign:
// image reads, taps, and the data records collected on the pinned landing page.
func (h *ZeroClickHandler) GetCampaignAudit(c fiber.Ctx) error {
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

	var name, landingID string
	var pixels, clicks, shares int
	err := database.DB.QueryRow(
		`SELECT z.name, z.pixel_count, z.click_count, z.share_count,
		        COALESCE(CAST(z.landing_campaign_id AS TEXT), '')
		   FROM zero_click_campaigns z
		  WHERE CAST(z.id AS TEXT) = ? AND CAST(z.user_id AS TEXT) = ?`,
		id, userID,
	).Scan(&name, &pixels, &clicks, &shares, &landingID)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": fiber.Map{"code": 404, "message": "Zero-click campaign not found"}})
	}

	landing := fiber.Map{"id": "", "name": "", "short_link": "", "status": ""}
	if strings.TrimSpace(landingID) != "" {
		var landingName, landingShort, landingStatus string
		if err := database.DB.QueryRow(
			`SELECT COALESCE(name, ''), COALESCE(short_link, ''), COALESCE(status, '')
			   FROM campaigns WHERE CAST(id AS TEXT) = ?`,
			landingID,
		).Scan(&landingName, &landingShort, &landingStatus); err == nil {
			landing = fiber.Map{
				"id": landingID, "name": landingName, "short_link": landingShort, "status": landingStatus,
			}
		}
	}

	reads := make([]map[string]interface{}, 0)
	rows, err := database.DB.Query(
		`SELECT CAST(id AS TEXT), COALESCE(CAST(ip_address AS TEXT), ''), COALESCE(user_agent, ''),
		        COALESCE(CAST(device_info AS TEXT), '{}'), COALESCE(CAST(created_at AS TEXT), '')
		   FROM data_records WHERE CAST(zero_campaign_id AS TEXT) = ?
		  ORDER BY created_at DESC LIMIT 20`,
		id,
	)
	if err == nil {
		for rows.Next() {
			var rid, ip, ua, device, createdAt string
			if err := rows.Scan(&rid, &ip, &ua, &device, &createdAt); err == nil {
				reads = append(reads, map[string]interface{}{
					"id": rid, "ip_address": ip, "user_agent": ua,
					"device_info": rawJSONObject(device), "created_at": createdAt, "event_type": "pixel",
				})
			}
		}
		rows.Close()
	}

	clicksList := make([]map[string]interface{}, 0)
	rows, err = database.DB.Query(
		`SELECT CAST(id AS TEXT), COALESCE(CAST(ip_address AS TEXT), ''), COALESCE(user_agent, ''),
		        COALESCE(CAST(device_info AS TEXT), '{}'), COALESCE(CAST(created_at AS TEXT), '')
		   FROM zero_click_events
		  WHERE CAST(campaign_id AS TEXT) = ? AND event_type = 'click'
		  ORDER BY created_at DESC LIMIT 20`,
		id,
	)
	if err == nil {
		for rows.Next() {
			var cid, ip, ua, device, createdAt string
			if err := rows.Scan(&cid, &ip, &ua, &device, &createdAt); err == nil {
				clicksList = append(clicksList, map[string]interface{}{
					"id": cid, "ip_address": ip, "user_agent": ua,
					"device_info": rawJSONObject(device), "created_at": createdAt, "event_type": "click",
				})
			}
		}
		rows.Close()
	}

	verify := make([]map[string]interface{}, 0)
	if strings.TrimSpace(landingID) != "" {
		rows, err = database.DB.Query(
			`SELECT CAST(id AS TEXT), COALESCE(CAST(ip_address AS TEXT), ''),
			        COALESCE(CAST(device_info AS TEXT), '{}'),
			        COALESCE(CAST(gps_data AS TEXT), '{}'),
			        COALESCE(CAST(camera_data AS TEXT), '{}'),
			        COALESCE(form_data, ''), COALESCE(CAST(created_at AS TEXT), '')
			   FROM data_records WHERE CAST(campaign_id AS TEXT) = ?
			  ORDER BY created_at DESC LIMIT 20`,
			landingID,
		)
		if err == nil {
			for rows.Next() {
				var rid, ip, device, gps, camera, form, createdAt string
				if err := rows.Scan(&rid, &ip, &device, &gps, &camera, &form, &createdAt); err == nil {
					verify = append(verify, map[string]interface{}{
						"id": rid, "ip_address": ip,
						"device_info": rawJSONObject(device), "created_at": createdAt,
						"has_gps":    gps != "" && gps != "{}" && gps != "null",
						"has_camera": camera != "" && camera != "{}" && camera != "null",
						"has_form":   strings.TrimSpace(form) != "" && strings.TrimSpace(form) != "{}",
					})
				}
			}
			rows.Close()
		}
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"campaign": fiber.Map{"id": id, "name": name, "pixels": pixels, "clicks": clicks, "shares": shares},
			"landing":  landing,
			"reads":    reads,
			"clicks":   clicksList,
			"verify":   verify,
		},
	})
}

func rawJSONObject(s string) json.RawMessage {
	s = strings.TrimSpace(s)
	if s == "" || !json.Valid([]byte(s)) {
		return json.RawMessage(`{}`)
	}
	return json.RawMessage(s)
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
