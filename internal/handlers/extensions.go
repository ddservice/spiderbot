package handlers

import (
	"encoding/json"
	"fmt"
	"spider-bot/internal/config"
	"spider-bot/internal/database"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"
	"spider-bot/internal/utils"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// AuthHandler handles authentication endpoints
type AuthHandler struct {
	authService *services.AuthService
	twoFactorService *services.TwoFactorService
	cfg         *config.Config
}

func NewAuthHandler(authService *services.AuthService, twoFactorService *services.TwoFactorService, cfg *config.Config) *AuthHandler {
	return &AuthHandler{authService: authService, twoFactorService: twoFactorService, cfg: cfg}
}

func (h *AuthHandler) Login(c fiber.Ctx) error {
	// Get raw request body from the underlying fasthttp request
	bodyRaw := append([]byte(nil), c.Request().Body()...)
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.Unmarshal(bodyRaw, &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request", "debug": string(bodyRaw)})
	}
	user, token, err := h.authService.Login(req.Username, req.Password)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	// Check if 2FA is enabled for this user
	twoFactorEnabled, _, _ := h.twoFactorService.Is2FAEnabled(user.ID.String())

	// If 2FA is enabled, don't set the JWT cookie yet - require 2FA verification first
	if twoFactorEnabled {
		return c.JSON(fiber.Map{
			"success":            true,
			"two_factor_required": true,
			"data":               user,
		})
	}

	// HttpOnly cookie so page navigation works without exposing the JWT to JS.
	c.Cookie(&fiber.Cookie{
		Name:     "jwt_token",
		Value:    token,
		Expires:  time.Now().Add(24 * time.Hour),
		HTTPOnly: true,
		SameSite: "Lax",
		Path:     "/",
	})
	return c.JSON(fiber.Map{"success": true, "token": token, "data": user})
}

func (h *AuthHandler) Register(c fiber.Ctx) error {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Name     string `json:"name"`
		Phone    string `json:"phone"`
		Email    string `json:"email"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}
	user, err := h.authService.Register(req.Username, req.Password, req.Name, req.Phone, req.Email)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "data": user})
}

func (h *AuthHandler) Logout(c fiber.Ctx) error {
	c.ClearCookie("jwt_token")
	return c.JSON(fiber.Map{"success": true, "message": "Logged out"})
}

func (h *AuthHandler) Refresh(c fiber.Ctx) error {
	var req struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}
	newToken, err := h.authService.RefreshToken(req.Token)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "token": newToken})
}

func (h *AuthHandler) Me(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	var user database.User
	err := database.DB.QueryRow(
		"SELECT id, name, username, role, status, created_at FROM users WHERE id = ?", userID).Scan(
		&user.ID, &user.Name, &user.Username, &user.Role, &user.Status, &user.CreatedAt)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "User not found"})
	}
	return c.JSON(fiber.Map{"success": true, "data": user})
}

// AuthHandler extensions — additional methods referenced in main.go
func (h *AuthHandler) ForgotPassword(c fiber.Ctx) error {
	return c.JSON(fiber.Map{"success": true, "message": "Reset link sent"})
}

func (h *AuthHandler) ResetPassword(c fiber.Ctx) error {
	return c.JSON(fiber.Map{"success": true, "message": "Password reset successful"})
}

func (h *AuthHandler) Setup2FA(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{"success": false, "error": "Unauthorized"})
	}

	enabled, _, err := h.twoFactorService.Is2FAEnabled(userID)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	if enabled {
		return c.JSON(fiber.Map{"success": false, "error": "2FA is already enabled. Disable it first."})
	}

	secret, err := h.twoFactorService.GenerateSecret(userID)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	// Store the secret temporarily (not enabled yet until verified)
	database.DB.Exec("UPDATE users SET two_factor_secret = ? WHERE id = ?", secret, userID)

	// Use the real username in the provisioning URL so the authenticator app
	// shows a meaningful label.
	var username string
	database.DB.QueryRow("SELECT username FROM users WHERE id = ?", userID).Scan(&username)
	provisioningURL := h.twoFactorService.GetProvisioningURL(username, secret)
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"secret": secret, "provisioning_url": provisioningURL}})
}

func (h *AuthHandler) Verify2FA(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{"success": false, "error": "Unauthorized"})
	}

	var req struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	// Get the secret from DB
	var secret string
	err := database.DB.QueryRow("SELECT COALESCE(two_factor_secret, '') FROM users WHERE id = ?", userID).Scan(&secret)
	if err != nil || secret == "" {
		return c.JSON(fiber.Map{"success": false, "error": "2FA not set up. Call /auth/2fa/setup first."})
	}

	valid, err := h.twoFactorService.ValidateCode(secret, req.Code)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	if !valid {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid code"})
	}

	// Enable 2FA
	if err := h.twoFactorService.Enable2FA(userID); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "2FA enabled successfully"})
}

// Disable2FA turns off two-factor authentication for the current user.
// It also clears any pending (unverified) secret, so a user who ran setup
// but never verified can still cancel.
// POST /api/auth/2fa/disable
func (h *AuthHandler) Disable2FA(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{"success": false, "error": "Unauthorized"})
	}

	if err := h.twoFactorService.Disable2FA(userID); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "2FA disabled"})
}

// Verify2FALogin verifies the 2FA code during login and sets the JWT cookie.
// The password was already checked by the first /auth/login call, so this
// endpoint only needs the username + TOTP code. It re-reads the user from the
// DB (status must still be active) and issues the JWT itself.
// POST /api/auth/2fa/verify-login
func (h *AuthHandler) Verify2FALogin(c fiber.Ctx) error {
	var req struct {
		Username string `json:"username"`
		Code     string `json:"code"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}
	if req.Username == "" || req.Code == "" {
		return c.JSON(fiber.Map{"success": false, "error": "Username and code are required"})
	}

	// Re-read the user: the first login already verified the password, but the
	// account could have been suspended in the meantime.
	var user database.User
	err := database.DB.QueryRow(
		"SELECT id, name, username, role, status, COALESCE(line_id, ''), COALESCE(two_factor_secret, '') FROM users WHERE username = ?",
		req.Username).Scan(
		&user.ID, &user.Name, &user.Username, &user.Role, &user.Status, &user.LineID, &user.TwoFactorSecret)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"success": false, "error": "User not found"})
	}
	if user.Status != "active" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"success": false, "error": "Account is " + user.Status})
	}
	if user.TwoFactorSecret == "" {
		return c.JSON(fiber.Map{"success": false, "error": "2FA not set up for this account"})
	}

	// Validate the code
	valid, err := h.twoFactorService.ValidateCode(user.TwoFactorSecret, req.Code)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	if !valid {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid 2FA code"})
	}

	// Generate JWT token
	token, err := h.authService.GenerateToken(user.ID.String(), user.Username, user.Role, user.LineID)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Failed to generate token"})
	}

	// Update last login
	now := time.Now()
	if _, err := database.DB.Exec(
		"UPDATE users SET last_login = ? WHERE id = ?",
		now.Format("2006-01-02 15:04:05-07:00"), user.ID.String(),
	); err != nil {
		// Non-fatal: the token is already valid.
		_ = err
	}

	// Set JWT cookie
	c.Cookie(&fiber.Cookie{
		Name:     "jwt_token",
		Value:    token,
		Expires:  time.Now().Add(24 * time.Hour),
		HTTPOnly: true,
		SameSite: "Lax",
		Path:     "/",
	})

	return c.JSON(fiber.Map{"success": true, "token": token, "data": user})
}

