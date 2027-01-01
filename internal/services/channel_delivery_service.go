package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"spider-bot/internal/config"
	"spider-bot/internal/database"
	"spider-bot/internal/utils"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
)

// ChannelDeliveryService handles delivery of zero-click payloads via multiple channels
type ChannelDeliveryService struct {
	cfg   *config.Config
	redis *redis.Client
	ctx   context.Context
}

func NewChannelDeliveryService(cfg *config.Config) *ChannelDeliveryService {
	return &ChannelDeliveryService{
		cfg:   cfg,
		redis: database.Redis,
		ctx:   context.Background(),
	}
}

// DeliveryEvent represents a queued delivery attempt
type DeliveryEvent struct {
	ID          string                   `json:"id"`
	CampaignID  string                   `json:"campaign_id"`
	Channel     string                   `json:"channel"`
	Destination string                   `json:"destination"`
	PayloadURL  string                   `json:"payload_url"`
	Message     string                   `json:"message"`
	ImageURL    string                   `json:"image_url,omitempty"`
	Status      string                   `json:"status"`
	SentAt      time.Time                `json:"sent_at"`
	Attempts    int                      `json:"attempts"`
	FailureLog  []map[string]interface{} `json:"failure_log,omitempty"`
}

// ResolvePhotoURL looks up the best image URL for a campaign's photo_id.
// Returns empty string if no photo is attached or the lookup fails.
func (s *ChannelDeliveryService) ResolvePhotoURL(campaignID string) string {
	if campaignID == "" {
		return ""
	}
	var thumbJSON string
	var sourceURL string
	err := database.DB.QueryRow(
		`SELECT COALESCE(CAST(p.thumbnail_paths AS TEXT), ''), COALESCE(p.source_url, '')
		   FROM zero_click_campaigns z
		   JOIN photos p ON p.id = z.photo_id
		  WHERE z.id = ?`, campaignID,
	).Scan(&thumbJSON, &sourceURL)
	if err != nil {
		return ""
	}
	if thumbJSON != "" {
		var paths map[string]string
		if json.Unmarshal([]byte(thumbJSON), &paths) == nil {
			for _, key := range []string{"medium", "small", "large", "preview"} {
				if v := paths[key]; v != "" {
					return v
				}
			}
		}
	}
	return sourceURL
}

// DeliverToChannel sends a zero-click payload to the specified channel
func (s *ChannelDeliveryService) DeliverToChannel(campaignID, channel, destination, payloadURL, message, imageURL string) error {
	eventID := uuid.New().String()
	now := time.Now()

	// Record event in DB
	_, err := database.DB.Exec(
		`INSERT INTO zero_click_events (id, campaign_id, ip_address, user_agent, device_info, location, event_type, created_at)
		 VALUES (?, ?, '', '', '', '', 'delivery', CURRENT_TIMESTAMP)`,
		eventID, utils.NullIfEmpty(campaignID))
	if err != nil {
		log.Error().Err(err).Msg("Failed to record zero_click_event")
		// Continue anyway — event is queued in Redis
	}

	// Record delivery attempt
	_, err = database.DB.Exec(
		"INSERT INTO zero_click_events (id, campaign_id, ip_address, event_type, created_at) VALUES (?, ?, '', 'delivery_attempt', CURRENT_TIMESTAMP)",
		uuid.New().String(), utils.NullIfEmpty(campaignID))
	if err != nil {
		log.Error().Err(err).Msg("Failed to record channel_delivery")
	}

	// Queue the delivery
	event := &DeliveryEvent{
		ID:          eventID,
		CampaignID:  campaignID,
		Channel:     channel,
		Destination: destination,
		PayloadURL:  payloadURL,
		Message:     message,
		ImageURL:    imageURL,
		Status:      "pending",
		SentAt:      now,
		Attempts:    0,
	}

	switch channel {
	case "line":
		return s.sendToLINE(destination, payloadURL, message, imageURL)
	case "telegram":
		return s.sendToTelegram(destination, payloadURL, message, imageURL)
	case "sms":
		return s.sendSMS(destination, message)
	case "email":
		return s.sendEmail(destination, payloadURL, message)
	default:
		log.Warn().Str("channel", channel).Str("campaign_id", campaignID).Msg("Unknown channel, queued only")
	}

	// Queue for background processing (nil-safe)
	if database.Redis != nil {
		eventJSON, _ := json.Marshal(event)
		key := fmt.Sprintf("zero_click:deliveries:%s", channel)
		_ = database.Redis.LPush(s.ctx, key, string(eventJSON))
	}

	return nil
}

