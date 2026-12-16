package services

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"spider-bot/internal/database"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// LineBotService handles LINE Bot API interactions
type LineBotService struct {
	cfg        *LineBotConfig
	ctx        context.Context
	httpClient *http.Client
}

// LineBotConfig holds LINE Bot configuration
type LineBotConfig struct {
	ChannelID     string
	ChannelSecret string
	AccessToken   string
	LIFFID        string
}

// NewLineBotService creates a LINE Bot service
func NewLineBotService(channelID, channelSecret, accessToken, liffID string) *LineBotService {
	return &LineBotService{
		cfg: &LineBotConfig{
			ChannelID:     channelID,
			ChannelSecret: channelSecret,
			AccessToken:   accessToken,
			LIFFID:        liffID,
		},
		ctx:        context.Background(),
		httpClient: &http.Client{Timeout: 15 * time.Second},
	}
}

// LineWebhookPayload represents the incoming LINE webhook payload
type LineWebhookPayload struct {
	Events []LineWebhookEvent `json:"events"`
}

// LineWebhookEvent represents a single LINE webhook event
type LineWebhookEvent struct {
	Type           string      `json:"type"`
	Message        LineMessage `json:"message,omitempty"`
	Source         LineSource  `json:"source"`
	Timestamp      int64       `json:"timestamp"`
	WebhookEventID string      `json:"webhookEventId"`
}

// LineMessage represents a message in a LINE event
type LineMessage struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Text      string `json:"text,omitempty"`
	StickerID string `json:"stickerId,omitempty"`
	Emoji     []struct {
		Index     int    `json:"index"`
		ProductID string `json:"productId"`
		EmojiID   string `json:"emojiId"`
		Label     string `json:"label"`
	} `json:"emoji,omitempty"`
}

// LineSource represents the source of a LINE event
type LineSource struct {
	Type       string `json:"type"`
	GroupID    string `json:"groupId,omitempty"`
	SourceType string `json:"sourceType,omitempty"`
	UserID     string `json:"userId,omitempty"`
	RoomID     string `json:"roomId,omitempty"`
}

// LineReplyPayload represents a reply message payload
type LineReplyPayload struct {
	ReplyID  string             `json:"replyToken"`
	Messages []LineReplyMessage `json:"messages"`
}

// LineReplyMessage represents a reply message
type LineReplyMessage struct {
	Type         string                 `json:"type"`
	Text         string                 `json:"text,omitempty"`
	Thumbnail    string                 `json:"thumbnailUrl,omitempty"`
	Title        string                 `json:"title,omitempty"`
	AltText      string                 `json:"altText,omitempty"`
	Template     map[string]interface{} `json:"template,omitempty"`
	QuickReplies []QuickReplyItem       `json:"quickReplies,omitempty"`
}

// QuickReplyItem represents a quick reply item
type QuickReplyItem struct {
	ItemType string           `json:"type"`
	Action   QuickReplyAction `json:"action"`
}

// QuickReplyAction represents a quick reply action
type QuickReplyAction struct {
	Type    string   `json:"type"`
	Label   string   `json:"label"`
	Data    string   `json:"data"`
	URI     string   `json:"uri"`
	Actions []Action `json:"actions,omitempty"`
}

// Action represents a quick reply action
type Action struct {
	Type  string `json:"type"`
	Label string `json:"label"`
	Data  string `json:"data"`
	URI   string `json:"uri"`
}

// LinePushPayload represents a push message payload
type LinePushPayload struct {
	To       string             `json:"to"`
	Messages []LineReplyMessage `json:"messages"`
}

// LineRichMenuPayload represents a rich menu payload
type LineRichMenuPayload struct {
	RichMenuID string `json:"richmenuId"`
}

// HandleWebhook processes incoming LINE webhook events
func (s *LineBotService) HandleWebhook(body []byte) (*LineWebhookPayload, error) {
	var payload LineWebhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("failed to parse LINE webhook: %w", err)
	}

	for _, event := range payload.Events {
		switch event.Type {
		case "message":
			s.handleMessageEvent(event)
		case "follow":
			s.handleFollowEvent(event)
		case "unfollow":
			log.Info().Str("user_id", event.Source.UserID).Msg("Unfollowed")
		case "join":
			log.Info().Str("group_id", event.Source.GroupID).Msg("Joined group")
		case "leave":
			log.Info().Str("group_id", event.Source.GroupID).Msg("Left group")
		default:
			log.Debug().Str("event_type", event.Type).Msg("Unhandled LINE event")
		}
	}

	return &payload, nil
}