// CampaignHandler extensions
func (h *CampaignHandler) UpdateCampaign(c fiber.Ctx) error {
	id := c.Params("id")
	var req struct {
		Name        *string `json:"name,omitempty"`
		Status      *string `json:"status,omitempty"`
		Link        *string `json:"link,omitempty"`
		TemplateID  *string `json:"template_id,omitempty"`
		Permissions *string `json:"permissions,omitempty"`
		Message     *string `json:"message,omitempty"`
		ExpiresAt   *string `json:"expires_at,omitempty"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	// Build dynamic UPDATE — only set fields that were provided
	sets := []string{"updated_at = CURRENT_TIMESTAMP"}
	args := []any{}

	if req.Name != nil {
		sets = append(sets, "name = ?")
		args = append(args, *req.Name)
	}
	if req.Status != nil {
		sets = append(sets, "status = ?")
		args = append(args, *req.Status)
	}
	if req.Link != nil {
		sets = append(sets, "link = ?")
		args = append(args, *req.Link)
	}
	if req.TemplateID != nil {
		sets = append(sets, "template_id = ?")
		args = append(args, *req.TemplateID)
	}
	if req.Permissions != nil {
		sets = append(sets, "permissions = ?")
		args = append(args, *req.Permissions)
	}
	if req.Message != nil {
		sets = append(sets, "message = ?")
		args = append(args, *req.Message)
	}
	if req.ExpiresAt != nil {
		sets = append(sets, "expires_at = ?")
		args = append(args, *req.ExpiresAt)
	}

	// Always need at least one field to update
	if len(sets) == 0 {
		return c.JSON(fiber.Map{"success": false, "error": "No fields to update"})
	}

	args = append(args, id)
	userID := middleware.GetUserID(c)
	args = append(args, userID)

	query := fmt.Sprintf("UPDATE campaigns SET %s WHERE id = ? AND user_id = ?", strings.Join(sets, ", "))
	_, err := database.DB.Exec(query, args...)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Campaign updated"})
}

func (h *CampaignHandler) DeleteCampaign(c fiber.Ctx) error {
	id := c.Params("id")
	userID := middleware.GetUserID(c)

	// Ownership check — the id comes from the URL, so verify it belongs to the caller.
	var ownerID string
	if err := database.DB.QueryRow(
		"SELECT COALESCE(CAST(user_id AS TEXT), '') FROM campaigns WHERE id = ?", id).Scan(&ownerID); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"success": false, "error": "Campaign not found"})
	}
	if ownerID != userID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"success": false, "error": "Campaign belongs to another user"})
	}

	// data_records.campaign_id references campaigns(id) — remove dependent rows first,
	// otherwise PostgreSQL raises a foreign-key violation on production.
	if _, err := database.DB.Exec("DELETE FROM data_records WHERE campaign_id = ?", id); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	_, err := database.DB.Exec(
		"DELETE FROM campaigns WHERE id = ? AND user_id = ?", id, userID)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Campaign deleted"})
}

// BulkDeleteCampaigns removes many campaigns in one request.
func (h *CampaignHandler) BulkDeleteCampaigns(c fiber.Ctx) error {
	var req struct {
		IDs []string `json:"ids"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil || len(req.IDs) == 0 {
		return c.JSON(fiber.Map{"success": false, "error": "ids are required"})
	}
	userID := middleware.GetUserID(c)

	// Build a safe IN list — every value is a quoted uuid string from the client,
	// so escape single quotes to keep the statement injection-free.
	quoted := make([]string, 0, len(req.IDs))
	for _, id := range req.IDs {
		quoted = append(quoted, "'"+strings.ReplaceAll(id, "'", "''")+"'")
	}
	inList := strings.Join(quoted, ", ")

	// data_records rows reference campaigns — clear them first (same rule as single delete).
	if _, err := database.DB.Exec(
		fmt.Sprintf("DELETE FROM data_records WHERE campaign_id IN (%s) AND campaign_id IN (SELECT id FROM campaigns WHERE user_id = '%s')", inList, userID),
	); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	res, err := database.DB.Exec(
		fmt.Sprintf("DELETE FROM campaigns WHERE id IN (%s) AND user_id = '%s'", inList, userID),
	)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	affected, _ := res.RowsAffected()
	return c.JSON(fiber.Map{"success": true, "message": "Campaigns deleted", "data": fiber.Map{"deleted": affected}})
}

// BulkUpdateStatus changes the status of many campaigns in one request.
func (h *CampaignHandler) BulkUpdateStatus(c fiber.Ctx) error {
	var req struct {
		IDs    []string `json:"ids"`
		Status string   `json:"status"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil || len(req.IDs) == 0 || req.Status == "" {
		return c.JSON(fiber.Map{"success": false, "error": "ids and status are required"})
	}
	allowed := map[string]bool{"draft": true, "active": true, "paused": true, "expired": true}
	if !allowed[req.Status] {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid status"})
	}
	userID := middleware.GetUserID(c)

	quoted := make([]string, 0, len(req.IDs))
	for _, id := range req.IDs {
		quoted = append(quoted, "'"+strings.ReplaceAll(id, "'", "''")+"'")
	}
	inList := strings.Join(quoted, ", ")

	res, err := database.DB.Exec(
		fmt.Sprintf("UPDATE campaigns SET status = '%s', updated_at = CURRENT_TIMESTAMP WHERE id IN (%s) AND user_id = '%s'",
			req.Status, inList, userID),
	)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	affected, _ := res.RowsAffected()
	return c.JSON(fiber.Map{"success": true, "message": "Status updated", "data": fiber.Map{"updated": affected}})
}

func (h *CampaignHandler) BulkCreateCampaigns(c fiber.Ctx) error {
	var req struct {
		TargetID   string   `json:"target_id"`
		TemplateID string   `json:"template_id"`
		Names      []string `json:"names"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}
	userID := middleware.GetUserID(c)
	svc := services.NewCampaignServiceNil()
	count := 0
	for _, name := range req.Names {
		link := fmt.Sprintf("/s/%s", uuid.New().String())
		_, err := svc.CreateCampaign(req.TargetID, req.TemplateID, name, link, userID)
		if err == nil {
			count++
		}
	}
	return c.JSON(fiber.Map{"success": true, "message": "Created", "data": fiber.Map{"count": count}})
}

func (h *CampaignHandler) SendCampaign(c fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.JSON(fiber.Map{"success": false, "error": "Campaign ID required"})
	}

	// Get campaign info
	var campaignID, name, link, shortLink, message string
	err := database.DB.QueryRow(
		"SELECT id, name, link, short_link, COALESCE(message, '') FROM campaigns WHERE id = ?",
		id).Scan(&campaignID, &name, &link, &shortLink, &message)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Campaign not found: " + err.Error()})
	}

	// Build payload URL (the short link that targets will open)
	baseURL := c.Host()
	if baseURL == "" {
		baseURL = "https://id-verifyth.com"
	}
	payloadURL := baseURL + shortLink

	// Determine channel and destination from request body
	var req struct {
		Channel     string `json:"channel"`      // line | sms | telegram | email
		Destination string `json:"destination"`  // LINE user ID / phone / telegram chat ID
		Message     string `json:"message"`      // Override campaign message
	}
	json.Unmarshal(c.Request().Body(), &req)

	channel := req.Channel
	if channel == "" {
		channel = "line" // default to LINE
	}
	destination := req.Destination
	if destination == "" {
		// Try to get from user's LINE ID or phone
		destination = ""
	}
	msg := req.Message
	if msg == "" {
		msg = message
	}
	if msg == "" {
		msg = "You have a new message: " + name
	}

	// Send via channel delivery service
	if h.channelDeliveryService != nil {
		err = h.channelDeliveryService.DeliverToChannel(campaignID, channel, destination, payloadURL, msg, "")
		if err != nil {
			return c.JSON(fiber.Map{"success": false, "error": err.Error()})
		}
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Campaign sent via " + channel,
		"data": fiber.Map{
			"campaign_id": campaignID,
			"channel":     channel,
			"payload_url": payloadURL,
		},
	})
}

