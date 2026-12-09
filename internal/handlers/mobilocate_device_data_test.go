package handlers_test

import (
	"encoding/json"
	"testing"

	"github.com/gofiber/fiber/v3"

	"spider-bot/internal/database"
	"spider-bot/internal/handlers"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"
)

// TestDeviceDataSnapshotUpload covers the device -> server snapshot path used by
// the Android agent (contacts/SMS/apps/WiFi), including token enforcement.
func TestDeviceDataSnapshotUpload(t *testing.T) {
	env := newTestEnv(t)

	mobilocateService := services.NewMobiLocateService()
	h := handlers.NewMobiLocateHandler(mobilocateService)

	env.app.Post("/api/mobilocate/sessions/:id/pairing-code", middleware.Auth(), h.CreatePairingCode)
	env.app.Post("/mobilocate/pair", h.PairDevice)
	env.app.Post("/mobilocate/device-data", h.PushDeviceData)
	env.app.Get("/api/mobilocate/sessions/:id/device-data", middleware.Auth(), h.GetDeviceDataSnapshot)
	env.app.Get("/api/mobilocate/sessions/:id/data", middleware.Auth(), h.GetDeviceData)
	env.app.Get("/api/mobilocate/sessions/:id/contacts", middleware.Auth(), h.GetContacts)

	// login
	loginBody, _ := json.Marshal(map[string]string{"username": "admin", "password": "admin123"})
	resp, raw := request(t, env.app, fiber.MethodPost, "/api/auth/login", loginBody, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("login: %d %s", resp.StatusCode, raw)
	}
	authHeaders := map[string]string{}
	for _, c := range resp.Cookies() {
		if c.Name == "jwt_token" {
			authHeaders["Cookie"] = "jwt_token=" + c.Value
		}
	}

	// session + pairing
	var targetID, adminID string
	if err := database.DB.QueryRow("SELECT id FROM targets LIMIT 1").Scan(&targetID); err != nil {
		t.Fatalf("target: %v", err)
	}
	if err := database.DB.QueryRow("SELECT id FROM users WHERE username='admin'").Scan(&adminID); err != nil {
		t.Fatalf("admin: %v", err)
	}
	session, err := mobilocateService.CreateSession(targetID, "dev-2", "Snapshot Device", "Pixel", adminID)
	if err != nil {
		t.Fatalf("session: %v", err)
	}
	sessionID := session.ID.String()

	resp, raw = request(t, env.app, fiber.MethodPost, "/api/mobilocate/sessions/"+sessionID+"/pairing-code", nil, authHeaders)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("pairing code: %d %s", resp.StatusCode, raw)
	}
	code, _ := decode(t, raw)["data"].(map[string]interface{})["code"].(string)

	pairBody, _ := json.Marshal(map[string]string{"code": code, "device_name": "Snapshot Device"})
	resp, raw = request(t, env.app, fiber.MethodPost, "/mobilocate/pair", pairBody, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("pair: %d %s", resp.StatusCode, raw)
	}
	token, _ := decode(t, raw)["data"].(map[string]interface{})["device_token"].(string)
	if token == "" {
		t.Fatalf("no token: %s", raw)
	}

	// --- 1. invalid token is rejected ---
	contacts := []map[string]string{
		{"name": "Somchai", "phone": "0812345678"},
		{"name": "Somsri", "phone": "0898765432"},
	}
	badBody, _ := json.Marshal(map[string]interface{}{
		"session_id": sessionID, "device_token": "nope", "type": "contacts", "payload": contacts,
	})
	resp, _ = request(t, env.app, fiber.MethodPost, "/mobilocate/device-data", badBody, nil)
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("bad token status = %d, want 401", resp.StatusCode)
	}

	// --- 2. unsupported type is rejected ---
	wrongType, _ := json.Marshal(map[string]interface{}{
		"session_id": sessionID, "device_token": token, "type": "keylogger", "payload": contacts,
	})
	resp, _ = request(t, env.app, fiber.MethodPost, "/mobilocate/device-data", wrongType, nil)
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("unsupported type status = %d, want 400", resp.StatusCode)
	}

	// --- 3. upload contacts ---
	okBody, _ := json.Marshal(map[string]interface{}{
		"session_id": sessionID, "device_token": token, "type": "contacts", "payload": contacts,
	})
	resp, raw = request(t, env.app, fiber.MethodPost, "/mobilocate/device-data", okBody, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("upload contacts: %d %s", resp.StatusCode, raw)
	}
	counts, _ := decode(t, raw)["data"].(map[string]interface{})
	if got := toInt(counts["items"]); got != 2 {
		t.Fatalf("items = %v, want 2", counts["items"])
	}

	// --- 4. upload apps + wifi too ---
	for kind, payload := range map[string]interface{}{
		"apps": []map[string]string{{"package": "com.example", "label": "Example"}},
		"wifi": []map[string]interface{}{{"ssid": "HomeNet", "rssi": -55}},
	} {
		body, _ := json.Marshal(map[string]interface{}{
			"session_id": sessionID, "device_token": token, "type": kind, "payload": payload,
		})
		resp, raw = request(t, env.app, fiber.MethodPost, "/mobilocate/device-data", body, nil)
		if resp.StatusCode != fiber.StatusOK {
			t.Fatalf("upload %s: %d %s", kind, resp.StatusCode, raw)
		}
	}

	// --- 5. owner can read the snapshots back ---
	resp, raw = request(t, env.app, fiber.MethodGet,
		"/api/mobilocate/sessions/"+sessionID+"/device-data?type=contacts", nil, authHeaders)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("read snapshots: %d %s", resp.StatusCode, raw)
	}
	snaps, _ := decode(t, raw)["data"].([]interface{})
	if len(snaps) != 1 {
		t.Fatalf("snapshots = %d, want 1", len(snaps))
	}

	// --- 6. the counter column is updated on the session ---
	var contactsCount int
	if err := database.DB.QueryRow(
		"SELECT COALESCE(contacts_count, 0) FROM mobilocate_sessions WHERE id = ?", sessionID).Scan(&contactsCount); err != nil {
		t.Fatalf("counter: %v", err)
	}
	if contactsCount != 2 {
		t.Fatalf("contacts_count = %d, want 2", contactsCount)
	}

	// --- 7. the legacy contacts endpoint now returns real data ---
	resp, raw = request(t, env.app, fiber.MethodGet,
		"/api/mobilocate/sessions/"+sessionID+"/contacts", nil, authHeaders)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("legacy contacts: %d %s", resp.StatusCode, raw)
	}
	list, _ := decode(t, raw)["data"].(map[string]interface{})["contacts"].([]interface{})
	if len(list) != 2 {
		t.Fatalf("legacy contacts returned %d items, want 2", len(list))
	}

	// --- 8. device counters endpoint reflects the upload ---
	resp, raw = request(t, env.app, fiber.MethodGet,
		"/api/mobilocate/sessions/"+sessionID+"/data", nil, authHeaders)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("device data: %d %s", resp.StatusCode, raw)
	}
	devData, _ := decode(t, raw)["data"].(map[string]interface{})
	if got := toInt(devData["contacts_count"]); got != 2 {
		t.Fatalf("device data contacts_count = %v, want 2", devData["contacts_count"])
	}
}
