package handlers

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"time"

	"spider-bot/internal/database"
	"spider-bot/internal/middleware"
	"spider-bot/internal/utils"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// Pairing codes are short-lived secrets the owner reads from the LIFF panel and
// types into the MobiLocate app. The app exchanges the code for a device token
// that it presents on every check-in.
const (
	pairingCodeTTL   = 10 * time.Minute
	pairingCodeLen   = 8
	pairingAlphabet  = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	deviceTokenBytes = 32
)

type pairingRow struct {
	ID          string
	SessionID   string
	Code        string
	DeviceToken string
	ExpiresAt   time.Time
	UsedAt      *time.Time
}

// CreatePairingCode issues a code for an existing session (owner-only).
func (h *MobiLocateHandler) CreatePairingCode(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"success": false, "error": "Authentication required"})
	}

	sessionID := c.Params("id")
	if _, err := uuid.Parse(sessionID); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "error": "Invalid session id"})
	}

	var ownerID string
	var status string
	err := database.DB.QueryRow(
		"SELECT COALESCE(CAST(user_id AS TEXT), ''), status FROM mobilocate_sessions WHERE id = ?", sessionID).
		Scan(&ownerID, &status)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"success": false, "error": "Session not found"})
	}
	if ownerID != "" && ownerID != userID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"success": false, "error": "Session belongs to another user"})
	}

	code, err := randomCode(pairingCodeLen)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "error": "Cannot generate code"})
	}
	token, err := randomToken(deviceTokenBytes)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "error": "Cannot generate token"})
	}

	expires := time.Now().UTC().Add(pairingCodeTTL)
	insert := `INSERT INTO mobilocate_pairings
		(id, session_id, code, device_token, expires_at, created_at)
		VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)`
	if _, err := database.DB.Exec(insert,
		uuid.New().String(), sessionID, code, token,
		expires.Format("2006-01-02 15:04:05")); err != nil {
		log.Error().Err(err).Msg("Failed to create pairing code")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "error": "Cannot store pairing code"})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"session_id":  sessionID,
			"code":        code,
			"expires_at":  expires.Format(time.RFC3339),
			"ttl_seconds": int(pairingCodeTTL.Seconds()),
		},
	})
}

// PairDevice exchanges a pairing code for a device token (public endpoint).
func (h *MobiLocateHandler) PairDevice(c fiber.Ctx) error {
	var req struct {
		Code        string `json:"code"`
		DeviceName  string `json:"device_name"`
		DeviceModel string `json:"device_model"`
		OSVersion   string `json:"os_version"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	code := strings.ToUpper(strings.TrimSpace(req.Code))
	if len(code) != pairingCodeLen {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "error": "Invalid code"})
	}

	var row pairingRow
	var expiresStr string
	var usedAt *string
	err := database.DB.QueryRow(
		"SELECT id, session_id, code, device_token, expires_at, used_at FROM mobilocate_pairings "+
			"WHERE code = ? ORDER BY created_at DESC LIMIT 1", code).
		Scan(&row.ID, &row.SessionID, &row.Code, &row.DeviceToken, &expiresStr, &usedAt)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"success": false, "error": "Code not found"})
	}
	if usedAt != nil {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"success": false, "error": "Code already used"})
	}
	if expires, perr := time.Parse("2006-01-02 15:04:05", expiresStr); perr == nil && time.Now().UTC().After(expires) {
		return c.Status(fiber.StatusGone).JSON(fiber.Map{"success": false, "error": "Code expired"})
	}

	deviceInfo := map[string]string{
		"device_name":  req.DeviceName,
		"device_model": req.DeviceModel,
		"os_version":   req.OSVersion,
		"paired_at":    time.Now().UTC().Format(time.RFC3339),
	}
	infoJSON, _ := json.Marshal(deviceInfo)

	update := `UPDATE mobilocate_sessions SET status = 'connected', device_name = ?, device_model = ?,
		os_version = ?, connection_info = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`
	if _, err := database.DB.Exec(update,
		req.DeviceName, req.DeviceModel, req.OSVersion, string(infoJSON), row.SessionID); err != nil {
		log.Error().Err(err).Msg("Failed to update paired session")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "error": "Cannot update session"})
	}

	if _, err := database.DB.Exec(
		"UPDATE mobilocate_pairings SET used_at = CURRENT_TIMESTAMP WHERE id = ?", row.ID); err != nil {
		log.Error().Err(err).Msg("Failed to mark pairing code used")
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"session_id":   row.SessionID,
			"device_token": row.DeviceToken,
			"upload_path":  "/mobilocate/push",
		},
	})
}

// PushLocation accepts a check-in from a paired device (public, token auth).
func (h *MobiLocateHandler) PushLocation(c fiber.Ctx) error {
	var req struct {
		SessionID   string  `json:"session_id"`
		DeviceToken string  `json:"device_token"`
		Latitude    float64 `json:"latitude"`
		Longitude   float64 `json:"longitude"`
		Accuracy    float64 `json:"accuracy"`
		Speed       float64 `json:"speed"`
		Altitude    float64 `json:"altitude"`
		Provider    string  `json:"provider"`
		Battery     int     `json:"battery"`
		Timestamp   int64   `json:"timestamp"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	token := req.DeviceToken
	if token == "" {
		token = c.Get("X-Device-Token")
	}
	if req.SessionID == "" || token == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "error": "session_id and device_token are required"})
	}

	var valid int
	if err := database.DB.QueryRow(
		"SELECT COUNT(*) FROM mobilocate_pairings WHERE session_id = ? AND device_token = ?",
		req.SessionID, token).Scan(&valid); err != nil || valid == 0 {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"success": false, "error": "Invalid device token"})
	}

	ts := time.Now().UTC()
	if req.Timestamp > 0 {
		ts = time.UnixMilli(req.Timestamp).UTC()
	}
	tsStr := ts.Format("2006-01-02 15:04:05")
	provider := req.Provider
	if provider == "" {
		provider = "gps"
	}

	insert := "INSERT INTO location_history (session_id, latitude, longitude, accuracy, altitude, speed, source, timestamp) " +
		"VALUES (?, ?, ?, ?, ?, ?, ?, ?)"
	if _, err := database.DB.Exec(insert,
		req.SessionID, req.Latitude, req.Longitude, req.Accuracy, req.Altitude, req.Speed,
		provider, tsStr); err != nil {
		log.Error().Err(err).Msg("Failed to store location history")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "error": "Cannot store position"})
	}

	posJSON := fmt.Sprintf(`{"lat":%f,"lng":%f,"accuracy":%f,"source":"%s","timestamp":"%s"}`,
		req.Latitude, req.Longitude, req.Accuracy, utils.EscapeSQL(provider), tsStr)
	update := `UPDATE mobilocate_sessions SET last_position = ?, current_position = ?,
		battery_level = ?, status = 'tracking', updated_at = CURRENT_TIMESTAMP WHERE id = ?`
	if _, err := database.DB.Exec(update, posJSON, posJSON, req.Battery, req.SessionID); err != nil {
		log.Error().Err(err).Msg("Failed to update session position")
	}

	h.checkGeofences(req.SessionID, req.Latitude, req.Longitude)

	return c.JSON(fiber.Map{"success": true, "message": "Position recorded"})
}

func randomCode(n int) (string, error) {
	var sb strings.Builder
	max := big.NewInt(int64(len(pairingAlphabet)))
	for i := 0; i < n; i++ {
		idx, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		sb.WriteByte(pairingAlphabet[idx.Int64()])
	}
	return sb.String(), nil
}

func randomToken(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", buf), nil
}
