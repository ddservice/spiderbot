package handlers_test

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"spider-bot/internal/database"
	"spider-bot/internal/handlers"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"
)

// TestMobiLocatePairingFlow covers the device onboarding path:
// pairing code (owner) -> pair (public) -> push (device token) -> position.
func TestMobiLocatePairingFlow(t *testing.T) {
	env := newTestEnv(t)

	// Handler wiring for the mobilocate endpoints.
	mobilocateService := services.NewMobiLocateService()
	mobilocateHandler := handlers.NewMobiLocateHandler(mobilocateService)
	env.app.Post("/api/mobilocate/sessions/:id/pairing-code", middleware.Auth(), mobilocateHandler.CreatePairingCode)
	env.app.Post("/mobilocate/pair", mobilocateHandler.PairDevice)
	env.app.Post("/mobilocate/push", mobilocateHandler.PushLocation)
	env.app.Get("/api/mobilocate/sessions/:id/position", middleware.Auth(), mobilocateHandler.GetPosition)

	// --- admin login (cookie auth) ---
	loginBody, _ := json.Marshal(map[string]string{"username": "admin", "password": "admin123"})
	resp, raw := request(t, env.app, fiber.MethodPost, "/api/auth/login", loginBody, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("login failed: %d %s", resp.StatusCode, raw)
	}
	authHeaders := map[string]string{}
	for _, c := range resp.Cookies() {
		if c.Name == "jwt_token" {
			authHeaders["Cookie"] = "jwt_token=" + c.Value
		}
	}

	// --- create a session directly (service layer) ---
	var targetID string
	if err := database.DB.QueryRow("SELECT id FROM targets LIMIT 1").Scan(&targetID); err != nil {
		t.Fatalf("no target: %v", err)
	}
	var adminID string
	if err := database.DB.QueryRow("SELECT id FROM users WHERE username = 'admin'").Scan(&adminID); err != nil {
		t.Fatalf("no admin: %v", err)
	}
	session, err := mobilocateService.CreateSession(targetID, "dev-1", "Test Device", "Pixel", adminID)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	sessionID := session.ID.String()

	// --- 1. pairing code ---
	resp, raw = request(t, env.app, fiber.MethodPost, "/api/mobilocate/sessions/"+sessionID+"/pairing-code", nil, authHeaders)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("pairing code status = %d body=%s", resp.StatusCode, raw)
	}
	codeData, _ := decode(t, raw)["data"].(map[string]interface{})
	code, _ := codeData["code"].(string)
	if len(code) != 8 {
		t.Fatalf("pairing code = %q, want 8 chars", code)
	}

	// --- 2. pair the device ---
	pairBody, _ := json.Marshal(map[string]string{
		"code": code, "device_name": "Test Device", "device_model": "Pixel", "os_version": "Android 14",
	})
	resp, raw = request(t, env.app, fiber.MethodPost, "/mobilocate/pair", pairBody, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("pair status = %d body=%s", resp.StatusCode, raw)
	}
	pairData, _ := decode(t, raw)["data"].(map[string]interface{})
	token, _ := pairData["device_token"].(string)
	if token == "" {
		t.Fatalf("no device token: %s", raw)
	}

	// --- 3. reuse of the code must be rejected ---
	resp, _ = request(t, env.app, fiber.MethodPost, "/mobilocate/pair", pairBody, nil)
	if resp.StatusCode != fiber.StatusConflict {
		t.Fatalf("reused code status = %d, want 409", resp.StatusCode)
	}

	// --- 4. push with a bad token must be rejected ---
	badPush, _ := json.Marshal(map[string]interface{}{
		"session_id": sessionID, "device_token": "deadbeef", "latitude": 1.0, "longitude": 2.0,
	})
	resp, _ = request(t, env.app, fiber.MethodPost, "/mobilocate/push", badPush, nil)
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("bad token status = %d, want 401", resp.StatusCode)
	}

	// --- 5. push a real position ---
	pushBody, _ := json.Marshal(map[string]interface{}{
		"session_id": sessionID, "device_token": token,
		"latitude": 13.7563, "longitude": 100.5018,
		"accuracy": 8.5, "speed": 0.4, "provider": "gps", "battery": 77,
	})
	resp, raw = request(t, env.app, fiber.MethodPost, "/mobilocate/push", pushBody, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("push status = %d body=%s", resp.StatusCode, raw)
	}

	// --- 6. the position is readable by the owner ---
	resp, raw = request(t, env.app, fiber.MethodGet, "/api/mobilocate/sessions/"+sessionID+"/position", nil, authHeaders)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("position status = %d body=%s", resp.StatusCode, raw)
	}
	posData, _ := decode(t, raw)["data"].(map[string]interface{})
	if posData == nil {
		t.Fatalf("position payload missing: %s", raw)
	}

	// --- 7. location_history got a row ---
	var rows int
	if err := database.DB.QueryRow(
		"SELECT COUNT(*) FROM location_history WHERE session_id = ?", sessionID).Scan(&rows); err != nil {
		t.Fatalf("count history: %v", err)
	}
	if rows != 1 {
		t.Fatalf("location_history rows = %d, want 1", rows)
	}

	// --- 8. pairing code of an unknown session is a 404 ---
	resp, _ = request(t, env.app, fiber.MethodPost,
		"/api/mobilocate/sessions/"+uuid.New().String()+"/pairing-code", nil, authHeaders)
	if resp.StatusCode != fiber.StatusNotFound {
		t.Fatalf("unknown session status = %d, want 404", resp.StatusCode)
	}

	_ = httptest.NewRequest
}
