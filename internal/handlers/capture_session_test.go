package handlers_test

import (
	"encoding/json"
	"testing"

	"spider-bot/internal/database"
	templatengine "spider-bot/internal/engine"
	"spider-bot/internal/handlers"
	"spider-bot/internal/services"

	"github.com/gofiber/fiber/v3"
)

// TestClientSIDCollapsesParallelPayloads is the regression test for a real
// production failure: the collector sends its payloads in parallel, so only the
// first one ever learned its record_id and every other payload inserted its own
// row. Four payloads produced four records, none of them complete.
//
// client_sid removes the race: the payloads may arrive in any order and still
// land on one row.
func TestClientSIDCollapsesParallelPayloads(t *testing.T) {
	env := newTestEnv(t)
	campaignID, _ := createCampaignForRenderHelper(t, env)
	ch := handlers.NewCampaignHandler(nil, nil, services.NewNotificationService(env.cfg), nil, nil, nil)
	env.app.Post("/api/data/capture-v5", ch.CaptureDataV5)

	sid := "11111111-2222-3333-4444-555555555555"
	hdr := map[string]string{"X-Real-IP": "198.51.100.230"}

	// Deliberately out of order and without record_id, exactly like the browser.
	payloads := []map[string]interface{}{
		{"campaign_id": campaignID, "client_sid": sid, "type": "gps",
			"lat": 13.75, "lng": 100.5, "gps_acc": 6.0},
		{"campaign_id": campaignID, "client_sid": sid, "type": "page",
			"navigator": `{"platform":"iPhone"}`,
			"screen":    `{"width":390,"height":844}`},
		{"campaign_id": campaignID, "client_sid": sid, "type": "form",
			"form_data": `{"fields":{"password":"race-test"},"submitted":true}`},
		{"campaign_id": campaignID, "client_sid": sid, "type": "page",
			"final": true, "collection_complete": true},
	}

	for _, p := range payloads {
		body, _ := json.Marshal(p)
		resp, raw := request(t, env.app, fiber.MethodPost, "/api/data/capture-v5", body, hdr)
		if resp.StatusCode != fiber.StatusOK {
			t.Fatalf("capture status = %d body=%s", resp.StatusCode, raw)
		}
	}

	var count int
	if err := database.DB.QueryRow(
		"SELECT COUNT(*) FROM data_records WHERE client_sid = ?", sid).Scan(&count); err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 1 {
		t.Fatalf("rows for one visit = %d, want 1 (parallel payloads must collapse)", count)
	}

	// The single row must hold every field, whatever order they arrived in.
	var device, gps, form string
	if err := database.DB.QueryRow(
		"SELECT COALESCE(device_info,'{}'), COALESCE(gps_data,'{}'), COALESCE(form_data,'') FROM data_records WHERE client_sid = ?",
		sid).Scan(&device, &gps, &form); err != nil {
		t.Fatalf("read row: %v", err)
	}

	var dev map[string]interface{}
	_ = json.Unmarshal([]byte(device), &dev)
	if dev["platform"] != "iPhone" {
		t.Fatalf("device_info lost the page payload: %s", device)
	}

	var g map[string]interface{}
	_ = json.Unmarshal([]byte(gps), &g)
	if g["lat"] != 13.75 {
		t.Fatalf("gps_data lost: %s", gps)
	}
	if form == "" {
		t.Fatal("form_data lost")
	}
}

// TestClientSIDKeepsVisitsSeparate makes sure the session key does not merge two
// different victims into one record.
func TestClientSIDKeepsVisitsSeparate(t *testing.T) {
	env := newTestEnv(t)
	campaignID, _ := createCampaignForRenderHelper(t, env)
	ch := handlers.NewCampaignHandler(nil, nil, services.NewNotificationService(env.cfg), nil, nil, nil)
	env.app.Post("/api/data/capture-v5", ch.CaptureDataV5)

	for _, sid := range []string{"visit-aaaa", "visit-bbbb"} {
		body, _ := json.Marshal(map[string]interface{}{
			"campaign_id": campaignID,
			"client_sid":  sid,
			"type":        "page",
		})
		request(t, env.app, fiber.MethodPost, "/api/data/capture-v5", body,
			map[string]string{"X-Real-IP": "198.51.100.231"})
	}

	var count int
	if err := database.DB.QueryRow(
		"SELECT COUNT(*) FROM data_records WHERE ip_address = ?", "198.51.100.231").Scan(&count); err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 2 {
		t.Fatalf("rows = %d, want 2 (each visit is its own record)", count)
	}
}

// TestNoAutoRedirectInCollector guards the navigation policy that broke the first
// live test: the collector forwarded the victim the instant the GPS prompt was
// answered, before any credentials could be typed.
func TestNoAutoRedirectInCollector(t *testing.T) {
	page := renderCollector(t)

	// The collector may expose the URL for templates, but it must not navigate on
	// its own; forwarding is a template decision.
	if !contains(page, "templateOwnsNavigation") {
		t.Fatal("collector does not gate navigation on the template")
	}
	if !contains(page, "data-auto-redirect") {
		t.Fatal("there is no opt-in for one-page templates")
	}
	if !contains(page, "__sbRedirect") {
		t.Fatal("the redirect URL is not exposed to templates")
	}
	// The old shape navigated unconditionally right after sending the merge.
	if contains(page, "post(merged);\n      navigateAway();") {
		t.Fatal("collector still navigates immediately after collection")
	}
}

// TestClientSIDSentByDefault checks the collector attaches the session id.
func TestClientSIDSentByDefault(t *testing.T) {
	page := renderCollector(t)
	if !contains(page, "payload.client_sid = SID") {
		t.Fatal("payloads do not carry client_sid")
	}
	if !contains(page, "crypto.randomUUID") {
		t.Fatal("session id is not generated with a real UUID")
	}
}

// renderCollector renders a page and returns the injected collector script.
func renderCollector(t *testing.T) string {
	t.Helper()
	r := templatengine.NewRenderer()
	return r.Render(
		`<html><body><form><input name="u"></form></body></html>`,
		map[string]interface{}{"cid": "abc123", "redirect": "https://example.com/real"},
		nil,
	)
}

// contains is a tiny substring check so the assertions read plainly.
func contains(haystack, needle string) bool {
	return len(needle) == 0 || indexOf(haystack, needle) >= 0
}

func indexOf(haystack, needle string) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}