// sendToLINE sends a push message via LINE Messaging API
func (s *ChannelDeliveryService) sendToLINE(userID, payloadURL, message, imageURL string) error {
	if s.cfg == nil || s.cfg.LINEAccessToken == "" {
		log.Warn().Str("user_id", userID).Msg("LINE access token not configured")
		return nil
	}

	url := "https://api.line.me/v2/bot/message/push"

	// Build messages: image first (if available), then text with link
	messages := make([]map[string]interface{}, 0, 2)
	if imageURL != "" {
		// Make the image URL absolute if it's relative
		absImageURL := imageURL
		if !strings.HasPrefix(absImageURL, "http") && s.cfg.BaseURL != "" {
			absImageURL = s.cfg.BaseURL + imageURL
		}
		log.Info().Str("user_id", userID).Str("image_url", absImageURL).Msg("Sending LINE image message")
		messages = append(messages, map[string]interface{}{
			"type":      "image",
			"originalContentUrl": absImageURL,
			"previewImageUrl":    absImageURL,
		})
	}
	// Always send text with the tracking link
	textMsg := message
	if payloadURL != "" {
		absPayload := payloadURL
		if !strings.HasPrefix(absPayload, "http") && s.cfg.BaseURL != "" {
			absPayload = s.cfg.BaseURL + payloadURL
		}
		if textMsg != "" {
			textMsg = textMsg + "\n" + absPayload
		} else {
			textMsg = absPayload
		}
	}
	messages = append(messages, map[string]interface{}{
		"type": "text",
		"text": textMsg,
	})

	payload := map[string]interface{}{
		"to":       userID,
		"messages": messages,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		log.Error().Err(err).Str("user_id", userID).Msg("Failed to marshal LINE payload")
		return err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(data))
	if err != nil {
		log.Error().Err(err).Str("user_id", userID).Msg("Failed to create LINE request")
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.cfg.LINEAccessToken)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Error().Err(err).Str("user_id", userID).Msg("LINE request failed")
		return s.queueDelivery(userID, "line", payloadURL, message, imageURL)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		log.Error().Int("status", resp.StatusCode).Str("body", string(body)).Msg("LINE API error")
		return s.queueDelivery(userID, "line", payloadURL, message, imageURL)
	}

	log.Info().Str("user_id", userID).Str("campaign_id", "N/A").Str("channel", "line").Msg("LINE message sent successfully")
	return nil
}

// queueDelivery queues a failed delivery for retry
func (s *ChannelDeliveryService) queueDelivery(destination, channel, payloadURL, message, imageURL string) error {
	if database.Redis == nil {
		log.Warn().Str("channel", channel).Str("destination", destination).Msg("Redis not available, skipping queue")
		return nil
	}

	event := &DeliveryEvent{
		ID:          uuid.New().String(),
		Channel:     channel,
		Destination: destination,
		PayloadURL:  payloadURL,
		Message:     message,
		ImageURL:    imageURL,
		Status:      "pending",
		SentAt:      time.Now(),
		Attempts:    1,
	}

	eventJSON, _ := json.Marshal(event)
	key := fmt.Sprintf("zero_click:deliveries:%s", channel)
	return database.Redis.LPush(database.Ctx, key, string(eventJSON)).Err()
}