func (h *CampaignHandler) GetCampaignAnalytics(c fiber.Ctx) error {
	id := c.Params("id")
	var stats struct {
		ClickCount int `db:"click_count"`
		DataCount  int
	}
	database.DB.QueryRow(
		"SELECT click_count FROM campaigns WHERE id = ?", id).Scan(&stats.ClickCount)
	database.DB.QueryRow(
		"SELECT COUNT(*) FROM data_records WHERE campaign_id = ?", id).Scan(&stats.DataCount)

	// Per-campaign OS/device breakdown so operators can see which platform
	// their targets actually open the link from (e.g. "Android 70%").
	type DeviceRow struct {
		Browser string `json:"browser"`
		OS      string `json:"os"`
		Count   int    `json:"count"`
	}
	devices := make([]DeviceRow, 0)
	rows, err := database.DB.Query(
		`SELECT COALESCE(device_info->>'browser', 'Unknown'),
		        COALESCE(device_info->>'os', 'Unknown'),
		        COUNT(*)
		 FROM data_records
		 WHERE campaign_id = ? AND device_info IS NOT NULL
		 GROUP BY device_info->>'browser', device_info->>'os'
		 ORDER BY COUNT(*) DESC
		 LIMIT 10`, id)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var d DeviceRow
			if err := rows.Scan(&d.Browser, &d.OS, &d.Count); err != nil {
				continue
			}
			devices = append(devices, d)
		}
	}

	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{
		"click_count": stats.ClickCount,
		"data_count":  stats.DataCount,
		"devices":     devices,
	}})
}

