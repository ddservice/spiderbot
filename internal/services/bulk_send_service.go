package services

import (
	"fmt"
	"spider-bot/internal/database"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// BulkSendRequest represents a bulk campaign creation request
type BulkSendRequest struct {
	Name        string       `json:"name"`
	Message     string       `json:"message"`
	TemplateID  string       `json:"template_id"`
	Targets     []BulkTarget `json:"targets"`
	Status      string       `json:"status"` // "active" or "draft"
	ScheduledAt *time.Time   `json:"scheduled_at,omitempty"`
	MaxClicks   int          `json:"max_clicks"`
	Permissions string       `json:"permissions"`
}

// BulkTarget represents a single target in bulk send
type BulkTarget struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// BulkSendResult represents the result of a bulk send operation
type BulkSendResult struct {
	TotalRequested int                 `json:"total_requested"`
	Created        int                 `json:"created"`
	Failed         int                 `json:"failed"`
	Campaigns      []database.Campaign `json:"campaigns,omitempty"`
	Errors         []string            `json:"errors,omitempty"`
}

// BulkSendService handles bulk campaign creation
type BulkSendService struct {
	notificationService *NotificationService
}

func NewBulkSendService(notificationService *NotificationService) *BulkSendService {
	return &BulkSendService{notificationService: notificationService}
}

// CreateBulkCampaigns creates multiple campaigns at once
func (s *BulkSendService) CreateBulkCampaigns(userID string, req BulkSendRequest) (*BulkSendResult, error) {
	if len(req.Targets) == 0 {
		return nil, fmt.Errorf("at least one target is required")
	}

	if req.TemplateID == "" {
		return nil, fmt.Errorf("template_id is required")
	}

	if req.Status == "" {
		req.Status = "active"
	}

	if req.Permissions == "" {
		req.Permissions = "gps"
	}

	result := &BulkSendResult{
		TotalRequested: len(req.Targets),
		Campaigns:      make([]database.Campaign, 0),
		Errors:         make([]string, 0),
	}

	userUUID := uuid.MustParse(userID)
	templateUUID, templateID := resolveTemplateUUID(req.TemplateID)
	status := req.Status

	// If scheduled, set to draft
	if req.ScheduledAt != nil && req.ScheduledAt.After(time.Now()) {
		status = "draft"
	}

	for i, target := range req.Targets {
		if target.Name == "" {
			result.Errors = append(result.Errors, fmt.Sprintf("Target #%d has no name", i+1))
			result.Failed++
			continue
		}

		campaignUUID := uuid.New()
		shortCode := GenerateShortCode()
		shortLink := fmt.Sprintf("/s/%s", shortCode)
		link := fmt.Sprintf("%s/campaign/%s", GenerateShortCode(), campaignUUID.String())

		campaign := &database.Campaign{
			ID:         campaignUUID,
			TargetID:   uuid.Nil,
			TemplateID: templateUUID,
			Name:       fmt.Sprintf("%s — %s", req.Name, target.Name),
			Message:    &req.Message,
			Link:       link,
			ShortLink:  shortLink,
			UserID:     userUUID,
			Status:     status,
			Permission: req.Permissions,
			MaxClicks:  req.MaxClicks,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}

		if req.ScheduledAt != nil {
			campaign.ScheduledAt = req.ScheduledAt
		}

		scheduledAtStr := ""
		if campaign.ScheduledAt != nil {
			scheduledAtStr = campaign.ScheduledAt.Format("2006-01-02 15:04:05")
		}

		_, err := database.DB.Exec(
			`INSERT INTO campaigns (id, target_id, template_id, name, link, short_link, user_id,
			 status, permissions, max_clicks, scheduled_at, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
			campaignUUID.String(), uuid.Nil.String(), templateID, campaign.Name,
			link, shortLink, userUUID.String(), status, req.Permissions, req.MaxClicks, scheduledAtStr)
		if err != nil {
			log.Error().Err(err).Str("campaign_id", campaignUUID.String()).Msg("[BulkSend] Failed to create campaign")
			result.Errors = append(result.Errors, fmt.Sprintf("Failed to create campaign for target '%s': %v", target.Name, err))
			result.Failed++
			continue
		}

		campaign.ID = campaignUUID
		campaign.TemplateID = templateUUID
		campaign.UserID = userUUID
		result.Created++
		result.Campaigns = append(result.Campaigns, *campaign)
	}

	log.Info().
		Int("total", len(req.Targets)).
		Int("created", result.Created).
		Int("failed", result.Failed).
		Msg("[BulkSend] Bulk send completed")

	return result, nil
}

// resolveTemplateUUID parses template ID (UUID or slug)
func resolveTemplateUUID(templateID string) (uuid.UUID, string) {
	templateUUID, parseErr := uuid.Parse(templateID)
	if parseErr != nil {
		// Try slug lookup
		var slugStr string
		var ver int
		rowErr := database.DB.QueryRow("SELECT slug, version FROM templates WHERE slug = ? AND status = 'active'", templateID).Scan(&slugStr, &ver)
		if rowErr == nil && slugStr != "" {
			idRowErr := database.DB.QueryRow("SELECT id FROM templates WHERE slug = ? AND version = ?", slugStr, ver).Scan(&templateID)
			if idRowErr == nil {
				templateUUID, _ = uuid.Parse(templateID)
			}
		}
	}
	return templateUUID, templateID
}
