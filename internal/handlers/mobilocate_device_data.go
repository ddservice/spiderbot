package handlers

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"spider-bot/internal/database"
	"spider-bot/internal/middleware"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// deviceDataTypes are the snapshot kinds a paired device may upload.
var deviceDataTypes = map[string]string{
	"contacts": "contacts_count",
	"sms":      "sms_count",
	"apps":     "apps_installed",
	"wifi":     "wifi_networks",
	"photos":   "photos_count",
	// location_state is not a snapshot but an event: the device noticed that location
	// was switched off or back on, and when. It is the one signal that answers "who
	// turned it off, and for how long", which is otherwise unknowable from the server
	// side. Stored in connection_info because it describes the link, not a payload.
	"location_state": "connection_info",
}

// PushDeviceData ingests a device-data snapshot from a paired device.
//
// Device authenticated by its pairing token (not the admin JWT): the agent
// cannot hold operator credentials. Replaces the previous pull-only stubs.
func (h *MobiLocateHandler) PushDeviceData(c fiber.Ctx) error {
	var req struct {
		SessionID   string          `json:"session_id"`
		DeviceToken string          `json:"device_token"`
		Type        string          `json:"type"`
		Payload     json.RawMessage `json:"payload"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	token := req.DeviceToken
	if token == "" {
		token = c.Get("X-Device-Token")
	}
	dataType := strings.ToLower(strings.TrimSpace(req.Type))
	if req.SessionID == "" || token == "" || dataType == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "error": "session_id, device_token and type are required"})
	}
	if _, ok := deviceDataTypes[dataType]; !ok {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "unsupported type; use contacts, sms, apps, wifi, photos or location_state",
		})
	}
	if len(req.Payload) == 0 || !json.Valid(req.Payload) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "error": "payload must be valid JSON"})
	}

	var valid int
	if err := database.DB.QueryRow(
		"SELECT COUNT(*) FROM mobilocate_pairings WHERE session_id = ? AND device_token = ?",
		req.SessionID, token).Scan(&valid); err != nil || valid == 0 {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"success": false, "error": "Invalid device token"})
	}

	// Count items so the admin UI can show "42 contacts" without parsing JSON.
	itemCount := 0
	var items []json.RawMessage
	if err := json.Unmarshal(req.Payload, &items); err == nil {
		itemCount = len(items)
	}

	if _, err := database.DB.Exec(
		`INSERT INTO mobilocate_device_data (id, session_id, data_type, payload, item_count, created_at)
		 VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)`,
		uuid.New().String(), req.SessionID, dataType, string(req.Payload), itemCount,
	); err != nil {
		log.Error().Err(err).Str("type", dataType).Msg("Failed to store device data")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "error": "Cannot store device data"})
	}

	// Refresh the counter column on the session row.
	counterColumn := deviceDataTypes[dataType]
	update := "UPDATE mobilocate_sessions SET " + counterColumn + " = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?"
	if _, err := database.DB.Exec(update, itemCount, req.SessionID); err != nil {
		log.Warn().Err(err).Str("column", counterColumn).Msg("Failed to update device data counter")
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    fiber.Map{"type": dataType, "items": itemCount},
	})
}

// GetDeviceDataSnapshot returns the newest snapshot of one data type (owner).
func (h *MobiLocateHandler) GetDeviceDataSnapshot(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	sessionID := c.Params("id")
	dataType := strings.ToLower(strings.TrimSpace(c.Query("type", "")))

	if _, err := uuid.Parse(sessionID); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "error": "Invalid session id"})
	}

	var ownerID string
	if err := database.DB.QueryRow(
		"SELECT COALESCE(CAST(user_id AS TEXT), '') FROM mobilocate_sessions WHERE id = ?", sessionID).Scan(&ownerID); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"success": false, "error": "Session not found"})
	}
	if ownerID != "" && ownerID != userID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"success": false, "error": "Session belongs to another user"})
	}

	query := `SELECT data_type, payload, item_count, created_at FROM mobilocate_device_data WHERE session_id = ?`
	args := []interface{}{sessionID}
	if dataType != "" {
		query += " AND data_type = ?"
		args = append(args, dataType)
	}
	query += " ORDER BY created_at DESC LIMIT 20"

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "error": "Database error"})
	}
	defer rows.Close()

	snapshots := make([]fiber.Map, 0)
	for rows.Next() {
		var kind, payload, createdAt string
		var itemCount int
		if err := rows.Scan(&kind, &payload, &itemCount, &createdAt); err != nil {
			continue
		}
		snapshots = append(snapshots, fiber.Map{
			"type":       kind,
			"items":      itemCount,
			"payload":    json.RawMessage(payload),
			"created_at": createdAt,
		})
	}

	return c.JSON(fiber.Map{"success": true, "data": snapshots})
}

// latestDevicePayload loads the newest snapshot payload of one type, or nil.
func latestDevicePayload(sessionID, dataType string) []byte {
	var payload string
	err := database.DB.QueryRow(
		`SELECT payload FROM mobilocate_device_data WHERE session_id = ? AND data_type = ?
		 ORDER BY created_at DESC LIMIT 1`, sessionID, dataType).Scan(&payload)
	if err != nil {
		return nil
	}
	return []byte(payload)
}

// devicePayloadOrEmpty returns the stored payload or an empty JSON array.
func devicePayloadOrEmpty(sessionID, dataType string) json.RawMessage {
	if p := latestDevicePayload(sessionID, dataType); p != nil && json.Valid(p) {
		return json.RawMessage(p)
	}
	return json.RawMessage("[]")
}

// snapshotAge renders how old a snapshot is, for the admin UI.
func snapshotAge(createdAt string) string {
	if t, err := time.Parse("2006-01-02 15:04:05", createdAt); err == nil {
		return fmt.Sprintf("%.0f นาที", time.Since(t).Minutes())
	}
	return ""
}