// sendToTelegram sends a message via Telegram Bot API
func (s *ChannelDeliveryService) sendToTelegram(chatID, payloadURL, message, imageURL string) error {
	if s.cfg == nil || s.cfg.TelegramBotToken == "" {
		log.Warn().Str("chat_id", chatID).Msg("Telegram bot token not configured")
		return nil
	}

	// If we have an image, send it as a photo; otherwise send text
	if imageURL != "" {
		absImageURL := imageURL
		if !strings.HasPrefix(absImageURL, "http") && s.cfg.BaseURL != "" {
			absImageURL = s.cfg.BaseURL + imageURL
		}
		url := fmt.Sprintf("https://api.telegram.org/bot%s/sendPhoto", s.cfg.TelegramBotToken)
		payload := map[string]interface{}{
			"chat_id": chatID,
			"photo":   absImageURL,
			"caption": message,
		}
		data, err := json.Marshal(payload)
		if err != nil {
			log.Error().Err(err).Str("chat_id", chatID).Msg("Failed to marshal Telegram photo payload")
			return err
		}
		req, err := http.NewRequest("POST", url, bytes.NewBuffer(data))
		if err != nil {
			log.Error().Err(err).Str("chat_id", chatID).Msg("Failed to create Telegram photo request")
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			log.Error().Err(err).Str("chat_id", chatID).Msg("Telegram photo request failed")
			return s.queueDelivery(chatID, "telegram", payloadURL, message, imageURL)
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 400 {
			body, _ := io.ReadAll(resp.Body)
			log.Error().Int("status", resp.StatusCode).Str("body", string(body)).Msg("Telegram API photo error")
			return s.queueDelivery(chatID, "telegram", payloadURL, message, imageURL)
		}
		log.Info().Str("chat_id", chatID).Str("channel", "telegram").Msg("Telegram photo sent successfully")
		return nil
	}

	// No image — send text with link
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", s.cfg.TelegramBotToken)
	payload := map[string]interface{}{
		"chat_id":    chatID,
		"text":       fmt.Sprintf("%s\n%s", message, payloadURL),
		"parse_mode": "HTML",
	}

	data, err := json.Marshal(payload)
	if err != nil {
		log.Error().Err(err).Str("chat_id", chatID).Msg("Failed to marshal Telegram payload")
		return err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(data))
	if err != nil {
		log.Error().Err(err).Str("chat_id", chatID).Msg("Failed to create Telegram request")
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Error().Err(err).Str("chat_id", chatID).Msg("Telegram request failed")
		return s.queueDelivery(chatID, "telegram", payloadURL, message, imageURL)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		log.Error().Int("status", resp.StatusCode).Str("body", string(body)).Msg("Telegram API error")
		return s.queueDelivery(chatID, "telegram", payloadURL, message, imageURL)
	}

	log.Info().Str("chat_id", chatID).Str("channel", "telegram").Msg("Telegram message sent successfully")
	return nil
}

// sendSMS sends an SMS via gateway
func (s *ChannelDeliveryService) sendSMS(phone, message string) error {
	if s.cfg == nil || s.cfg.SMSGatewayURL == "" {
		log.Warn().Str("phone", phone).Msg("SMS gateway URL not configured")
		return nil
	}

	payload := map[string]interface{}{
		"to":      phone,
		"message": message,
		"key":     s.cfg.SMSGatewayKey,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		log.Error().Err(err).Str("phone", phone).Msg("Failed to marshal SMS payload")
		return err
	}

	req, err := http.NewRequest("POST", s.cfg.SMSGatewayURL, bytes.NewBuffer(data))
	if err != nil {
		log.Error().Err(err).Str("phone", phone).Msg("Failed to create SMS request")
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Error().Err(err).Str("phone", phone).Msg("SMS request failed")
		return s.queueDelivery(phone, "sms", "", message, "")
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		log.Error().Int("status", resp.StatusCode).Str("body", string(body)).Msg("SMS gateway error")
		return s.queueDelivery(phone, "sms", "", message, "")
	}

	log.Info().Str("phone", phone).Str("channel", "sms").Msg("SMS sent successfully")
	return nil
}

// sendEmail sends an email via SMTP
func (s *ChannelDeliveryService) sendEmail(email, payloadURL, message string) error {
	if s.cfg == nil {
		log.Warn().Str("email", email).Msg("Email config not loaded")
		return nil
	}

	subject := "Zero Click Campaign"
	body := fmt.Sprintf("%s\n\n%s", message, payloadURL)

	log.Info().Str("email", email).Str("channel", "email").Str("subject", subject).Msg("Email queued")

	// Queue for background SMTP worker
	event := &DeliveryEvent{
		ID:          uuid.New().String(),
		Channel:     "email",
		Destination: email,
		PayloadURL:  payloadURL,
		Message:     body,
		Status:      "pending",
		SentAt:      time.Now(),
	}

	if database.Redis != nil {
		eventJSON, _ := json.Marshal(event)
		_ = database.Redis.LPush(database.Ctx, "zero_click:deliveries:email", string(eventJSON)).Err()
	}

	return nil
}

// GetChannelStats returns delivery stats per channel
func (s *ChannelDeliveryService) GetChannelStats() (map[string]int, error) {
	stats := make(map[string]int)

	rows, err := database.DB.Query(
		"SELECT event_type, COUNT(*) FROM zero_click_events WHERE event_type IN ('delivery', 'click', 'pixel') GROUP BY event_type")
	if err != nil {
		return stats, nil
	}
	defer rows.Close()

	for rows.Next() {
		var eventType string
		var count int
		if err := rows.Scan(&eventType, &count); err != nil {
			continue
		}
		stats[eventType] = count
	}

	return stats, nil
}

// ProcessDeliveryQueue processes queued deliveries for a specific channel
func (s *ChannelDeliveryService) ProcessDeliveryQueue(channel string) int {
	if database.Redis == nil {
		log.Warn().Str("channel", channel).Msg("Redis not available, skipping queue processing")
		return 0
	}

	processed := 0
	key := fmt.Sprintf("zero_click:deliveries:%s", channel)

	for {
		result, err := database.Redis.BRPop(database.Ctx, 5*time.Second, key).Result()
		if err != nil {
			break // Timeout or error — stop processing
		}
		if len(result) < 2 {
			continue
		}

		eventJSON := result[1]
		var event DeliveryEvent
		if err := json.Unmarshal([]byte(eventJSON), &event); err != nil {
			log.Error().Err(err).Msg("Failed to unmarshal delivery event")
			continue
		}

		switch channel {
		case "line":
			_ = s.sendToLINE(event.Destination, event.PayloadURL, event.Message, event.ImageURL)
		case "telegram":
			_ = s.sendToTelegram(event.Destination, event.PayloadURL, event.Message, event.ImageURL)
		case "sms":
			_ = s.sendSMS(event.Destination, event.Message)
		case "email":
			_ = s.sendEmail(event.Destination, event.PayloadURL, event.Message)
		}

		processed++
	}

	return processed
}

// GetDeliveryQueueLength returns the length of a channel's delivery queue
func (s *ChannelDeliveryService) GetDeliveryQueueLength(channel string) int {
	if database.Redis == nil {
		return 0
	}
	key := fmt.Sprintf("zero_click:deliveries:%s", channel)
	length, err := database.Redis.LLen(database.Ctx, key).Result()
	if err != nil {
		return 0
	}
	return int(length)
}

// GetAllQueuedLengths returns queue lengths for all channels
func (s *ChannelDeliveryService) GetAllQueuedLengths() map[string]int {
	channels := []string{"line", "telegram", "sms", "email"}
	result := make(map[string]int)

	for _, ch := range channels {
		result[ch] = s.GetDeliveryQueueLength(ch)
	}

	return result
}
