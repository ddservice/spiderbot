package services

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"spider-bot/internal/database"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// WebhookEvent represents an event payload sent to webhook endpoints
type WebhookEvent struct {
	Type      string                 `json:"type"`
	Timestamp time.Time              `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
}

// WebhookService handles webhook endpoints and delivery
type WebhookService struct{}

func NewWebhookService() *WebhookService {
	return &WebhookService{}
}

// CreateWebhook creates a new webhook endpoint
func (s *WebhookService) CreateWebhook(userID string, name, url, events string) (*database.Webhook, error) {
	if url == "" || name == "" {
		return nil, fmt.Errorf("name and URL are required")
	}
	if events == "" {
		events = "hit,click,gps"
	}

	secret := uuid.New().String()

	w := &database.Webhook{
		ID:        uuid.New(),
		Name:      name,
		URL:       url,
		Events:    events,
		Enabled:   true,
		Secret:    secret,
		UserID:    uuid.MustParse(userID),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	query := `INSERT INTO webhooks (id, name, url, events, enabled, secret, user_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, 1, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`

	if _, err := database.DB.Exec(query,
		w.ID.String(), w.Name, w.URL, w.Events, w.Secret, w.UserID.String()); err != nil {
		return nil, fmt.Errorf("failed to create webhook: %w", err)
	}

	log.Info().Str("webhook_id", w.ID.String()).Str("url", url).Msg("Webhook created")
	return w, nil
}

// UpdateWebhook updates an existing webhook
func (s *WebhookService) UpdateWebhook(webhookID string, name, url, events string, enabled *bool) (*database.Webhook, error) {
	var w database.Webhook
	row := database.DB.QueryRow(
		"SELECT id, name, url, events, enabled, secret, last_triggered, last_status_code, failed_attempts, user_id, created_at, updated_at FROM webhooks WHERE id = ?", webhookID)

	if err := scanWebhookRow(row, &w); err != nil {
		return nil, fmt.Errorf("webhook not found")
	}

	if name != "" {
		w.Name = name
	}
	if url != "" {
		w.URL = url
	}
	if events != "" {
		w.Events = events
	}
	if enabled != nil {
		w.Enabled = *enabled
	}
	w.UpdatedAt = time.Now()

	enabledInt := 0
	if w.Enabled {
		enabledInt = 1
	}
	query := `UPDATE webhooks SET name = ?, url = ?, events = ?, enabled = ?,
		updated_at = CURRENT_TIMESTAMP WHERE id = ?`

	if _, err := database.DB.Exec(query,
		w.Name, w.URL, w.Events, enabledInt, w.ID.String()); err != nil {
		return nil, fmt.Errorf("failed to update webhook: %w", err)
	}

	log.Info().Str("webhook_id", w.ID.String()).Msg("Webhook updated")
	return &w, nil
}

// DeleteWebhook deletes a webhook
func (s *WebhookService) DeleteWebhook(webhookID string) error {
	_, err := database.DB.Exec("DELETE FROM webhooks WHERE id = ?", webhookID)
	if err != nil {
		return fmt.Errorf("failed to delete webhook: %w", err)
	}
	log.Info().Str("webhook_id", webhookID).Msg("Webhook deleted")
	return nil
}

// ListWebhooks returns all webhooks for a user
func (s *WebhookService) ListWebhooks(userID string) ([]database.Webhook, error) {
	var webhooks []database.Webhook
	rows, err := database.DB.Query(
		"SELECT id, name, url, events, enabled, secret, last_triggered, last_status_code, failed_attempts, user_id, created_at, updated_at FROM webhooks WHERE user_id = ? ORDER BY created_at DESC", userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list webhooks: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var w database.Webhook
		if err := scanWebhookRow(rows, &w); err != nil {
			continue
		}
		webhooks = append(webhooks, w)
	}

	return webhooks, nil
}

// TriggerWebhook sends an event to a webhook endpoint
func (s *WebhookService) TriggerWebhook(webhookID string, eventType string, data map[string]interface{}) error {
	var w database.Webhook
	row := database.DB.QueryRow(
		"SELECT id, name, url, events, enabled, secret, last_triggered, last_status_code, failed_attempts, user_id, created_at, updated_at FROM webhooks WHERE id = ?", webhookID)

	if err := scanWebhookRow(row, &w); err != nil {
		return fmt.Errorf("webhook not found")
	}

	if !w.Enabled {
		return nil
	}

	eventList := parseEvents(w.Events)
	if !contains(eventList, eventType) {
		return nil
	}

	event := WebhookEvent{
		Type:      eventType,
		Timestamp: time.Now(),
		Data:      data,
	}

	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	signature := generateSignature(payload, w.Secret)

	statusCode, err := postWebhook(w.URL, payload, signature)
	if err != nil {
		s.incrementFailedAttempts(webhookID)
		return fmt.Errorf("failed to deliver webhook: %w", err)
	}

	_ = statusCode
	_, err = database.DB.Exec(
		"UPDATE webhooks SET last_triggered = CURRENT_TIMESTAMP, last_status_code = ?, failed_attempts = 0, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		statusCode, webhookID)
	if err != nil {
		log.Warn().Err(err).Str("webhook_id", webhookID).Msg("Failed to update webhook status")
	}

	if statusCode >= 200 && statusCode < 300 {
		log.Info().Str("webhook_id", webhookID).Int("status", statusCode).Msg("Webhook delivered successfully")
	} else {
		log.Warn().Str("webhook_id", webhookID).Int("status", statusCode).Msg("Webhook delivery returned non-2xx status")
	}

	return nil
}

// TriggerCampaignWebhooks fires webhooks for all webhooks subscribed to the given event, scoped by campaign
func (s *WebhookService) TriggerCampaignWebhooks(campaignID, eventType string, data map[string]interface{}) error {
	rows, err := database.DB.Query(
		"SELECT id, events FROM webhooks")
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var webhookID, events string
		if err := rows.Scan(&webhookID, &events); err != nil {
			continue
		}
		eventList := parseEvents(events)
		if contains(eventList, eventType) {
			_ = s.TriggerWebhook(webhookID, eventType, data)
		}
	}

	return nil
}

// TriggerCampaignWebhookAPI fires webhooks for all enabled webhooks (API-compatible, uses simple scan)
func (s *WebhookService) TriggerCampaignWebhookAPI(eventType string, data map[string]interface{}) error {
	rows, err := database.DB.Query(
		"SELECT id, name, url, events, enabled, secret, last_triggered, last_status_code, failed_attempts, user_id, created_at, updated_at FROM webhooks WHERE enabled = 1")
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var idStr, nameStr, urlStr, eventsStr, secretStr, userIdStr, createdAtStr, updatedAtStr string
		var enabled int
		var lastStatusCode *int
		var failedAttempts int
		var lastTriggeredStr any

		if err := rows.Scan(&idStr, &nameStr, &urlStr, &eventsStr, &enabled, &secretStr, &lastTriggeredStr, &lastStatusCode, &failedAttempts, &userIdStr, &createdAtStr, &updatedAtStr); err != nil {
			continue
		}

		eventList := parseEvents(eventsStr)
		if contains(eventList, eventType) {
			// Fire webhook async so HTTP POST doesn't block
			go func(webhookID, webhookURL, webhookSecret string) {
				_ = s.TriggerWebhook(webhookID, eventType, data)
				_ = webhookURL
				_ = webhookSecret
			}(idStr, urlStr, secretStr)
		}
	}

	return nil
}

// TriggerGlobalWebhooks sends an event to all enabled webhooks listening for that event type
func (s *WebhookService) TriggerGlobalWebhooks(eventType string, data map[string]interface{}) error {
	rows, err := database.DB.Query(
		"SELECT id, events FROM webhooks WHERE enabled = 1")
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var webhookID, events string
		if err := rows.Scan(&webhookID, &events); err != nil {
			continue
		}
		eventList := parseEvents(events)
		if contains(eventList, eventType) {
			_ = s.TriggerWebhook(webhookID, eventType, data)
		}
	}

	return nil
}

// scanWebhookRow scans a database row into a Webhook
func scanWebhookRow(src any, w *database.Webhook) error {
	type scanner interface {
		Scan(...any) error
	}
	sc, ok := src.(scanner)
	if !ok {
		return fmt.Errorf("not a scan-able row")
	}
	var idStr, name, url, events, secret, userIdStr, createdAtStr, updatedAtStr string
	var enabled int
	var lastStatusCode *int
	var failedAttempts int
	var lastTriggeredStr any

	// 12 columns: id, name, url, events, enabled, secret, last_triggered, last_status_code, failed_attempts, user_id, created_at, updated_at
	if err := sc.Scan(&idStr, &name, &url, &events, &enabled, &secret, &lastTriggeredStr, &lastStatusCode, &failedAttempts, &userIdStr, &createdAtStr, &updatedAtStr); err != nil {
		return err
	}
	w.Enabled = enabled != 0

	w.ID, _ = uuid.Parse(idStr)
	w.Name = name
	w.URL = url
	w.Events = events
	w.Secret = secret
	w.FailedAttempts = failedAttempts
	w.UserID, _ = uuid.Parse(userIdStr)

	if lastStatusCode != nil {
		w.LastStatusCode = lastStatusCode
	}

	if t, e := time.Parse(time.RFC3339, createdAtStr); e == nil {
		w.CreatedAt = t
	} else if t2, e2 := time.Parse("2006-01-02 15:04:05", createdAtStr); e2 == nil {
		w.CreatedAt = t2
	} else if len(createdAtStr) >= 10 {
		w.CreatedAt = time.Now()
	}
	if t, e := time.Parse(time.RFC3339, updatedAtStr); e == nil {
		w.UpdatedAt = t
	} else if t2, e2 := time.Parse("2006-01-02 15:04:05", updatedAtStr); e2 == nil {
		w.UpdatedAt = t2
	} else if len(updatedAtStr) >= 10 {
		w.UpdatedAt = time.Now()
	}

	if lastTriggeredStr != nil {
		ts, ok := lastTriggeredStr.(string)
		if ok && len(ts) >= 10 {
			if t, e := time.Parse(time.RFC3339, ts); e == nil {
				w.LastTriggered = &t
			} else if t2, e2 := time.Parse("2006-01-02 15:04:05", ts); e2 == nil {
				w.LastTriggered = &t2
			}
		}
	}

	return nil
}

func parseEvents(eventsStr string) []string {
	events := []string{}
	for _, target := range []string{"hit", "click", "gps", "camera", "pixel", "campaign_complete", "data_received", "position_update"} {
		for _, ev := range strings.Split(eventsStr, ",") {
			if strings.TrimSpace(ev) == target {
				events = append(events, target)
				break
			}
		}
	}
	return events
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func generateSignature(payload []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func (s *WebhookService) incrementFailedAttempts(webhookID string) {
	_, err := database.DB.Exec(
		"UPDATE webhooks SET failed_attempts = failed_attempts + 1, updated_at = CURRENT_TIMESTAMP WHERE id = ?", webhookID)
	if err != nil {
		log.Warn().Err(err).Str("webhook_id", webhookID).Msg("Failed to increment failed attempts")
	}
}

func now() time.Time { return time.Now() }

func postWebhook(url string, payload []byte, signature string) (int, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest("POST", url, bytes.NewReader(payload))
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Webhook-Signature", signature)

	resp, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	return resp.StatusCode, nil
}