// handleMessageEvent processes message events (text, sticker, etc.)
func (s *LineBotService) handleMessageEvent(event LineWebhookEvent) {
	msg := event.Message

	switch msg.Type {
	case "text":
		s.handleTextMessage(event.Source.UserID, msg.Text)
	case "sticker":
		log.Info().Str("sticker_id", msg.StickerID).Msg("Sticker received")
	default:
		log.Debug().Str("message_type", msg.Type).Msg("Unhandled message type")
	}
}

// handleTextMessage processes text messages from users
func (s *LineBotService) handleTextMessage(lineID, text string) {
	if lineID == "" {
		return
	}

	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	log.Info().Str("user_id", lineID).Str("message", text).Msg("Text message received")

	// A six-digit code links this LINE account to the panel user who generated it.
	// Checked before the command switch so a code is never mistaken for a command.
	if len(text) == 6 && isAllDigits(text) {
		if userID, ok := NewLineLinkService().Redeem(text, lineID); ok {
			s.sendText(lineID,
				"เชื่อมต่อบัญชีสำเร็จ ✅\n\n"+
					"จากนี้รายงานผลจากระบบจะส่งมาที่ LINE นี้\n"+
					"บัญชี: "+userID)
			return
		}
	}

	// Match command patterns
	switch text {
	case "เมนู", "menu", "Main Menu":
		s.sendRichMenuMenu(lineID)
	case "สมัคร", "สมัครสมาชิก", "register":
		s.handleRegister(lineID)
	case "ต่ออายุ", "renew", " renew":
		s.handleRenew(lineID)
	case "ย้าย LINE", "ย้ายบัญชี", "transfer":
		s.handleTransferLine(lineID)
	case "คู่มือ", "help", "คู่มือการใช้งาน":
		s.handleHelp(lineID)
	default:
		// Check if it's a campaign response (e.g., entering campaign code)
		s.handleCampaignResponse(lineID, text)
	}
}

// handleRegister processes registration flow
func (s *LineBotService) handleRegister(lineID string) {
	// Check if user already exists
	var existingLineID string
	err := database.DB.QueryRow(
		"SELECT line_id FROM users WHERE line_id = ?", lineID).Scan(&existingLineID)

	if err == nil && existingLineID != "" {
		s.sendText(lineID, "คุณสมาชิกอยู่แล้ว! 🎣\n\n📋 ใช้งานเมนูด้านล่างเพื่อเข้าถึงฟีเจอร์ต่างๆ\n\n"+
			"• Phishing — สร้างลิงก์ลวง\n"+
			"• Zero Click — ส่งภาพลวง\n"+
			"• MobiLocate — ติดตาม GPS\n"+
			"• คู่มือ — วิธีใช้งาน")
		return
	}

	s.sendText(lineID, "📝 สมัครสมาชิก SPIDER-BOT v5\n\n"+
		"กรุณากรอกข้อมูลดังนี้:\n\n"+
		"1. ชื่อ-สกุล\n"+
		"2. เบอร์โทรศัพท์\n"+
		"3. อีเมล (ถ้ามี)\n\n"+
		"หรือพิมพ์ \"ยกเลิก\" เพื่อออก")

	// Store registration intent in temporary storage
	_ = lineID // In production, use Redis or temp table
}

// handleRenew processes renewal flow
func (s *LineBotService) handleRenew(lineID string) {
	s.sendText(lineID, "💳 ต่ออายุสมาชิก\n\n"+
		"เลือกระยะเวลาที่ต้องการต่ออายุ:\n\n"+
		"• 1 เดือน — ฿300\n"+
		"• 3 เดือน — ฿800 (ประหยัด ฿100)\n"+
		"• 6 เดือน — ฿1,500 (ประหยัด ฿300)\n"+
		"• 12 เดือน — ฿2,500 (ประหยัด ฿1,100)\n\n"+
		"กรุณาโอนเงินและแนบสลิป\n"+
		"หรือพิมพ์ \"ยกเลิก\" เพื่อออก")
}

