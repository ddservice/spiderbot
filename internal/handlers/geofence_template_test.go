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

// TestGeofenceTransitions exercises the alert state machine through the public
// device API: enter -> exit -> enter must produce exactly three alert rows.
func TestGeofenceTransitions(t *testing.T) {
	env := newTestEnv(t)

	mobilocateService := services.NewMobiLocateService()
	h := handlers.NewMobiLocateHandler(mobilocateService)

	env.app.Post("/api/mobilocate/sessions/:id/pairing-code", middleware.Auth(), h.CreatePairingCode)
	env.app.Post("/mobilocate/pair", h.PairDevice)
	env.app.Post("/mobilocate/push", h.PushLocation)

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

	var targetID, adminID string
	if err := database.DB.QueryRow("SELECT id FROM targets LIMIT 1").Scan(&targetID); err != nil {
		t.Fatalf("target: %v", err)
	}
	if err := database.DB.QueryRow("SELECT id FROM users WHERE username='admin'").Scan(&adminID); err != nil {
		t.Fatalf("admin: %v", err)
	}
	session, err := mobilocateService.CreateSession(targetID, "geo-1", "Geo Device", "Pixel", adminID)
	if err != nil {
		t.Fatalf("session: %v", err)
	}
	sessionID := session.ID.String()

	// pair
	resp, raw = request(t, env.app, fiber.MethodPost, "/api/mobilocate/sessions/"+sessionID+"/pairing-code", nil, authHeaders)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("pairing code: %d %s", resp.StatusCode, raw)
	}
	code, _ := decode(t, raw)["data"].(map[string]interface{})["code"].(string)
	pairBody, _ := json.Marshal(map[string]string{"code": code, "device_name": "Geo Device"})
	resp, raw = request(t, env.app, fiber.MethodPost, "/mobilocate/pair", pairBody, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("pair: %d %s", resp.StatusCode, raw)
	}
	token, _ := decode(t, raw)["data"].(map[string]interface{})["device_token"].(string)

	// geofence: 100 m radius around Bangkok centre
	if _, err := database.DB.Exec(
		`INSERT INTO geofences (id, session_id, name, latitude, longitude, radius, enabled, created_at, updated_at)
		 VALUES (?, ?, 'home', 13.7563, 100.5018, 100, 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		"11111111-1111-1111-1111-111111111111", sessionID); err != nil {
		t.Fatalf("insert geofence: %v", err)
	}

	push := func(lat, lng float64) {
		body, _ := json.Marshal(map[string]interface{}{
			"session_id": sessionID, "device_token": token,
			"latitude": lat, "longitude": lng, "accuracy": 5.0,
		})
		resp, raw := request(t, env.app, fiber.MethodPost, "/mobilocate/push", body, nil)
		if resp.StatusCode != fiber.StatusOK {
			t.Fatalf("push: %d %s", resp.StatusCode, raw)
		}
	}

	// 1. first fix far away -> first alert (enter)
	push(13.90, 100.90)
	// 2. still far away -> boundary crossing exit
	push(13.91, 100.91)
	// 3. inside the radius -> enter again
	push(13.7563, 100.5018)

	rows, err := database.DB.Query(
		"SELECT alert_type FROM geofence_alerts WHERE session_id = ? ORDER BY created_at ASC", sessionID)
	if err != nil {
		t.Fatalf("query alerts: %v", err)
	}
	defer rows.Close()

	var types []string
	for rows.Next() {
		var at string
		if err := rows.Scan(&at); err == nil {
			types = append(types, at)
		}
	}

	want := []string{"enter", "exit", "enter"}
	if len(types) != len(want) {
		t.Fatalf("alerts = %v, want %v", types, want)
	}
	for i := range want {
		if types[i] != want[i] {
			t.Fatalf("alerts = %v, want %v", types, want)
		}
	}
}

// TestTemplateVersioning checks that saving a new version bumps the template
// row and keeps the previous body in template_versions.
func TestTemplateVersioning(t *testing.T) {
	newTestEnv(t)

	var adminID string
	if err := database.DB.QueryRow("SELECT id FROM users WHERE username='admin'").Scan(&adminID); err != nil {
		t.Fatalf("admin: %v", err)
	}

	svc := services.NewTemplateService()
	created, err := svc.CreateTemplate("Version Test", "version-test", "bank", "",
		"desc with 'quote'", "<html>v1</html>", "", "", "", "", "", "gps", "standard", "", adminID)
	if err != nil {
		t.Fatalf("create template: %v", err)
	}

	if err := svc.UpdateTemplateVersion(created.ID.String(), "<html>v2</html>", "second", adminID); err != nil {
		t.Fatalf("update version: %v", err)
	}

	var version int
	var body string
	if err := database.DB.QueryRow(
		"SELECT version, html_body FROM templates WHERE id = ?", created.ID.String()).
		Scan(&version, &body); err != nil {
		t.Fatalf("read template: %v", err)
	}
	if version != 2 {
		t.Fatalf("version = %d, want 2", version)
	}
	if body != "<html>v2</html>" {
		t.Fatalf("body = %q, want the new version", body)
	}

	var historyCount int
	if err := database.DB.QueryRow(
		"SELECT COUNT(*) FROM template_versions WHERE template_id = ?", created.ID.String()).
		Scan(&historyCount); err != nil {
		t.Fatalf("count versions: %v", err)
	}
	if historyCount != 1 {
		t.Fatalf("template_versions rows = %d, want 1 (the previous body)", historyCount)
	}

	var oldBody string
	if err := database.DB.QueryRow(
		"SELECT html_body FROM template_versions WHERE template_id = ?", created.ID.String()).
		Scan(&oldBody); err != nil {
		t.Fatalf("read old version: %v", err)
	}
	if oldBody != "<html>v1</html>" {
		t.Fatalf("archived body = %q, want the v1 body", oldBody)
	}
}