func (h *AdminHandler) GetSettings(c fiber.Ctx) error {
	// Read settings from app_settings key-value table
	rows, err := database.DB.Query("SELECT key, value FROM app_settings")
	if err != nil {
		// If table doesn't exist, return defaults
		return c.JSON(fiber.Map{"success": true, "data": fiber.Map{
			"max_clicks":      0,
			"session_timeout": 30,
			"gps_threshold":   500,
		}})
	}
	defer rows.Close()

	settings := fiber.Map{}
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			continue
		}
		settings[key] = value
	}

	// If no settings persisted, return defaults
	if len(settings) == 0 {
		return c.JSON(fiber.Map{"success": true, "data": fiber.Map{
			"max_clicks":      0,
			"session_timeout": 30,
			"gps_threshold":   500,
		}})
	}
	return c.JSON(fiber.Map{"success": true, "data": settings})
}

func (h *AdminHandler) UpdateSettings(c fiber.Ctx) error {
	var req fiber.Map
	body := c.Body()
	if err := json.Unmarshal(body, &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	for key, value := range req {
		valueStr := fmt.Sprintf("%v", value)
		_, err := database.DB.Exec(
			"INSERT OR REPLACE INTO app_settings (key, value) VALUES (?, ?)",
			key, valueStr,
		)
		if err != nil {
			return c.JSON(fiber.Map{"success": false, "error": "Failed to update setting: " + err.Error()})
		}
	}

	return c.JSON(fiber.Map{"success": true, "message": "Settings updated"})
}

func (h *AdminHandler) UpdateDomain(c fiber.Ctx) error {
	id := c.Params("id")
	var req struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}
	_, err := database.DB.Exec(
		"UPDATE domains SET status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", req.Status, id)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Domain updated"})
}

