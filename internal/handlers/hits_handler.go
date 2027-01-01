package handlers

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"spider-bot/internal/database"
	"spider-bot/internal/services"

	"github.com/gofiber/fiber/v3"
)

// Hits and their OSINT.
//
// Until now the only place an operator could read a capture was the LINE message.
// The panel could show totals but not the records themselves, so anything older
// than the chat history was effectively lost to whoever was looking at the panel.
//
// This exposes the same intelligence the report prints, structured: a list for
// scanning, and a detail view for one hit.
type HitsHandler struct {
	notifications *services.NotificationService
	signer        *services.Signer
}

func NewHitsHandler(n *services.NotificationService, signer *services.Signer) *HitsHandler {
	return &HitsHandler{notifications: n, signer: signer}
}

// HitRow is one row in the list: enough to decide whether to open it.
type HitRow struct {
	ID          string  `json:"id"`
	CampaignID  string  `json:"campaign_id"`
	Campaign    string  `json:"campaign"`
	IP          string  `json:"ip"`
	Port        int     `json:"client_port"`
	City        string  `json:"city"`
	Region      string  `json:"region"`
	Country     string  `json:"country"`
	ISP         string  `json:"isp"`
	Model       string  `json:"model"`
	OS          string  `json:"os"`
	Browser     string  `json:"browser"`
	HasGPS      bool    `json:"has_gps"`
	Lat         float64 `json:"lat"`
	Lng         float64 `json:"lng"`
	Accuracy    float64 `json:"accuracy"`
	HasCamera   bool    `json:"has_camera"`
	HasForm     bool    `json:"has_form"`
	BotDetected bool    `json:"bot_detected"`
	Address     string  `json:"address"`
	Trust       int     `json:"trust_score"`
	CreatedAt   string  `json:"created_at"`
}

// ListHits returns recent captures, newest first.
func (h *HitsHandler) ListHits(c fiber.Ctx) error {
	limit := 100
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 500 {
			limit = n
		}
	}
	offset := 0
	if v := c.Query("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = n
		}
	}

	filters := []string{"1=1"}
	args := []interface{}{}
	if cid := strings.TrimSpace(c.Query("campaign_id")); cid != "" {
		filters = append(filters, "d.campaign_id = ?")
		args = append(args, cid)
	}
	// A record is worth listing only once something was captured from it.
	filters = append(filters,
		"(COALESCE(CAST(d.gps_data AS TEXT), '{}') NOT IN ('{}','') OR "+
			"COALESCE(CAST(d.device_info AS TEXT), '{}') NOT LIKE '%\"type\":\"unknown\"%' OR "+
			"COALESCE(d.form_data,'') <> '' OR "+
			"COALESCE(CAST(d.camera_data AS TEXT), '{}') NOT IN ('{}',''))")

	where := strings.Join(filters, " AND ")

	var total int
	_ = database.DB.QueryRow(
		"SELECT COUNT(*) FROM data_records d WHERE "+where, args...).Scan(&total)

	query := `SELECT CAST(d.id AS TEXT), COALESCE(CAST(d.campaign_id AS TEXT), ''),
	                 COALESCE(c.name, ''), COALESCE(CAST(d.ip_address AS TEXT), ''),
	                 COALESCE(d.client_port, 0),
	                 COALESCE(CAST(d.device_info AS TEXT), '{}'),
	                 COALESCE(CAST(d.location AS TEXT), '{}'),
	                 COALESCE(CAST(d.gps_data AS TEXT), '{}'),
	                 COALESCE(CAST(d.camera_data AS TEXT), '{}'),
	                 COALESCE(d.form_data, ''),
	                 COALESCE(d.osint_address, ''),
	                 COALESCE(d.trust_score, 0),
	                 COALESCE(d.bot_detected, 0),
	                 CAST(d.created_at AS TEXT)
	            FROM data_records d
	            LEFT JOIN campaigns c ON c.id = d.campaign_id
	           WHERE ` + where + `
	           ORDER BY d.created_at DESC LIMIT ? OFFSET ?`

	rows, err := database.DB.Query(query, append(args, limit, offset)...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false, "error": err.Error(),
		})
	}
	defer rows.Close()

	out := make([]HitRow, 0, limit)
	for rows.Next() {
		var r HitRow
		var deviceJSON, locJSON, gpsJSON, camJSON, formData, createdAt string
		var botDetected int
		if rows.Scan(&r.ID, &r.CampaignID, &r.Campaign, &r.IP, &r.Port,
			&deviceJSON, &locJSON, &gpsJSON, &camJSON, &formData,
			&r.Address, &r.Trust, &botDetected, &createdAt) != nil {
			continue
		}
		r.BotDetected = botDetected == 1

		r.IP = cleanIP(r.IP)

		var dev, loc, gps map[string]interface{}
		_ = json.Unmarshal([]byte(deviceJSON), &dev)
		_ = json.Unmarshal([]byte(locJSON), &loc)
		_ = json.Unmarshal([]byte(gpsJSON), &gps)

		r.Model = mapText(dev, "model")
		r.OS = mapText(dev, "os")
		r.Browser = mapText(dev, "browser")
		r.City = mapText(loc, "city")
		r.Region = mapText(loc, "region")
		r.Country = mapText(loc, "country")
		r.ISP = mapText(loc, "isp")

		r.Lat = mapFloat(gps, "lat")
		r.Lng = mapFloat(gps, "lng")
		r.Accuracy = mapFloat(gps, "accuracy")
		r.HasGPS = r.Lat != 0 || r.Lng != 0

		r.HasCamera = strings.Contains(camJSON, "_url")
		r.HasForm = strings.TrimSpace(formData) != "" && formData != "{}"

		if t := parseStoredTime(createdAt); !t.IsZero() {
			r.CreatedAt = t.In(time.FixedZone("ICT", 7*3600)).Format("02/01/2006 15:04")
		}
		out = append(out, r)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"records": out,
			"total":   total,
			"limit":   limit,
			"offset":  offset,
		},
	})
}

