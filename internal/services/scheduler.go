package services

import (
	"fmt"
	"spider-bot/internal/database"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

type SchedulerService struct {
	notificationService *NotificationService
	ticker              *time.Ticker
	stopChan            chan struct{}
}

func NewSchedulerService(notificationService *NotificationService) *SchedulerService {
	return &SchedulerService{
		notificationService: notificationService,
		stopChan:            make(chan struct{}),
	}
}

// Start begins the scheduler — checks for campaigns ready to activate every 10 seconds
func (s *SchedulerService) Start() {
	log.Info().Msg("[Scheduler] Starting campaign scheduler (10s interval)")
	s.ticker = time.NewTicker(10 * time.Second)
	go s.run()
}

// Stop stops the scheduler
func (s *SchedulerService) Stop() {
	log.Info().Msg("[Scheduler] Stopping campaign scheduler")
	if s.ticker != nil {
		s.ticker.Stop()
	}
	close(s.stopChan)
}

func (s *SchedulerService) run() {
	for {
		select {
		case <-s.ticker.C:
			s.checkScheduledCampaigns()
		case <-s.stopChan:
			return
		}
	}
}

// checkScheduledCampaigns finds campaigns with scheduled_at <= now and status = 'draft'
func (s *SchedulerService) checkScheduledCampaigns() {
	now := time.Now().UTC()

	// Find campaigns ready to activate
	nowStr := now.Format("2006-01-02 15:04:05")
	rows, err := database.DB.Query(
		"SELECT id, target_id, template_id, name, link, short_link, user_id, scheduled_at FROM campaigns WHERE status = 'draft' AND scheduled_at <= ? LIMIT 100",
		nowStr)
	if err != nil {
		log.Error().Err(err).Msg("[Scheduler] Failed to query scheduled campaigns")
		return
	}
	defer rows.Close()

	var campaigns []database.Campaign
	for rows.Next() {
		var c database.Campaign
		var targetIDStr, templateIDStr, userIDStr, shortLink string
		var scheduledAtStr string
		err := rows.Scan(&c.ID, &targetIDStr, &templateIDStr, &c.Name, &c.Link, &shortLink, &userIDStr, &scheduledAtStr)
		if err != nil {
			log.Error().Err(err).Msg("[Scheduler] Failed to scan campaign")
			continue
		}
		if uid, e := uuid.Parse(userIDStr); e == nil {
			c.UserID = uid
		}
		if tid, e := uuid.Parse(targetIDStr); e == nil {
			c.TargetID = tid
		}
		if tid, e := uuid.Parse(templateIDStr); e == nil {
			c.TemplateID = tid
		}
		if t, e := time.Parse(time.RFC3339, scheduledAtStr); e == nil {
			c.ScheduledAt = &t
		} else if t2, e2 := time.Parse("2006-01-02 15:04:05", scheduledAtStr); e2 == nil {
			c.ScheduledAt = &t2
		}
		campaigns = append(campaigns, c)
	}

	for _, campaign := range campaigns {
		s.activateCampaign(&campaign)
	}
}

// activateCampaign changes campaign status from 'draft' to 'active' and sends notification
func (s *SchedulerService) activateCampaign(c *database.Campaign) {
	// Update status
	_, err := database.DB.Exec(
		"UPDATE campaigns SET status = 'active', updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		c.ID.String(),
	)
	if err != nil {
		log.Error().Err(err).Str("campaign_id", c.ID.String()).Msg("[Scheduler] Failed to activate campaign")
		return
	}

	log.Info().
		Str("campaign_id", c.ID.String()).
		Str("campaign_name", c.Name).
		Str("user_id", c.UserID.String()).
		Msg("[Scheduler] Campaign activated")

	// Send notification to campaign owner via LINE
	if s.notificationService != nil && s.notificationService.cfg.LINEAccessToken != "" {
		go func() {
			msg := fmt.Sprintf(
				"🚀 Campaign เปิดใช้งานแล้ว!\n\n"+
					"📌 ชื่อ: %s\n"+
					"🔗 ลิงก์: %s\n"+
					"⏰ เปิดเมื่อ: %s",
				c.Name,
				c.ShortLink,
				time.Now().Format("2006-01-02 15:04:05"),
			)
			// Try to find user's LINE ID and send
			var lineID string
			database.DB.QueryRow("SELECT line_id FROM users WHERE id = ?", c.UserID.String()).Scan(&lineID)
			if lineID != "" {
				s.notificationService.sendLINEPush(lineID, msg)
			}
		}()
	}
}

// ScheduleCampaign creates a campaign with scheduled_at time
func (s *SchedulerService) ScheduleCampaign(targetID, templateID, name, link, userID string, scheduledAt *time.Time) (*database.Campaign, error) {
	campaignUUID := uuid.New()
	shortCode := generateShortCode()
	shortLink := fmt.Sprintf("/s/%s", shortCode)

	targetUUID := uuid.MustParse(targetID)
	userUUID := uuid.MustParse(userID)

	// templateID can be a UUID or a slug
	templateUUID, parseErr := uuid.Parse(templateID)
	if parseErr != nil {
		var slugStr string
		var ver int
		rowErr := database.DB.QueryRow("SELECT slug, version FROM templates WHERE slug = ? AND status = 'active'", templateID).Scan(&slugStr, &ver)
		if rowErr != nil {
			return nil, fmt.Errorf("template not found: %s", templateID)
		}
		idRowErr := database.DB.QueryRow("SELECT id FROM templates WHERE slug = ? AND version = ?", slugStr, ver).Scan(&templateID)
		if idRowErr != nil {
			return nil, fmt.Errorf("template lookup failed: %s", templateID)
		}
		templateUUID, _ = uuid.Parse(templateID)
	}

	// If scheduled, status is 'draft' until activation time
	status := "active"
	if scheduledAt != nil && scheduledAt.After(time.Now()) {
		status = "draft"
	}

	campaign := &database.Campaign{
		ID:         campaignUUID,
		TargetID:   targetUUID,
		TemplateID: templateUUID,
		Name:       name,
		Link:       link,
		ShortLink:  shortLink,
		UserID:     userUUID,
		Status:     status,
		Permission: "gps",
		MaxClicks:  0,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if scheduledAt != nil {
		campaign.ScheduledAt = scheduledAt
	}

	scheduledAtStr := ""
	if campaign.ScheduledAt != nil {
		scheduledAtStr = campaign.ScheduledAt.Format("2006-01-02 15:04:05")
	}

	_, err := database.DB.Exec(
		`INSERT INTO campaigns (id, target_id, template_id, name, link, short_link, user_id,
		 status, permissions, max_clicks, scheduled_at, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'gps', 0, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		campaignUUID.String(), targetUUID.String(), templateUUID.String(), name,
		link, shortLink, userUUID.String(), status, scheduledAtStr)
	if err != nil {
		return nil, err
	}

	log.Info().
		Str("campaign_id", campaignUUID.String()).
		Str("name", name).
		Str("scheduled_at", scheduledAtStr).
		Str("status", status).
		Msg("[Scheduler] Campaign created (scheduled)" + campaign.ShortLink)

	return campaign, nil
}

// CancelCampaign changes campaign status to 'expired'
func (s *SchedulerService) CancelCampaign(campaignID string) error {
	_, err := database.DB.Exec(
		"UPDATE campaigns SET status = 'expired', updated_at = CURRENT_TIMESTAMP WHERE id = ?", campaignID)
	if err != nil {
		return err
	}

	log.Info().Str("campaign_id", campaignID).Msg("[Scheduler] Campaign cancelled")
	return nil
}

// ListScheduledCampaigns returns all campaigns with scheduled_at set
func (s *SchedulerService) ListScheduledCampaigns(userID string) ([]database.Campaign, error) {
	// Match ListCampaigns pattern: user_id = '<uuid-string>'
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM campaigns WHERE user_id = '%s' AND scheduled_at IS NOT NULL", userID)
	var count int
	database.DB.QueryRow(countQuery).Scan(&count)
	log.Info().Str("user_id", userID).Int("scheduled_count", count).Msg("[Scheduler] ListScheduledCampaigns query")

	if count == 0 {
		return []database.Campaign{}, nil
	}

	rows, err := database.DB.Query(
		"SELECT id, target_id, template_id, name, link, short_link, user_id, status, scheduled_at, expires_at, max_clicks, click_count, permissions, a_b_test_group, created_at, updated_at FROM campaigns WHERE user_id = ? AND scheduled_at IS NOT NULL ORDER BY scheduled_at ASC",
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	campaigns := make([]database.Campaign, 0)
	for rows.Next() {
		var idStr, targetIDStr, templateIDStr, name, link, shortLink, userIdStr, status, scheduledAtStr, permissions string
		var maxClicksRaw, clickCountRaw interface{}
		var createdAtStr, updatedAtStr string
		var expiresAtStr *string   // nullable
		var aBTestGroupRaw *string // nullable

		if err := rows.Scan(
			&idStr, &targetIDStr, &templateIDStr, &name, &link, &shortLink, &userIdStr,
			&status, &scheduledAtStr, &expiresAtStr, &maxClicksRaw, &clickCountRaw, &permissions, &aBTestGroupRaw, &createdAtStr, &updatedAtStr,
		); err != nil {
			log.Warn().Err(err).Str("id", idStr).Msg("[Scheduler] Scan error")
			continue
		}

		var c database.Campaign
		if uid, e := uuid.Parse(idStr); e == nil {
			c.ID = uid
		}
		if tid, e := uuid.Parse(targetIDStr); e == nil {
			c.TargetID = tid
		}
		if tid2, e := uuid.Parse(templateIDStr); e == nil {
			c.TemplateID = tid2
		}
		c.Name = name
		c.Link = link
		c.ShortLink = shortLink
		if uid2, e := uuid.Parse(userIdStr); e == nil {
			c.UserID = uid2
		}
		c.Status = status
		c.Permission = permissions
		if aBTestGroupRaw != nil && *aBTestGroupRaw != "" {
			c.ABTestGroup = aBTestGroupRaw
		}

		// Parse numeric fields
		switch v := maxClicksRaw.(type) {
		case int64:
			c.MaxClicks = int(v)
		case int:
			c.MaxClicks = v
		case string:
			fmt.Sscanf(v, "%d", &c.MaxClicks)
		}
		switch v := clickCountRaw.(type) {
		case int64:
			c.ClickCount = int(v)
		case int:
			c.ClickCount = v
		case string:
			fmt.Sscanf(v, "%d", &c.ClickCount)
		}

		// Parse time fields
		if scheduledAtStr != "" {
			if t, e := time.Parse(time.RFC3339, scheduledAtStr); e == nil {
				c.ScheduledAt = &t
			} else if t2, e2 := time.Parse("2006-01-02 15:04:05", scheduledAtStr); e2 == nil {
				c.ScheduledAt = &t2
			}
		}
		if expiresAtStr != nil && *expiresAtStr != "" {
			if t, e := time.Parse(time.RFC3339, *expiresAtStr); e == nil {
				c.ExpiresAt = &t
			} else if t2, e2 := time.Parse("2006-01-02 15:04:05", *expiresAtStr); e2 == nil {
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

		campaigns = append(campaigns, c)
	}

	return campaigns, nil
}
