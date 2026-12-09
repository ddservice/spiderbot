package services

import (
	"fmt"
	"spider-bot/internal/database"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// AutoReplyService handles auto-reply rules for campaigns
type AutoReplyService struct {
	notificationService *NotificationService
}

func NewAutoReplyService(notificationService *NotificationService) *AutoReplyService {
	return &AutoReplyService{notificationService: notificationService}
}

// AutoReplyRuleRequest represents the request to create an auto-reply rule
type AutoReplyRuleRequest struct {
	Name         string `json:"name"`
	CampaignID   string `json:"campaign_id"`
	TriggerEvent string `json:"trigger_event"`
	DelaySeconds int    `json:"delay_seconds"`
	MessageTh    string `json:"message_th"`
	MessageEn    string `json:"message_en"`
}

// autoReplyRuleInternal is used internally for firing rules
type autoReplyRuleInternal struct {
	ID           string
	Name         string
	CampaignID   string
	TriggerEvent string
	DelaySeconds int
	MessageTh    string
	MessageEn    string
	UserID       string
}

// AutoReplyRule represents a stored auto-reply rule
type AutoReplyRule struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	CampaignID   string    `json:"campaign_id"`
	TriggerEvent string    `json:"trigger_event"`
	DelaySeconds int       `json:"delay_seconds"`
	MessageTh    string    `json:"message_th"`
	MessageEn    string    `json:"message_en"`
	Enabled      bool      `json:"enabled"`
	UserID       string    `json:"user_id"`
	CreatedAt    string    `json:"created_at"`
	UpdatedAt    string    `json:"updated_at"`
}