// HitDetail returns the full OSINT for one hit.
//
// It reuses the report builder's inputs rather than duplicating the SQL: the same
// fields the LINE message shows are what an operator expects to find here, and two
// divergent copies of that query would drift apart.
func (h *HitsHandler) HitDetail(c fiber.Ctx) error {
	id := c.Params("id")
	if strings.TrimSpace(id) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "error": "missing id"})
	}

	var (
		campaignName, ipStr, ua, deviceJSON, locJSON, gpsJSON, camJSON, formData string
		osintAddr, lang, tz, webrtc, createdAt                                   string
		interactionData, environmentData                                         string
		port, trust, touch, botDetected                                          int
	)
	err := database.DB.QueryRow(
		`SELECT COALESCE(c.name, ''), COALESCE(CAST(d.ip_address AS TEXT), ''),
		        COALESCE(d.user_agent, ''), COALESCE(CAST(d.device_info AS TEXT), '{}'),
		        COALESCE(CAST(d.location AS TEXT), '{}'), COALESCE(CAST(d.gps_data AS TEXT), '{}'),
		        COALESCE(CAST(d.camera_data AS TEXT), '{}'), COALESCE(d.form_data, ''),
		        COALESCE(d.osint_address, ''), COALESCE(d.language, ''), COALESCE(d.timezone, ''),
		        COALESCE(CAST(d.webrtc_leak AS TEXT), ''), CAST(d.created_at AS TEXT),
		        COALESCE(d.client_port, 0), COALESCE(d.trust_score, 0),
		        COALESCE(CAST(d.touch_enabled AS INTEGER), 0),
		        COALESCE(d.bot_detected, 0), COALESCE(d.interaction_data, ''),
		        COALESCE(d.environment_data, '')
		   FROM data_records d
		   LEFT JOIN campaigns c ON c.id = d.campaign_id
		  WHERE d.id = ?`, id,
	).Scan(&campaignName, &ipStr, &ua, &deviceJSON, &locJSON, &gpsJSON, &camJSON,
		&formData, &osintAddr, &lang, &tz, &webrtc, &createdAt, &port, &trust, &touch,
		&botDetected, &interactionData, &environmentData)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false, "error": "record not found",
		})
	}

	ipStr = cleanIP(ipStr)

	var dev, loc, gps, cam map[string]interface{}
	_ = json.Unmarshal([]byte(deviceJSON), &dev)
	_ = json.Unmarshal([]byte(locJSON), &loc)
	_ = json.Unmarshal([]byte(gpsJSON), &gps)
	_ = json.Unmarshal([]byte(camJSON), &cam)

	// The intelligence lines are produced by the same helpers the report uses, so
	// the panel and the LINE message cannot disagree.
	detail := fiber.Map{
		"id":               id,
		"campaign":         campaignName,
		"ip":               ipStr,
		"client_port":      port,
		"user_agent":       ua,
		"language":         lang,
		"timezone":         tz,
		"webrtc_leak":      webrtc,
		"trust_score":      trust,
		"touch":            touch == 1,
		"bot_detected":     botDetected == 1,
		"interaction_data": interactionData,
		"environment_data": environmentData,
		"created_at":       createdAt,
		"device":           dev,
		"location":         loc,
		"gps":              gps,
		"camera":           cam,
		"form_data":        formData,
		"address":          osintAddr,
	}

	// Enrich with the readable OSINT the report prints.
	phoneRaw := services.PhoneFromForm(formData)
	phone := services.PhoneIntelOf(phoneRaw)
	link := services.EntityLinkFor(id, campaignIDOf(id), ipStr, deviceJSON, formData)
	profile := services.ActivityProfileFor(id, campaignIDOf(id), deviceJSON)

	osintView := fiber.Map{
		"phone_number":  phone.Normalized,
		"phone_kind":    phone.Kind,
		"phone_carrier": phone.Carrier,
		"phone_note":    phone.Note,
		"entity":        link.Lines(),
		"profile":       profile.Lines(),
	}
	if email := services.EmailFromForm(formData); email != "" {
		e := services.AnalyzeEmail(email, false)
		osintView["email"] = email
		osintView["email_note"] = e.Note
		osintView["email_disposable"] = e.Disposable
		osintView["email_role"] = e.Role
	}
	detail["osint"] = osintView

	if h.signer != nil {
		detail["map_url"] = h.signer.MapURLFor(id)
		detail["map_expires"] = h.signer.Expiry().UTC().Format(time.RFC3339)
	}

	return c.JSON(fiber.Map{"success": true, "data": detail})
}