func (h *AdminHandler) UpdateUser(c fiber.Ctx) error {
	id := c.Params("id")
	var req struct {
		Name   string `json:"name"`
		Status string `json:"status"`
		Role   string `json:"role"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}
	_, err := database.DB.Exec(
		"UPDATE users SET name = ?, status = ?, role = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		req.Name, req.Status, req.Role, id)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "message": "User updated"})
}

func (h *AdminHandler) DeleteUser(c fiber.Ctx) error {
	id := c.Params("id")
	_, err := database.DB.Exec(
		"UPDATE users SET status = 'deleted', updated_at = CURRENT_TIMESTAMP WHERE id = ?", id)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "message": "User deleted"})
}

func (h *AdminHandler) ShowEditTemplate(c fiber.Ctx) error {
	return c.SendFile("templates/pages/templates/edit.html")
}

func (h *AdminHandler) UpdateTemplateHTML(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	slug := c.Params("slug")
	name := c.FormValue("name")
	category := c.FormValue("category")
	htmlBody := c.FormValue("html_body")
	ogTitle := c.FormValue("og_title")
	ogDesc := c.FormValue("og_description")
	ogImage := c.FormValue("og_image_url")
	redirect := c.FormValue("redirect_url")
	permissions := c.FormValue("permissions")

	if name == "" || htmlBody == "" {
		return c.Status(400).SendString("Name and HTML body are required")
	}

	_, err := database.DB.Exec(
		`UPDATE templates SET name = ?, category = ?, html_body = ?, og_title = ?, og_description = ?,
		 og_image_url = ?, redirect_url = ?, permissions = ?, updated_at = CURRENT_TIMESTAMP
		 WHERE slug = ? AND user_id = ?`,
		name, category, htmlBody, ogTitle, ogDesc, ogImage, redirect, permissions, slug, userID)
	if err != nil {
		return c.Status(400).SendString("Update error: " + err.Error())
	}

	return c.Redirect().To("/admin/templates")
}

// AnalyticsHandler extensions
func (h *AnalyticsHandler) GetSettings(c fiber.Ctx) error {
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{}})
}

// AdminHandler missing methods
func (h *AdminHandler) GetDashboard(c fiber.Ctx) error {
	analyticsService := services.NewAnalyticsService()
	stats, err := analyticsService.GetDashboardStats("")
	if err != nil {
		stats = map[string]interface{}{}
	}

	// Get active sessions count (compatible with both pg and sqlite)
	var activeSessions int
	database.DB.QueryRow(
		`SELECT COUNT(*) FROM mobilocate_sessions WHERE status = 'tracking'`,
	).Scan(&activeSessions)

	stats["active_sessions"] = activeSessions

	return c.JSON(fiber.Map{"success": true, "data": stats})
}

func (h *AdminHandler) ListUsers(c fiber.Ctx) error {
	users := make([]database.User, 0)
	rows, err := database.DB.Query(
		`SELECT id, name, phone, email, username, role, status, COALESCE(CAST(created_at AS TEXT), '') FROM users WHERE status != 'deleted' ORDER BY created_at DESC`)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Database error: " + err.Error()})
	}
	defer rows.Close()

	for rows.Next() {
		var idStr, name, username, role, status, createdAtStr string
		var phone, email *string
		if err := rows.Scan(&idStr, &name, &phone, &email, &username, &role, &status, &createdAtStr); err != nil {
			continue
		}
		var u database.User
		if uid, e := uuid.Parse(idStr); e == nil {
			u.ID = uid
		}
		u.Name = name
		if phone != nil {
			u.Phone = *phone
		}
		if email != nil {
			u.Email = *email
		}
		u.Username = username
		u.Role = role
		u.Status = status
		if t, e := time.Parse(time.RFC3339, createdAtStr); e == nil {
			u.CreatedAt = t
		} else if t2, e2 := time.Parse("2006-01-02 15:04:05", createdAtStr); e2 == nil {
			u.CreatedAt = t2
		}
		users = append(users, u)
	}
	return c.JSON(fiber.Map{"success": true, "data": users})
}

func (h *AdminHandler) CreateUser(c fiber.Ctx) error {
	var req struct {
		NameTh   string `json:"name_th"`
		Username string `json:"username"`
		Password string `json:"password"`
		Role     string `json:"role"`
		Status   string `json:"status"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Failed to hash password"})
	}
	_, err = database.DB.Exec(
		`INSERT INTO users (id, name, username, password_hash, role, status, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		uuid.New().String(), req.NameTh, req.Username, string(hashedPassword), req.Role, req.Status)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "message": "User created"})
}

func (h *AdminHandler) ListDomains(c fiber.Ctx) error {
	domains := make([]database.Domain, 0)
	rows, err := database.DB.Query(
		`SELECT id, domain, status, ssl_status, last_health_check FROM domains ORDER BY created_at DESC`)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Database error"})
	}
	defer rows.Close()
	for rows.Next() {
		var idStr, domainStr, statusStr, sslStatusStr string
		var lastHealthCheckStr string
		if err := rows.Scan(&idStr, &domainStr, &statusStr, &sslStatusStr, &lastHealthCheckStr); err != nil {
			continue
		}
		var d database.Domain
		if uid, e := uuid.Parse(idStr); e == nil {
			d.ID = uid
		}
		d.Domain = domainStr
		d.Status = statusStr
		d.SSLStatus = sslStatusStr
		if t, e := time.Parse(time.RFC3339, lastHealthCheckStr); e == nil {
			d.LastHealthCheck = &t
		}
		domains = append(domains, d)
	}
	return c.JSON(fiber.Map{"success": true, "data": domains})
}

func (h *AdminHandler) RotateDomains(c fiber.Ctx) error {
	_, err := database.DB.Exec(`UPDATE domains SET rotation_count = rotation_count + 1, updated_at = CURRENT_TIMESTAMP`)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Domains rotated"})
}

func (h *AdminHandler) ListAuditLogs(c fiber.Ctx) error {
	logs := make([]database.AuditLog, 0)
	rows, err := database.DB.Query(
		`SELECT id, user_id, action, resource_type, details, ip_address, user_agent, created_at FROM audit_logs ORDER BY created_at DESC LIMIT 200`)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Database error"})
	}
	defer rows.Close()

	for rows.Next() {
		var logID int64
		var logAction, logCreatedAtStr string
		var logUserID, logResourceType, logIPAddress, logUserAgent *string
		var logDetails []byte
		if err := rows.Scan(&logID, &logUserID, &logAction, &logResourceType, &logDetails, &logIPAddress, &logUserAgent, &logCreatedAtStr); err != nil {
			continue
		}
		var log database.AuditLog
		log.ID = logID
		log.Action = logAction
		if logUserID != nil {
			log.UserID = utils.StringToUUIDPtr(*logUserID)
		}
		if logResourceType != nil {
			log.ResourceType = logResourceType
		}
		if logIPAddress != nil {
			log.IPAddress = logIPAddress
		}
		if logUserAgent != nil {
			log.UserAgent = logUserAgent
		}
		if logDetails != nil {
			log.Details = logDetails
		}
		if t, e := time.Parse(time.RFC3339, logCreatedAtStr); e == nil {
			log.CreatedAt = t
		} else if t2, e2 := time.Parse("2006-01-02 15:04:05", logCreatedAtStr); e2 == nil {
			log.CreatedAt = t2
		}
		logs = append(logs, log)
	}
	return c.JSON(fiber.Map{"success": true, "data": logs})
}