// CreateAutoReplyRule creates a new auto-reply rule
func (s *AutoReplyService) CreateAutoReplyRule(userID string, req AutoReplyRuleRequest) (*AutoReplyRule, error) {
	if req.Name == "" || req.MessageTh == "" {
		return nil, fmt.Errorf("name and message_th are required")
	}

	if req.DelaySeconds < 0 {
		req.DelaySeconds = 0
	}

	if req.TriggerEvent == "" {
		req.TriggerEvent = "hit"
	}

	ruleUUID := uuid.New()
	userUUID := uuid.MustParse(userID)
	campaignUUID, _ := uuid.Parse(req.CampaignID)

	messageEn := ""
	if req.MessageEn != "" {
		messageEn = req.MessageEn
	}

	_, err := database.DB.Exec(
		`INSERT INTO auto_reply_rules (id, name, campaign_id, trigger_event, delay_seconds,
		 message_th, message_en, enabled, user_id, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, 1, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		ruleUUID.String(), req.Name, campaignUUID.String(), req.TriggerEvent,
		req.DelaySeconds, req.MessageTh, messageEn, userUUID.String())
	if err != nil {
		log.Error().Err(err).Str("rule_id", ruleUUID.String()).Msg("Failed to create auto-reply rule")
		return nil, err
	}

	log.Info().
		Str("rule_id", ruleUUID.String()).
		Str("campaign_id", req.CampaignID).
		Str("user_id", userID).
		Str("trigger", req.TriggerEvent).
		Msg("Auto-reply rule created")

	rule := &AutoReplyRule{
		ID:           ruleUUID,
		Name:         req.Name,
		CampaignID:   req.CampaignID,
		TriggerEvent: req.TriggerEvent,
		DelaySeconds: req.DelaySeconds,
		MessageTh:    req.MessageTh,
		MessageEn:    messageEn,
		Enabled:      true,
		UserID:       userID,
		CreatedAt:    time.Now().Format("2006-01-02 15:04:05"),
		UpdatedAt:    time.Now().Format("2006-01-02 15:04:05"),
	}

	return rule, nil
}

// ListAutoReplyRules returns all auto-reply rules for a user
func (s *AutoReplyService) ListAutoReplyRules(userID string) ([]AutoReplyRule, error) {
	rules := make([]AutoReplyRule, 0)

	rows, err := database.DB.Query(
		"SELECT id, name, campaign_id, trigger_event, delay_seconds, message_th, COALESCE(message_en,''), enabled, user_id, created_at, updated_at "+
			"FROM auto_reply_rules WHERE user_id = ? ORDER BY created_at DESC", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var idStr, name, campaignID, triggerEvent, messageTh, messageEn, userIdStr, createdAtStr, updatedAtStr string
		var delayStr, enabledStr string

		if err := rows.Scan(
			&idStr, &name, &campaignID, &triggerEvent, &delayStr,
			&messageTh, &messageEn, &enabledStr, &userIdStr, &createdAtStr, &updatedAtStr,
		); err != nil {
			continue
		}

		var delay int
		fmt.Sscanf(delayStr, "%d", &delay)

		enabled := enabledStr == "1" || enabledStr == "true"

		ruleUUID, _ := uuid.Parse(idStr)
		rule := AutoReplyRule{
			ID:           ruleUUID,
			Name:         name,
			CampaignID:   campaignID,
			TriggerEvent: triggerEvent,
			DelaySeconds: delay,
			MessageTh:    messageTh,
			MessageEn:    messageEn,
			Enabled:      enabled,
			UserID:       userIdStr,
			CreatedAt:    createdAtStr,
			UpdatedAt:    updatedAtStr,
		}

		rules = append(rules, rule)
	}

	return rules, nil
}

// GetAutoReplyRule returns a single auto-reply rule by ID
func (s *AutoReplyService) GetAutoReplyRule(ruleID, userID string) (*AutoReplyRule, error) {
	var idStr, name, campaignID, triggerEvent, messageTh, messageEn, userIdStr, createdAtStr, updatedAtStr string
	var delayStr, enabledStr string

	err := database.DB.QueryRow(
		"SELECT id, name, campaign_id, trigger_event, delay_seconds, message_th, COALESCE(message_en,''), enabled, user_id, created_at, updated_at "+
			"FROM auto_reply_rules WHERE id = ? AND user_id = ?", ruleID, userID).
		Scan(&idStr, &name, &campaignID, &triggerEvent, &delayStr, &messageTh, &messageEn, &enabledStr, &userIdStr, &createdAtStr, &updatedAtStr)
	if err != nil {
		return nil, err
	}

	var delay int
	fmt.Sscanf(delayStr, "%d", &delay)
	enabled := enabledStr == "1" || enabledStr == "true"

	ruleUUID, _ := uuid.Parse(idStr)
	rule := &AutoReplyRule{
		ID:           ruleUUID,
		Name:         name,
		CampaignID:   campaignID,
		TriggerEvent: triggerEvent,
		DelaySeconds: delay,
		MessageTh:    messageTh,
		MessageEn:    messageEn,
		Enabled:      enabled,
		UserID:       userIdStr,
		CreatedAt:    createdAtStr,
		UpdatedAt:    updatedAtStr,
	}

	return rule, nil
}

// UpdateAutoReplyRule updates an existing auto-reply rule
func (s *AutoReplyService) UpdateAutoReplyRule(ruleID, userID, name, triggerEvent, messageTh, messageEn string, delaySeconds int, enabled bool) error {
	enabledInt := 0
	if enabled {
		enabledInt = 1
	}

	_, err := database.DB.Exec(
		`UPDATE auto_reply_rules SET name = ?, trigger_event = ?, delay_seconds = ?,
		 message_th = ?, message_en = ?, enabled = ?, updated_at = CURRENT_TIMESTAMP
		 WHERE id = ? AND user_id = ?`,
		name, triggerEvent, delaySeconds, messageTh, messageEn, enabledInt, ruleID, userID)
	if err != nil {
		log.Error().Err(err).Str("rule_id", ruleID).Msg("Failed to update auto-reply rule")
		return err
	}

	log.Info().Str("rule_id", ruleID).Msg("Auto-reply rule updated")
	return nil
}

// DeleteAutoReplyRule deletes an auto-reply rule
func (s *AutoReplyService) DeleteAutoReplyRule(ruleID, userID string) error {
	_, err := database.DB.Exec(
		"DELETE FROM auto_reply_rules WHERE id = ? AND user_id = ?", ruleID, userID)
	if err != nil {
		log.Error().Err(err).Str("rule_id", ruleID).Msg("Failed to delete auto-reply rule")
		return err
	}

	log.Info().Str("rule_id", ruleID).Msg("Auto-reply rule deleted")
	return nil
}

// ToggleAutoReplyRule enables/disables an auto-reply rule
func (s *AutoReplyService) ToggleAutoReplyRule(ruleID, userID string, enabled bool) error {
	enabledInt := 0
	if enabled {
		enabledInt = 1
	}

	_, err := database.DB.Exec(
		"UPDATE auto_reply_rules SET enabled = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND user_id = ?",
		enabledInt, ruleID, userID)
	if err != nil {
		log.Error().Err(err).Str("rule_id", ruleID).Msg("Failed to toggle auto-reply rule")
		return err
	}

	log.Info().Str("rule_id", ruleID).Bool("enabled", enabled).Msg("Auto-reply rule toggled")
	return nil
}

// ProcessTrigger processes a trigger event and fires auto-reply rules
func (s *AutoReplyService) ProcessTrigger(campaignID, triggerEvent string) error {
	log.Info().Str("campaign_id", campaignID).Str("trigger", triggerEvent).Msg("Processing auto-reply trigger")

	// Find all enabled rules for this campaign with matching trigger
	rows, err := database.DB.Query(
		"SELECT id, name, campaign_id, trigger_event, delay_seconds, message_th, COALESCE(message_en,''), user_id, enabled "+
			"FROM auto_reply_rules WHERE campaign_id = ? AND trigger_event = ? AND enabled = 1", campaignID, triggerEvent)
	if err != nil {
		log.Error().Err(err).Str("campaign_id", campaignID).Msg("Failed to query auto-reply rules")
		return err
	}
	defer rows.Close()

	var rules []autoReplyRuleInternal
	for rows.Next() {
		var rule autoReplyRuleInternal
		var idStr, msgTh, msgEn, userIdStr string
		var delayStr string

		if err := rows.Scan(&idStr, &rule.Name, &rule.CampaignID, &rule.TriggerEvent, &delayStr, &msgTh, &msgEn, &userIdStr, nil); err != nil {
			continue
		}

		fmt.Sscanf(delayStr, "%d", &rule.DelaySeconds)
		rule.MessageTh = msgTh
		rule.MessageEn = msgEn
		rule.UserID = userIdStr
		rules = append(rules, rule)
	}

	// Fire each rule with delay
	for _, rule := range rules {
		go s.fireRule(rule, campaignID, triggerEvent)
	}

	return nil
}

// fireRule fires a single auto-reply rule after the specified delay
func (s *AutoReplyService) fireRule(rule autoReplyRuleInternal, campaignID, triggerEvent string) {
	if rule.DelaySeconds > 0 {
		log.Info().
			Str("rule_id", rule.ID).
			Int("delay", rule.DelaySeconds).
			Msg("Auto-reply rule delayed")
		time.Sleep(time.Duration(rule.DelaySeconds) * time.Second)
	}

	// Get campaign owner's LINE ID
	var lineID string
	err := database.DB.QueryRow(
		"SELECT u.line_id FROM users u JOIN campaigns c ON c.user_id = u.id WHERE c.id = ?", campaignID).
		Scan(&lineID)
	if err != nil || lineID == "" {
		log.Debug().Str("rule_id", rule.ID).Msg("No LINE ID configured for campaign owner")
		return
	}

	// Send notification via LINE
	if s.notificationService != nil {
		displayName := rule.Name
		if rule.TriggerEvent != "" {
			displayName = rule.Name + " (" + rule.TriggerEvent + ")"
		}
		if err := s.notificationService.SendCampaignHitNotification(
			lineID,
			"Auto-Reply: "+displayName,
			"",
			"auto-reply",
			"",
			"",
			"",
			"0"); err != nil {
			log.Error().Err(err).Str("rule_id", rule.ID).Msg("Failed to send auto-reply")
		} else {
			log.Info().Str("rule_id", rule.ID).Msg("Auto-reply sent via LINE")
		}
	}
}