// handleTransferLine processes LINE account transfer
func (s *LineBotService) handleTransferLine(lineID string) {
	// Generate transfer code
	code := generateTransferCode()

	s.sendText(lineID, "🔄 ย้าย LINE บัญชี\n\n"+
		"รหัสยืนยัน: "+code+"\n\n"+
		"• สแกน QR Code หรือกรอกรหัส 8 หลักในเครื่องใหม่\n"+
		"• รหัสนี้ใช้งานได้ภายใน 15 นาที\n"+
		"• ใช้งานได้เพียงครั้งเดียว\n\n"+
		"หรือพิมพ์ \"ยกเลิก\" เพื่อออก")
}

// handleHelp displays help menu
func (s *LineBotService) handleHelp(lineID string) {
	s.sendText(lineID, "📖 คู่มือการใช้งาน SPIDER-BOT v5\n\n"+
		"🎣 Phishing — สร้างลิงก์ลวงสำหรับเก็บข้อมูล\n"+
		"• เลือกเทมเพลต → สร้างแคมเปญ → ส่งลิงก์\n"+
		"• ผลลัพธ์: HIT (เปิดลิงก์), PIXEL (โหลดภาพ), GPS (พิกัด)\n\n"+
		"🕸️ Zero Click — ส่งภาพลวงโดยไม่ต้องแตะ\n"+
		"• เลือกภาพ → ส่งผ่าน LINE/SMS/Telegram\n"+
		"• ผลลัพธ์: Pixel Read, Click, Share\n\n"+
		"📍 MobiLocate — ติดตาม GPS\n"+
		"• ดาวน์โหลด APK → เชื่อมเครื่อง → ติดตามตำแหน่ง\n"+
		"• ตั้ง Geofence แจ้งเตือนเมื่อเข้า/ออกเขต\n\n"+
		"📊 Analytics — ดูผลสถิติ\n"+
		"• คลิกทั้งหมด, ข้อมูลที่เก็บ, อัตราการแปลง\n\n"+
		"👤 พิมพ์ \"เมนู\" กลับไปเมนูหลัก")
}

// handleCampaignResponse handles responses related to campaigns
func (s *LineBotService) handleCampaignResponse(lineID, text string) {
	// Check if message matches a campaign pattern
	// This could be used for: entering a code, confirming a campaign, etc.
	_ = lineID
	_ = text
}

// sendRichMenuMenu sends a rich menu prompt
func (s *LineBotService) sendRichMenuMenu(lineID string) {
	s.sendText(lineID, "🕷️ SPIDER-BOT v5 Menu\n\n"+
		"📌 เมนูหลัก\n\n"+
		"1. 🎣 Phishing — สร้างแคมเปญ\n"+
		"2. 🕸️ Zero Click — ส่งภาพลวง\n"+
		"3. 📍 MobiLocate — ติดตาม GPS\n"+
		"4. 📊 Analytics — ดูสถิติ\n"+
		"5. 📋 คู่มือ — วิธีใช้งาน\n\n"+
		"🔗 หรือใช้งานผ่าน Web App: "+s.generateLIFFURL())
}

