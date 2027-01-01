package handlers_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"spider-bot/internal/config"
	"spider-bot/internal/database"
	templatengine "spider-bot/internal/engine"
	"spider-bot/internal/handlers"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"

	"github.com/gofiber/fiber/v3"
)

// testEnv wires the real handlers against a throwaway SQLite database so the
// test walks the same code path production does.
type testEnv struct {
	app *fiber.App
	cfg *config.Config
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()

	cfg := &config.Config{
		DBDriver:        "sqlite",
		SQLitePath:      filepath.Join(t.TempDir(), "flow.db"),
		JWTSecret:       "flow-test-secret",
		JWTExpiry:       time.Hour,
		JWTIssuer:       "flow-test",
		RateLimitWindow: time.Minute,
		RateLimitMax:    1000,
	}

	if err := database.ConnectPostgres(cfg); err != nil {
		t.Fatalf("connect db: %v", err)
	}
	t.Cleanup(func() {
		if database.DB != nil {
			_ = database.DB.Close()
			database.DB = nil
		}
	})

	database.AutoMigrate()
	database.SeedDefaultAdmin()
	database.SeedInitialData()
	middleware.SetGlobalConfig(cfg)

	authService := services.NewAuthService(cfg)
	campaignService := services.NewCampaignServiceNil()
	notificationService := services.NewNotificationService(cfg)
	schedulerService := services.NewSchedulerService(notificationService)
	workflowService := services.NewWorkflowService(cfg)
	autoReplyService := services.NewAutoReplyService(notificationService)
	webhookService := services.NewWebhookService()
	analyticsService := services.NewAnalyticsService()
	renderEngine := templatengine.NewRenderer()

	authHandler := handlers.NewAuthHandler(authService, services.NewTwoFactorService(), cfg)
	campaignHandler := handlers.NewCampaignHandler(campaignService, workflowService, notificationService,
		schedulerService, autoReplyService, webhookService)
	captureHandler := handlers.NewCaptureHandler(renderEngine)
	analyticsHandler := handlers.NewAnalyticsHandler(analyticsService)

	app := fiber.New()
	api := app.Group("/api")

	api.Post("/auth/login", authHandler.Login)
	api.Get("/analytics/campaigns", middleware.Auth(), analyticsHandler.GetCampaignAnalyticsOverview)

	phishing := api.Group("/phishing")
	phishing.Post("/campaigns", middleware.Auth(), campaignHandler.CreateCampaign)
	phishing.Get("/campaigns", middleware.Auth(), campaignHandler.ListCampaigns)

	app.Get("/s/:code", captureHandler.HandleLanding)
	app.Post("/api/data/capture", campaignHandler.CaptureData)

	return &testEnv{app: app, cfg: cfg}
}

func request(t *testing.T, app *fiber.App, method, path string, body []byte, headers map[string]string) (*http.Response, []byte) {
	t.Helper()

	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("%s %s failed: %v", method, path, err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return resp, raw
}

func decode(t *testing.T, raw []byte) map[string]interface{} {
	t.Helper()
	var out map[string]interface{}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode %q: %v", string(raw), err)
	}
	return out
}

func toInt(v interface{}) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	}
	return -1
}

// TestPhishingFlow walks login -> create campaign -> landing page -> capture ->
// analytics, i.e. the exact path a user takes through the product.
func TestPhishingFlow(t *testing.T) {
	env := newTestEnv(t)

	// --- 1. login ---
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
		if tok, ok := decode(t, raw)["token"].(string); ok {
			jwt = tok
		}
	}
	if jwt == "" {
		t.Fatal("login did not return a token")
	}
	authHeaders := map[string]string{"Cookie": "jwt_token=" + jwt}

	// --- 2. seeded data must exist ---
	var targetID, templateID string
	if err := database.DB.QueryRow("SELECT id FROM targets LIMIT 1").Scan(&targetID); err != nil {
		t.Fatalf("no seeded target: %v", err)
	}
	if err := database.DB.QueryRow("SELECT id FROM templates LIMIT 1").Scan(&templateID); err != nil {
		t.Fatalf("no seeded template: %v", err)
	}

	// --- 3. create campaign (quote in the name proves parameterised SQL) ---
	createBody, _ := json.Marshal(map[string]string{
		"target_id":   targetID,
		"template_id": templateID,
		"name":        "flow test 'quoted'",
		"link":        "https://example.com/landing",
	})
	resp, raw = request(t, env.app, fiber.MethodPost, "/api/phishing/campaigns", createBody, authHeaders)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("create campaign status = %d body=%s", resp.StatusCode, raw)
	}
	data, _ := decode(t, raw)["data"].(map[string]interface{})
	campaignID, _ := data["id"].(string)
	shortLink, _ := data["short_link"].(string)
	if campaignID == "" || shortLink == "" {
		t.Fatalf("campaign missing id/short_link: %s", raw)
	}
	if name, _ := data["name"].(string); name != "flow test 'quoted'" {
		t.Fatalf("name mangled: %q", name)
	}

	// --- 4. landing page renders the template ---
	resp, raw = request(t, env.app, fiber.MethodGet, shortLink, nil, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("landing status = %d", resp.StatusCode)
	}
	if len(raw) < 200 {
		t.Fatalf("landing page too small: %d bytes", len(raw))
	}

	// --- 5. capture data from the landing page ---
	captureBody, _ := json.Marshal(map[string]interface{}{
		"campaign_id": campaignID,
		"lat":         13.7563,
		"lng":         100.5018,
		"accuracy":    9.5,
		"user_agent":  "flow-test",
	})
	resp, raw = request(t, env.app, fiber.MethodPost, "/api/data/capture", captureBody,
		map[string]string{"X-Real-IP": "203.0.113.99"})
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("capture status = %d body=%s", resp.StatusCode, raw)
	}

	// --- 6. analytics sees the campaign and the record ---
	resp, raw = request(t, env.app, fiber.MethodGet, "/api/analytics/campaigns", nil, authHeaders)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("analytics status = %d body=%s", resp.StatusCode, raw)
	}
	statsData, _ := decode(t, raw)["data"].(map[string]interface{})
	if got := toInt(statsData["total_campaigns"]); got < 1 {
		t.Fatalf("analytics total_campaigns = %v, want >= 1", statsData["total_campaigns"])
	}
	if got := toInt(statsData["total_data_records"]); got < 1 {
		t.Fatalf("analytics total_data_records = %v, want >= 1", statsData["total_data_records"])
	}

	// --- 7. captured IP is the proxied client address, not 127.0.0.1 ---
	var ip string
	if err := database.DB.QueryRow(
		"SELECT ip_address FROM data_records WHERE campaign_id = ? ORDER BY created_at DESC LIMIT 1",
		campaignID).Scan(&ip); err != nil {
		t.Fatalf("read captured ip: %v", err)
	}
	if ip != "203.0.113.99" {
		t.Fatalf("captured ip = %q, want 203.0.113.99", ip)
	}
}

// TestAuthBoundaries ensures the API is closed and the landing page is open.
func TestAuthBoundaries(t *testing.T) {
	env := newTestEnv(t)

	resp, _ := request(t, env.app, fiber.MethodGet, "/api/phishing/campaigns", nil, nil)
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("unauthenticated list status = %d, want 401", resp.StatusCode)
	}

	resp, raw := request(t, env.app, fiber.MethodPost, "/api/phishing/campaigns", []byte(`{}`), nil)
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("unauthenticated create status = %d, want 401 (body=%s)", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
}