// campaignIDOf looks up the campaign for a record so enrichment can compare within
// it.
func campaignIDOf(recordID string) string {
	var cid string
	_ = database.DB.QueryRow(
		"SELECT COALESCE(CAST(campaign_id AS TEXT), '') FROM data_records WHERE id = ?",
		recordID).Scan(&cid)
	return cid
}

// phoneFromFormJSON reads the phone field out of a captured form.
func phoneFromFormJSON(formData string) string {
	if !strings.Contains(formData, "phone") && !strings.Contains(formData, "tel") {
		return ""
	}
	for _, key := range []string{`"phone":"`, `"tel":"`, `"mobile":"`} {
		idx := strings.Index(formData, key)
		if idx < 0 {
			continue
		}
		rest := formData[idx+len(key):]
		if end := strings.Index(rest, `"`); end > 0 {
			return rest[:end]
		}
	}
	return ""
}

// emailFromFormJSON reads the email field out of a captured form.
func emailFromFormJSON(formData string) string {
	if !strings.Contains(formData, "mail") {
		return ""
	}
	for _, key := range []string{`"email":"`, `"e-mail":"`, `"mail":"`} {
		idx := strings.Index(formData, key)
		if idx < 0 {
			continue
		}
		rest := formData[idx+len(key):]
		if end := strings.Index(rest, `"`); end > 0 {
			return rest[:end]
		}
	}
	return ""
}

// cleanIP strips PostgreSQL's "/32" mask suffix.
//
// CAST(inet AS TEXT) returns "1.2.3.4/32", which reads as a subnet rather than an
// address and makes the port look wrong when appended. host() would return the bare
// address, but it does not exist on SQLite, so the suffix is removed here instead.
func cleanIP(s string) string {
	if i := strings.Index(s, "/"); i > 0 {
		return s[:i]
	}
	return s
}
