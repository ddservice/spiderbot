package handlers_test

import (
	"encoding/json"
	"strings"
	"testing"

	"spider-bot/internal/database"
	"spider-bot/internal/handlers"
	"spider-bot/internal/services"

	"github.com/gofiber/fiber/v3"
)

// createCampaignForRenderHelper login + create a campaign, returning its id
// and short_link. Shared by the landing/capture verification tests below.
func createCampaignForRenderHelper(t *testing.T, env *testEnv) (campaignID, shortLink string) {
	t.Helper()

	loginBody, _ := json.Marshal(map[string]string{"username": "admin", "password": "admin123"})
	resp, raw := request(t, env.app, fiber.MethodPost, "/api/auth/login", loginBody, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("login status = %d body=%s", resp.StatusCode, raw)
	}
	jwt := ""
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "jwt_token" {
			jwt = cookie.Value
		}
	}
	if jwt == "" {
		t.Fatal("login did not return a token")
	}

	var targetID, templateID string
	if err := database.DB.QueryRow("SELECT id FROM targets LIMIT 1").Scan(&targetID); err != nil {
		t.Fatalf("no seeded target: %v", err)
	}
	if err := database.DB.QueryRow("SELECT id FROM templates LIMIT 1").Scan(&templateID); err != nil {
		t.Fatalf("no seeded template: %v", err)
	}

	createBody, _ := json.Marshal(map[string]string{
		"target_id":   targetID,
		"template_id": templateID,
		"name":        "render check",
		"link":        "https://example.com/landing",
	})
	resp, raw = request(t, env.app, fiber.MethodPost, "/api/phishing/campaigns", createBody,
		map[string]string{"Cookie": "jwt_token=" + jwt})
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("create campaign status = %d body=%s", resp.StatusCode, raw)
	}
	data, _ := decode(t, raw)["data"].(map[string]interface{})
	campaignID, _ = data["id"].(string)
	shortLink, _ = data["short_link"].(string)
	if campaignID == "" || shortLink == "" {
		t.Fatalf("campaign missing id/short_link: %s", raw)
	}
	return campaignID, shortLink
}

// TestLandingPageRenderedClean proves the victim-facing page has no leftover
// placeholders ({{...}} or %...%), has OG tags for LINE/Facebook preview, and
// carries the injected collector script bound to this campaign's short code.
func TestLandingPageRenderedClean(t *testing.T) {
	env := newTestEnv(t)
	campaignID, shortLink := createCampaignForRenderHelper(t, env)

	resp, raw := request(t, env.app, fiber.MethodGet, shortLink, nil, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("landing status = %d", resp.StatusCode)
	}
	page := string(raw)

	if strings.Contains(page, "{{") || strings.Contains(page, "}}") {
		t.Fatalf("landing page still contains {{placeholder}}:\n%s", page[:min(400, len(page))])
	}
	if strings.Contains(page, "%redirect%") {
		t.Fatal("landing page still contains literal %redirect% in href")
	}
	if !strings.Contains(page, `og:title`) {
		t.Fatal("landing page missing og:title meta tag")
	}
	if !strings.Contains(page, "/api/data/capture-v5") {
		t.Fatal("landing page missing injected collector script")
	}
	// The script must know which campaign it belongs to (short code embedded).
	code := strings.TrimPrefix(shortLink, "/s/")
	if !strings.Contains(page, code) {
		t.Fatalf("landing page script not bound to campaign code %q", code)
	}
	_ = campaignID
}

// TestCaptureV5BindsCampaignByShortCode proves a capture posted with the short
// code (what the injected script sends) is stored against the campaign UUID,
// not as an orphan NULL row or a raw code in the FK column.
func TestCaptureV5BindsCampaignByShortCode(t *testing.T) {
	env := newTestEnv(t)
	campaignID, shortLink := createCampaignForRenderHelper(t, env)

	ch := handlers.NewCampaignHandler(nil, nil, services.NewNotificationService(env.cfg), nil, nil, nil)
	env.app.Post("/api/data/capture-v5-real", ch.CaptureDataV5)

	code := strings.TrimPrefix(shortLink, "/s/")
	body, _ := json.Marshal(map[string]interface{}{
		"campaign_id": code,
		"lat":         13.7563,
		"lng":         100.5018,
	})
	resp, raw := request(t, env.app, fiber.MethodPost, "/api/data/capture-v5-real", body,
		map[string]string{"X-Real-IP": "203.0.113.7"})
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("capture-v5 status = %d body=%s", resp.StatusCode, raw)
	}

	var id string
	if err := database.DB.QueryRow(
		"SELECT campaign_id FROM data_records WHERE ip_address = ? ORDER BY created_at DESC LIMIT 1",
		"203.0.113.7").Scan(&id); err != nil {
		t.Fatalf("read captured record: %v", err)
	}
	if id != campaignID {
		t.Fatalf("record campaign_id = %q, want campaign UUID %q", id, campaignID)
	}
}
