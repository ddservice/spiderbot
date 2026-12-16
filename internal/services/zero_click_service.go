package services

import (
	"context"
	"fmt"
	"spider-bot/internal/database"
	"spider-bot/internal/utils"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// ZeroClickService handles zero-click campaign operations
type ZeroClickService struct {
	ctx context.Context
}

func NewZeroClickService() *ZeroClickService {
	return &ZeroClickService{ctx: context.Background()}
}

// CreateZeroClickCampaign creates a new zero-click campaign and returns the campaign
func (s *ZeroClickService) CreateZeroClickCampaign(name, targetID, channel, message, cardMessage, photoID, landingCampaignID, userID string) (*database.ZeroClickCampaign, error) {
	// A target is optional here too — the channel and the photo are what a zero-click
	// campaign is made of. MustParse on an empty string panicked, and uuid.Nil fails the
	// foreign key to targets(id).
	targetUUID := uuid.Nil
	if strings.TrimSpace(targetID) != "" {
		parsed, err := uuid.Parse(targetID)
		if err != nil {
			return nil, fmt.Errorf("target id is not a valid id: %s", targetID)
		}
		targetUUID = parsed
	}

	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("signed-in user is not identified")
	}

	campaignUUID := uuid.New()
	campaign := &database.ZeroClickCampaign{
		ID:        campaignUUID,
		Name:      name,
		TargetID:  targetUUID,
		Channel:   channel,
		UserID:    userUUID,
		Status:    "active",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if message != "" {
		campaign.Message = &message
	}
	if cardMessage != "" {
		campaign.CardMessage = &cardMessage
	}
	if photoID != "" {
		pid := uuid.MustParse(photoID)
		campaign.PhotoID = &pid
	}
	if strings.TrimSpace(landingCampaignID) != "" {
		lid, err := uuid.Parse(landingCampaignID)
		if err != nil {
			return nil, fmt.Errorf("landing campaign id is not valid: %s", landingCampaignID)
		}
		campaign.LandingCampaignID = &lid
	}

	// photoID is optional: nil keeps the column NULL.
	var photoArg interface{}
	if photoID != "" {
		photoArg = uuid.MustParse(photoID).String()
	}
	var landingArg interface{}
	if campaign.LandingCampaignID != nil {
		landingArg = campaign.LandingCampaignID.String()
	}

	query := `INSERT INTO zero_click_campaigns
		(id, name, target_id, channel, message, card_message, photo_id, landing_campaign_id, user_id, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'active', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`

	_, err = database.DB.Exec(query,
		campaignUUID.String(), name, nullableUUID(targetUUID), channel,
		message, cardMessage, photoArg, landingArg, userUUID.String())
	if err != nil {
		log.Error().Err(err).Msg("Failed to create zero-click campaign")
		return nil, err
	}

	return campaign, nil
}

// ListZeroClickCampaigns returns paginated campaigns for user
func (s *ZeroClickService) ListZeroClickCampaigns(userID string, page, perPage int) ([]database.ZeroClickCampaign, int, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}
	offset := (page - 1) * perPage

	campaigns := make([]database.ZeroClickCampaign, 0)
	rows, err := database.DB.Query(
		"SELECT CAST(id AS TEXT), name, CAST(target_id AS TEXT), channel, COALESCE(message, ''), COALESCE(card_message, ''), COALESCE(CAST(photo_id AS TEXT), ''), status, "+
			"COALESCE(short_link, ''), "+
			"COALESCE(CAST(scheduled_at AS TEXT), ''), COALESCE(CAST(expires_at AS TEXT), ''), click_count, share_count, pixel_count, "+
			"CAST(user_id AS TEXT), created_at, updated_at "+
			"FROM zero_click_campaigns WHERE user_id = ? AND status <> 'deleted' "+
			"ORDER BY created_at DESC LIMIT ? OFFSET ?",
		userID, perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		var idStr, nameStr, targetIDStr, channel, status, userIDStr, createdAtStr, updatedAtStr string
		var msg, cardMsg, scheduledStr, expiresStr *string
		var shortLinkStr string
		var clickCount, shareCount, pixelCount int
		var photoIDStr string

		if err := rows.Scan(&idStr, &nameStr, &targetIDStr, &channel,
			&msg, &cardMsg, &photoIDStr, &status, &shortLinkStr,
			&scheduledStr, &expiresStr,
			&clickCount, &shareCount, &pixelCount,
			&userIDStr, &createdAtStr, &updatedAtStr); err != nil {
			continue
		}
		var c database.ZeroClickCampaign
		if uid, e := uuid.Parse(idStr); e == nil {
			c.ID = uid
		}
		c.Name = nameStr
		if uid, e := uuid.Parse(targetIDStr); e == nil {
			c.TargetID = uid
		}
		c.Channel = channel
		c.Message = msg
		c.CardMessage = cardMsg
		if pid, e := uuid.Parse(photoIDStr); e == nil {
			c.PhotoID = &pid
		}
		c.Status = status
		c.ClickCount = clickCount
		c.ShareCount = shareCount
		c.PixelCount = pixelCount
		if uid, e := uuid.Parse(userIDStr); e == nil {
			c.UserID = uid
		}
		if scheduledStr != nil {
			if t, e := time.Parse(time.RFC3339, *scheduledStr); e == nil {
				c.ScheduledAt = &t
			} else if t2, e2 := time.Parse("2006-01-02 15:04:05", *scheduledStr); e2 == nil {
				c.ScheduledAt = &t2
			}
		}
		if expiresStr != nil {
			if t, e := time.Parse(time.RFC3339, *expiresStr); e == nil {
				c.ExpiresAt = &t
			} else if t2, e2 := time.Parse("2006-01-02 15:04:05", *expiresStr); e2 == nil {
				c.ExpiresAt = &t2
			}
		}
		if t, e := time.Parse(time.RFC3339, createdAtStr); e == nil {
			c.CreatedAt = t
		} else if t2, e2 := time.Parse("2006-01-02 15:04:05", createdAtStr); e2 == nil {
			c.CreatedAt = t2
		}
		if t, e := time.Parse(time.RFC3339, updatedAtStr); e == nil {
			c.UpdatedAt = t
		} else if t2, e2 := time.Parse("2006-01-02 15:04:05", updatedAtStr); e2 == nil {
			c.UpdatedAt = t2
		}
		if shortLinkStr != "" {
			c.ShortLink = &shortLinkStr
		}
		campaigns = append(campaigns, c)
	}

	var total int
	err = database.DB.QueryRow(
		"SELECT COUNT(*) FROM zero_click_campaigns WHERE user_id = ? AND status <> 'deleted'", userID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	return campaigns, total, nil
}

// GetZeroClickCampaign returns a single campaign by ID
func (s *ZeroClickService) GetZeroClickCampaign(id string) (*database.ZeroClickCampaign, error) {
	var idStr, nameStr, targetIDStr, channel, status, userIDStr, createdAtStr, updatedAtStr string
	var msg, cardMsg, scheduledStr, expiresStr *string
	var clickCount, shareCount, pixelCount int
	var photoIDStr string
	err := database.DB.QueryRow(
		"SELECT id, name, target_id, channel, message, card_message, COALESCE(CAST(photo_id AS TEXT), ''), status, "+
			"COALESCE(CAST(scheduled_at AS TEXT), ''), COALESCE(CAST(expires_at AS TEXT), ''), "+
			"click_count, share_count, pixel_count, "+
			"COALESCE(CAST(user_id AS TEXT), ''), COALESCE(CAST(created_at AS TEXT), ''), COALESCE(CAST(updated_at AS TEXT), '') "+
			"FROM zero_click_campaigns WHERE id = ?", id).Scan(
		&idStr, &nameStr, &targetIDStr, &channel,
		&msg, &cardMsg, &photoIDStr, &status,
		&scheduledStr, &expiresStr,
		&clickCount, &shareCount, &pixelCount,
		&userIDStr, &createdAtStr, &updatedAtStr,
	)
	if err != nil {
		return nil, err
	}
	var c database.ZeroClickCampaign
	if uid, e := uuid.Parse(idStr); e == nil {
		c.ID = uid
	}
	c.Name = nameStr
	if uid, e := uuid.Parse(targetIDStr); e == nil {
		c.TargetID = uid
	}
	c.Channel = channel
	c.Message = msg
	c.CardMessage = cardMsg
	if pid, e := uuid.Parse(photoIDStr); e == nil {
		c.PhotoID = &pid
	}
	c.Status = status
	c.ClickCount = clickCount
	c.ShareCount = shareCount
	c.PixelCount = pixelCount
	if uid, e := uuid.Parse(userIDStr); e == nil {
		c.UserID = uid
	}
	if scheduledStr != nil {
		if t, e := time.Parse(time.RFC3339, *scheduledStr); e == nil {
			c.ScheduledAt = &t
		} else if t2, e2 := time.Parse("2006-01-02 15:04:05", *scheduledStr); e2 == nil {
			c.ScheduledAt = &t2
		}
	}
	if expiresStr != nil {
		if t, e := time.Parse(time.RFC3339, *expiresStr); e == nil {
			c.ExpiresAt = &t
		} else if t2, e2 := time.Parse("2006-01-02 15:04:05", *expiresStr); e2 == nil {
			c.ExpiresAt = &t2
		}
	}
	if t, e := time.Parse(time.RFC3339, createdAtStr); e == nil {
		c.CreatedAt = t
	} else if t2, e2 := time.Parse("2006-01-02 15:04:05", createdAtStr); e2 == nil {
		c.CreatedAt = t2
	}
	if t, e := time.Parse(time.RFC3339, updatedAtStr); e == nil {
		c.UpdatedAt = t
	} else if t2, e2 := time.Parse("2006-01-02 15:04:05", updatedAtStr); e2 == nil {
		c.UpdatedAt = t2
	}
	return &c, nil
}

// UpdateZeroClickCampaign updates campaign fields
func (s *ZeroClickService) UpdateZeroClickCampaign(id, name, status string) error {
	_, err := database.DB.Exec(
		"UPDATE zero_click_campaigns SET name = ?, status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		name, status, id)
	return err
}

// DeleteZeroClickCampaign soft deletes campaign (sets status to 'deleted')
func (s *ZeroClickService) DeleteZeroClickCampaign(id string) error {
	_, err := database.DB.Exec(
		"UPDATE zero_click_campaigns SET status = 'deleted', updated_at = CURRENT_TIMESTAMP WHERE id = ?", id)
	return err
}

// GenerateShareLink creates a short shareable link for a campaign
func (s *ZeroClickService) GenerateShareLink(id string) (string, error) {
	shortCode := generateShortCode()
	_, err := database.DB.Exec(
		"UPDATE zero_click_campaigns SET short_link = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		"/z/"+shortCode, id)
	if err != nil {
		return "", err
	}
	return shortCode, nil
}

// TrackPixel records a pixel read event (image loaded)
func (s *ZeroClickService) TrackPixel(campaignID, ipAddr string, data map[string]interface{}) error {
	deviceInfo := "{}"
	if di, ok := data["device_info"]; ok {
		if s, ok := di.(string); ok {
			deviceInfo = s
		}
	}
	location := "{}"
	if l, ok := data["location"]; ok {
		if ls, ok := l.(string); ok {
			location = ls
		}
	}
	userAgent := ""
	if ua, ok := data["user_agent"]; ok {
		if u, ok := ua.(string); ok {
			userAgent = u
		}
	}

	eventID := uuid.New()

	// Record event in zero_click_events
	_, err := database.DB.Exec(
		"INSERT INTO zero_click_events (id, campaign_id, ip_address, user_agent, device_info, location, event_type, created_at) "+
			"VALUES (?, ?, ?, ?, ?, ?, 'pixel', CURRENT_TIMESTAMP)",
		eventID.String(), utils.NullIfEmpty(campaignID), ipAddr, userAgent, deviceInfo, location)
	if err != nil {
		log.Error().Err(err).Str("campaign_id", campaignID).Msg("Failed to record zero-click pixel event")
		// Store in Redis as fallback
		key := fmt.Sprintf("zero_click:pending:%s", campaignID)
		if database.Redis != nil {
			database.Redis.HSet(s.ctx, key, map[string]interface{}{
				"campaign_id": campaignID,
				"ip_address":  ipAddr,
				"data":        data,
				"timestamp":   time.Now().Unix(),
				"event_type":  "pixel",
			})
		}
		return err
	}

	// Increment pixel count
	_, err = database.DB.Exec(
		"UPDATE zero_click_campaigns SET pixel_count = pixel_count + 1, updated_at = CURRENT_TIMESTAMP WHERE id = ?", campaignID)
	if err != nil {
		log.Error().Err(err).Str("campaign_id", campaignID).Msg("Failed to increment pixel count")
	}

	log.Info().Str("campaign_id", campaignID).Str("ip", ipAddr).Msg("Pixel tracked")
	return nil
}

// TrackClick records a click event (image/link tapped)
func (s *ZeroClickService) TrackClick(campaignID, ipAddr string) error {
	_, err := database.DB.Exec(
		"INSERT INTO zero_click_events (id, campaign_id, ip_address, event_type, created_at) VALUES (?, ?, ?, 'click', CURRENT_TIMESTAMP)",
		uuid.New().String(), utils.NullIfEmpty(campaignID), ipAddr)
	if err != nil {
		return err
	}

	_, err = database.DB.Exec(
		"UPDATE zero_click_campaigns SET click_count = click_count + 1, updated_at = CURRENT_TIMESTAMP WHERE id = ?", campaignID)
	return err
}

// TrackShare records a share event
func (s *ZeroClickService) TrackShare(campaignID string) error {
	_, err := database.DB.Exec(
		"UPDATE zero_click_campaigns SET share_count = share_count + 1, updated_at = CURRENT_TIMESTAMP WHERE id = ?", campaignID)
	return err
}

// GetCampaignStats returns aggregated stats for a campaign
func (s *ZeroClickService) GetCampaignStats(campaignID string) (map[string]interface{}, error) {
	stats := make(map[string]interface{})
	var pixelCount, clickCount, shareCount int

	err := database.DB.QueryRow(
		"SELECT pixel_count, click_count, share_count FROM zero_click_campaigns WHERE id = ?", campaignID).Scan(
		&pixelCount, &clickCount, &shareCount)
	if err != nil {
		return nil, err
	}

	stats["pixels"] = pixelCount
	stats["clicks"] = clickCount
	stats["shares"] = shareCount
	if pixelCount > 0 {
		stats["conversion_rate"] = float64(clickCount) / float64(pixelCount)
	} else {
		stats["conversion_rate"] = 0.0
	}

	return stats, nil
}

// GetCampaignAnalytics returns detailed analytics for a campaign
func (s *ZeroClickService) GetCampaignAnalytics(campaignID string) ([]map[string]interface{}, error) {
	rows, err := database.DB.Query(
		"SELECT id, campaign_id, ip_address, user_agent, device_info, location, event_type, created_at "+
			"FROM zero_click_events WHERE campaign_id = ? "+
			"ORDER BY created_at DESC", campaignID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := make([]map[string]interface{}, 0)
	for rows.Next() {
		var (
			id, campaignIDStr, eventType, ipAddr string
			userAgent                            *string
			deviceInfo, location                 *string
			createdAt                            time.Time
		)
		if err := rows.Scan(&id, &campaignIDStr, &ipAddr, &userAgent, &deviceInfo, &location, &eventType, &createdAt); err != nil {
			continue
		}

		result := map[string]interface{}{
			"id":          id,
			"campaign_id": campaignIDStr,
			"ip_address":  ipAddr,
			"event_type":  eventType,
			"created_at":  createdAt.Unix(),
		}
		if userAgent != nil {
			result["user_agent"] = *userAgent
		}
		if deviceInfo != nil {
			result["device_info"] = *deviceInfo
		}
		if location != nil {
			result["location"] = *location
		}

		results = append(results, result)
	}

	return results, nil
}

// ListCampaignsWithFilters returns campaigns filtered by status and channel
func (s *ZeroClickService) ListCampaignsWithFilters(userID string, status, channel string, page, perPage int) ([]database.ZeroClickCampaign, int, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}
	offset := (page - 1) * perPage

	var filters []string
	args := []interface{}{userID}
	filters = append(filters, "user_id = ?", "status <> 'deleted'")
	if status != "" {
		filters = append(filters, "status = ?")
		args = append(args, status)
	}
	if channel != "" {
		filters = append(filters, "channel = ?")
		args = append(args, channel)
	}

	whereClause := strings.Join(filters, " AND ")

	campaigns := make([]database.ZeroClickCampaign, 0)
	rows, err := database.DB.Query(
		"SELECT id, name, target_id, channel, message, card_message, photo_id, status, "+
			"COALESCE(short_link, ''), scheduled_at, expires_at, click_count, share_count, pixel_count, "+
			"user_id, created_at, updated_at "+
			"FROM zero_click_campaigns WHERE "+whereClause+" "+
			"ORDER BY created_at DESC LIMIT ? OFFSET ?",
		append(args, perPage, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		var idStr, nameStr, targetIDStr, channel, status, userIDStr, createdAtStr, updatedAtStr string
		var msg, cardMsg, scheduledStr, expiresStr *string
		var shortLinkStr string
		var clickCount, shareCount, pixelCount int
		var photoIDStr string
		if err := rows.Scan(&idStr, &nameStr, &targetIDStr, &channel,
			&msg, &cardMsg, &photoIDStr, &status, &shortLinkStr,
			&scheduledStr, &expiresStr,
			&clickCount, &shareCount, &pixelCount,
			&userIDStr, &createdAtStr, &updatedAtStr); err != nil {
			continue
		}
		var c database.ZeroClickCampaign
		if uid, e := uuid.Parse(idStr); e == nil {
			c.ID = uid
		}
		c.Name = nameStr
		if uid, e := uuid.Parse(targetIDStr); e == nil {
			c.TargetID = uid
		}
		c.Channel = channel
		c.Message = msg
		c.CardMessage = cardMsg
		if pid, e := uuid.Parse(photoIDStr); e == nil {
			c.PhotoID = &pid
		}
		c.Status = status
		c.ClickCount = clickCount
		c.ShareCount = shareCount
		c.PixelCount = pixelCount
		if uid, e := uuid.Parse(userIDStr); e == nil {
			c.UserID = uid
		}
		if scheduledStr != nil {
			if t, e := time.Parse(time.RFC3339, *scheduledStr); e == nil {
				c.ScheduledAt = &t
			} else if t2, e2 := time.Parse("2006-01-02 15:04:05", *scheduledStr); e2 == nil {
				c.ScheduledAt = &t2
			}
		}
		if expiresStr != nil {
			if t, e := time.Parse(time.RFC3339, *expiresStr); e == nil {
				c.ExpiresAt = &t
			} else if t2, e2 := time.Parse("2006-01-02 15:04:05", *expiresStr); e2 == nil {
				c.ExpiresAt = &t2
			}
		}
		if t, e := time.Parse(time.RFC3339, createdAtStr); e == nil {
			c.CreatedAt = t
		} else if t2, e2 := time.Parse("2006-01-02 15:04:05", createdAtStr); e2 == nil {
			c.CreatedAt = t2
		}
		if t, e := time.Parse(time.RFC3339, updatedAtStr); e == nil {
			c.UpdatedAt = t
		} else if t2, e2 := time.Parse("2006-01-02 15:04:05", updatedAtStr); e2 == nil {
			c.UpdatedAt = t2
		}
		if shortLinkStr != "" {
			c.ShortLink = &shortLinkStr
		}
		campaigns = append(campaigns, c)
	}

	var total int
	err = database.DB.QueryRow(
		"SELECT COUNT(*) FROM zero_click_campaigns WHERE "+whereClause, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	return campaigns, total, nil
}

// UpdateCampaignPixelCount atomically updates pixel count
func (s *ZeroClickService) UpdateCampaignPixelCount(campaignID string, pixel int) error {
	_, err := database.DB.Exec(
		"UPDATE zero_click_campaigns SET pixel_count = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		pixel, campaignID)
	return err
}

// UpdateCampaignClickCount atomically updates click count
func (s *ZeroClickService) UpdateCampaignClickCount(campaignID string, click int) error {
	_, err := database.DB.Exec(
		"UPDATE zero_click_campaigns SET click_count = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		click, campaignID)
	return err
}

// UpdateCampaignShareCount atomically updates share count
func (s *ZeroClickService) UpdateCampaignShareCount(campaignID string, share int) error {
	_, err := database.DB.Exec(
		"UPDATE zero_click_campaigns SET share_count = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		share, campaignID)
	return err
}

// BatchTrackEvents records multiple zero-click events in a single transaction
func (s *ZeroClickService) BatchTrackEvents(campaignID string, events []map[string]interface{}) error {
	tx, err := database.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, event := range events {
		eventID := uuid.New()
		eventType, _ := event["event_type"].(string)
		ipAddr, _ := event["ip_address"].(string)
		userAgent, _ := event["user_agent"].(string)
		deviceInfo, _ := event["device_info"].(string)
		location, _ := event["location"].(string)

		_, err = tx.Exec(
			"INSERT INTO zero_click_events (id, campaign_id, ip_address, user_agent, device_info, location, event_type, created_at) "+
				"VALUES (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)",
			eventID.String(), utils.NullIfEmpty(campaignID), ipAddr, userAgent, deviceInfo, location, eventType)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// GetZeroClickCampaignsByChannel returns campaigns grouped by channel
func (s *ZeroClickService) GetCampaignsByChannel() (map[string]int, error) {
	stats := make(map[string]int)
	rows, err := database.DB.Query(
		"SELECT channel, COUNT(*) FROM zero_click_campaigns WHERE user_id = (SELECT id FROM users WHERE line_id IS NOT NULL) GROUP BY channel")
	if err != nil {
		return stats, nil
	}
	defer rows.Close()

	for rows.Next() {
		var ch string
		var count int
		if err := rows.Scan(&ch, &count); err != nil {
			continue
		}
		stats[ch] = count
	}
	return stats, nil
}

// ListRecentEvents returns recent zero-click events across all campaigns
func (s *ZeroClickService) ListRecentEvents(limit int) ([]map[string]interface{}, error) {
	if limit < 1 || limit > 100 {
		limit = 50
	}

	rows, err := database.DB.Query(
		"SELECT e.id, e.campaign_id, e.ip_address, e.event_type, e.created_at, c.name as campaign_name "+
			"FROM zero_click_events e "+
			"JOIN zero_click_campaigns c ON e.campaign_id = c.id "+
			"ORDER BY e.created_at DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id, campaignIDStr, eventType, ipAddr, campaignName string
		var createdAt time.Time

		if err := rows.Scan(&id, &campaignIDStr, &ipAddr, &eventType, &createdAt, &campaignName); err != nil {
			continue
		}

		results = append(results, map[string]interface{}{
			"id":            id,
			"campaign_id":   campaignIDStr,
			"campaign_name": campaignName,
			"ip_address":    ipAddr,
			"event_type":    eventType,
			"timestamp":     createdAt.Unix(),
		})
	}

	return results, nil
}

// generateShortCode generates an 8-character hex short code
func generateShortCode() string {
	b := make([]byte, 4)
	b2, _ := uuid.New().MarshalBinary()
	copy(b, b2[:4])
	return fmt.Sprintf("%x", b)
}