// handleFollowEvent handles follow events
func (s *LineBotService) handleFollowEvent(event LineWebhookEvent) {
	if event.Source.UserID == "" {
		return
	}

	s.sendText(event.Source.UserID,
		"ยินดีต้อนรับสู่ SPIDER-BOT v5! 🕷️\n\n"+
			"คุณสามารถใช้ฟีเจอร์ต่างๆ ได้ดังนี้:\n\n"+
			"🎣 สร้างแคมเปญ Phishing\n"+
			"🕸️ ส่งภาพ Zero Click\n"+
			"📍 ติดตามตำแหน่ง GPS\n\n"+
			"พิมพ์ \"เมนู\" เพื่อดูเมนูหลัก หรือ \"คู่มือ\" สำหรับวิธีใช้งาน")

	// Register user if not exists
	var count int
	database.DB.QueryRow("SELECT COUNT(*) FROM users WHERE line_id = ?", event.Source.UserID).Scan(&count)
	if count == 0 {
		userUUID := uuid.New()
		_, err := database.DB.Exec(
			`INSERT INTO users (id, name, phone, email, username, password_hash, line_id, role, status, created_at, updated_at)
			 VALUES (?, 'LINE User', '', '', ?, 'default', ?, 'operator', 'active', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
			userUUID.String(), "line_"+event.Source.UserID, event.Source.UserID)
		if err != nil {
			log.Error().Err(err).Str("line_id", event.Source.UserID).Msg("Failed to register user")
		} else {
			log.Info().Str("line_id", event.Source.UserID).Msg("Auto-registered user")
		}
	}
}

// ==================== LINE API Methods ====================

// sendText sends a text message via LINE Push API
func (s *LineBotService) sendText(userID, message string) error {
	if s.cfg.AccessToken == "" {
		log.Warn().Msg("LINE access token not configured")
		return fmt.Errorf("LINE access token not configured")
	}

	payload := LinePushPayload{
		To: userID,
		Messages: []LineReplyMessage{
			{
				Type: "text",
				Text: message,
			},
		},
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequest("POST", "https://api.line.me/v2/bot/message/push", bytes.NewBuffer(data))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.cfg.AccessToken)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		errResp := make(map[string]interface{})
		json.NewDecoder(resp.Body).Decode(&errResp)
		log.Error().
			Int("status", resp.StatusCode).
			Any("error_response", errResp).
			Str("user_id", userID).
			Msg("LINE API error")
		return fmt.Errorf("LINE API error: status=%d", resp.StatusCode)
	}

	log.Info().Str("user_id", userID).Msg("LINE push sent")
	return nil
}

// sendTextWithQuickReply sends a text message with quick reply buttons
func (s *LineBotService) sendTextWithQuickReply(userID, message string, quickReplies []Action) error {
	if s.cfg.AccessToken == "" {
		return fmt.Errorf("LINE access token not configured")
	}

	items := make([]QuickReplyItem, len(quickReplies))
	for i, a := range quickReplies {
		items[i] = QuickReplyItem{
			ItemType: "button",
			Action: QuickReplyAction{
				Type:  a.Type,
				Label: a.Label,
				Data:  a.Data,
				URI:   a.URI,
			},
		}
	}

	payload := LinePushPayload{
		To: userID,
		Messages: []LineReplyMessage{
			{
				Type:         "text",
				Text:         message,
				QuickReplies: items,
			},
		},
	}

	return s.sendJSON("https://api.line.me/v2/bot/message/push", payload)
}

// SendTemplateMessage sends a template message
func (s *LineBotService) SendTemplateMessage(userID, templateName, text string, actions []Action) error {
	if s.cfg.AccessToken == "" {
		return fmt.Errorf("LINE access token not configured")
	}

	payload := LinePushPayload{
		To: userID,
		Messages: []LineReplyMessage{
			{
				Type:    "template",
				AltText: text,
				Template: map[string]interface{}{
					"type":         templateName,
					"thumbnailURL": "",
					"title":        "",
					"text":         text,
					"actions":      actions,
				},
			},
		},
	}

	return s.sendJSON("https://api.line.me/v2/bot/message/push", payload)
}

// SendPushMessage sends a push message to a specific user
func (s *LineBotService) SendPushMessage(userID string, messages []LineReplyMessage) error {
	payload := LinePushPayload{
		To:       userID,
		Messages: messages,
	}
	return s.sendJSON("https://api.line.me/v2/bot/message/push", payload)
}

// sendReplyMessage sends a reply message (for webhook events)
func (s *LineBotService) sendReplyMessage(replyToken string, messages []LineReplyMessage) error {
	if replyToken == "" {
		return fmt.Errorf("empty reply token")
	}

	payload := LineReplyPayload{
		ReplyID:  replyToken,
		Messages: messages,
	}
	return s.sendJSON("https://api.line.me/v2/bot/message/reply", payload)
}

// sendJSON is a helper to send JSON to LINE API
func (s *LineBotService) sendJSON(url string, payload interface{}) error {
	if s.cfg.AccessToken == "" {
		return fmt.Errorf("LINE access token not configured")
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(data))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.cfg.AccessToken)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		errResp := make(map[string]interface{})
		json.NewDecoder(resp.Body).Decode(&errResp)
		log.Error().Int("status", resp.StatusCode).Any("error", errResp).Msg("LINE API error")
		return fmt.Errorf("LINE API error: status=%d", resp.StatusCode)
	}

	return nil
}

// GetProfile gets user profile by user ID
func (s *LineBotService) GetProfile(lineUserID string) (*UserProfile, error) {
	if s.cfg.AccessToken == "" {
		return nil, fmt.Errorf("LINE access token not configured")
	}

	req, err := http.NewRequest("GET",
		"https://api.line.me/v2/bot/profile/"+lineUserID, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+s.cfg.AccessToken)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("LINE API error: status=%d", resp.StatusCode)
	}

	var profile UserProfile
	if err := json.NewDecoder(resp.Body).Decode(&profile); err != nil {
		return nil, err
	}

	return &profile, nil
}

// UserProfile represents a LINE user profile
type UserProfile struct {
	UserID      string `json:"userId"`
	DisplayName string `json:"displayName"`
	PictureURL  string `json:"pictureUrl"`
}

// ==================== Helpers ====================

func generateTransferCode() string {
	// Generate 8-character alphanumeric code
	u := uuid.New()
	b := u[:4]
	code := ""
	for _, c := range b {
		code += fmt.Sprintf("%02X", c)
	}
	return code
}

func (s *LineBotService) generateLIFFURL() string {
	// The LIFF URL is the gateway LINE opens with the member route already set;
	// a bare /liff path is not served by the SPA and returned 404.
	if s != nil && s.cfg != nil && s.cfg.LIFFID != "" {
		return "https://liff.line.me/" + s.cfg.LIFFID + "/member"
	}
	return "https://id-verifyth.com/app/member"
}

func convertActionsToQuickReplyItems(actions []Action) []struct {
	ItemType string `json:"type"`
	Action   struct {
		Type  string `json:"type"`
		Label string `json:"label"`
		Data  string `json:"action"`
		URI   string `json:"uri"`
	} `json:"action"`
} {
	items := make([]struct {
		ItemType string `json:"type"`
		Action   struct {
			Type  string `json:"type"`
			Label string `json:"label"`
			Data  string `json:"action"`
			URI   string `json:"uri"`
		} `json:"action"`
	}, len(actions))

	for i, a := range actions {
		items[i].ItemType = "button"
		items[i].Action.Type = a.Type
		items[i].Action.Label = a.Label
		items[i].Action.Data = a.Data
		items[i].Action.URI = a.URI
	}

	return items
}

// ReplyText is a convenience method to send text reply from webhook events
func (s *LineBotService) ReplyText(replyToken, text string) error {
	return s.sendReplyMessage(replyToken, []LineReplyMessage{
		{Type: "text", Text: text},
	})
}

// GetAccessToken returns the LINE access token
func (s *LineBotService) GetAccessToken() string {
	if s.cfg != nil {
		return s.cfg.AccessToken
	}
	return ""
}

// GetLIFFID returns the LIFF ID
func (s *LineBotService) GetLIFFID() string {
	if s.cfg != nil {
		return s.cfg.LIFFID
	}
	return ""
}

// GetChannelID returns the LINE channel ID
func (s *LineBotService) GetChannelID() string {
	if s.cfg != nil {
		return s.cfg.ChannelID
	}
	return ""
}

// GetLineIDFromDatabase looks up a LINE ID for a user by user ID
func (s *LineBotService) GetLineIDFromDatabase(userID string) string {
	var lineID string
	err := database.DB.QueryRow("SELECT line_id FROM users WHERE id = ?", userID).Scan(&lineID)
	if err != nil {
		return ""
	}
	return lineID
}

// SendHitNotificationToUser sends a HIT notification to a LINE user
func (s *LineBotService) SendHitNotificationToUser(lineID, campaignName, ipAddr, device, osStr, lat, lng, accuracy string) error {
	message := "🎣 HIT: " + campaignName + "\n\n" +
		"📱 อุปกรณ์: " + osStr + " / " + device + "\n" +
		"🌐 IP: " + ipAddr + "\n"
	if lat != "" && lng != "" {
		message += "📍 GPS: " + lat + ", " + lng + " (±" + accuracy + " ม.)\n"
	}
	message += "⏰ เวลา: " + time.Now().Format("2006-01-02 15:04:05")

	return s.SendPushMessage(lineID, []LineReplyMessage{
		{Type: "text", Text: message},
	})
}

// VerifySignature validates the X-Line-Signature header.
//
// LINE signs the raw request body with HMAC-SHA256 using the channel secret and
// sends the base64 digest in X-Line-Signature. Without this check anybody can
// POST fake events to the webhook endpoint.
func (s *LineBotService) VerifySignature(body []byte, signature string) bool {
	if s == nil || s.cfg == nil || s.cfg.ChannelSecret == "" || signature == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(s.cfg.ChannelSecret))
	mac.Write(body)
	expected := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	// Constant-time comparison to avoid leaking the digest through timing.
	return hmac.Equal([]byte(expected), []byte(signature))
}

// isAllDigits reports whether every rune is an ASCII digit, so a linking code is
// not confused with ordinary chat text.
func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
