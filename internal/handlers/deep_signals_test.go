package handlers_test

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"spider-bot/internal/database"
	"spider-bot/internal/handlers"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"

	"github.com/gofiber/fiber/v3"
	"github.com/valyala/fasthttp"
	"github.com/valyala/fasthttp/fasthttputil"
)

// The deep-signal columns (bot_detected, interaction_data, environment_data) are
// the answer to "is this a real person, and what did their device do". These
// tests walk the whole path: collector payload -> CaptureDataV5 -> columns ->
// hits list/detail JSON -> realtime feed query, so a regression anywhere in the
// chain fails here instead of in production.

func registerCaptureV5(t *testing.T, env *testEnv) *handlers.CampaignHandler {
	t.Helper()
	ch := handlers.NewCampaignHandler(nil, nil, services.NewNotificationService(env.cfg), nil, nil, nil)
	env.app.Post("/api/data/capture-v5", ch.CaptureDataV5)
	env.app.Post("/api/v1/events", ch.CaptureDataV5)
	return ch
}

func registerHits(t *testing.T, env *testEnv) {
	t.Helper()
	hh := handlers.NewHitsHandler(services.NewNotificationService(env.cfg), nil)
	env.app.Get("/api/data/hits", hh.ListHits, middleware.Auth())
	env.app.Get("/api/data/hits/:id", hh.HitDetail, middleware.Auth())
}

func deepSignalsPayload(t *testing.T, sid string) []byte {
	t.Helper()
	body, err := json.Marshal(map[string]interface{}{
		"campaign_id":   "test-campaign",
		"client_sid":    sid,
		"type":          "page",
		"bot_detection": `{"webdriver":true,"headless_chrome":false,"plugins_empty":false}`,
		"environment":   `{"color_gamut":"p3","forced_colors":false,"reduced_motion":false,"color_scheme":"light","local_storage":true,"indexeddb":true,"service_worker":false}`,
		"capabilities":  `{"bluetooth":true,"usb":false,"wasm":true}`,
		"interaction":   `{"visible_ms":1200,"hidden_count":0,"scroll_depth_pct":40,"scroll_events":2,"click_events":1}`,
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	return body
}

// TestCaptureV5StoresDeepSignalColumns proves a capture carrying the new deep
// blobs lands in the dedicated columns, not only inside device_info.
func TestCaptureV5StoresDeepSignalColumns(t *testing.T) {
	env := newTestEnv(t)
	registerCaptureV5(t, env)

	resp, raw := request(t, env.app, fiber.MethodPost, "/api/data/capture-v5",
		deepSignalsPayload(t, "sid-deep-1"),
		map[string]string{"X-Real-IP": "203.0.113.10"})
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("capture-v5 status = %d body=%s", resp.StatusCode, raw)
	}
	if !decode(t, raw)["success"].(bool) {
		t.Fatalf("capture-v5 not successful: %s", raw)
	}

	var botDetected int
	var interactionData, environmentData, deviceInfo string
	err := database.DB.QueryRow(
		"SELECT COALESCE(bot_detected, 0), COALESCE(interaction_data, ''), COALESCE(environment_data, ''), COALESCE(CAST(device_info AS TEXT), '') FROM data_records WHERE client_sid = ?",
		"sid-deep-1").Scan(&botDetected, &interactionData, &environmentData, &deviceInfo)
	if err != nil {
		t.Fatalf("read record: %v", err)
	}
	if botDetected != 1 {
		t.Fatalf("bot_detected = %d, want 1 (webdriver=true)", botDetected)
	}
	if !strings.Contains(interactionData, "scroll_depth_pct") {
		t.Fatalf("interaction_data missing scroll_depth_pct: %q", interactionData)
	}
	if !strings.Contains(environmentData, "color_gamut") {
		t.Fatalf("environment_data missing color_gamut: %q", environmentData)
	}
	// The blobs must also ride inside device_info so the hits detail and the
	// LINE report can read them without a second query.
	if !strings.Contains(deviceInfo, "bot_detection") || !strings.Contains(deviceInfo, "interaction") {
		t.Fatalf("device_info missing deep blobs: %q", deviceInfo)
	}
}

// TestCaptureV5BotDetectionNegative proves a clean browser is not flagged: the
// column stays 0 when no automation signal is positive.
func TestCaptureV5BotDetectionNegative(t *testing.T) {
	env := newTestEnv(t)
	registerCaptureV5(t, env)

	body, _ := json.Marshal(map[string]interface{}{
		"campaign_id":   "test-campaign",
		"client_sid":    "sid-deep-clean",
		"bot_detection": `{"webdriver":false,"headless_chrome":false,"headless":false,"call_phantom":false,"nightmare":false,"selenium":false,"plugins_empty":false}`,
	})
	resp, raw := request(t, env.app, fiber.MethodPost, "/api/data/capture-v5", body,
		map[string]string{"X-Real-IP": "203.0.113.11"})
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("capture-v5 status = %d body=%s", resp.StatusCode, raw)
	}

	var botDetected int
	if err := database.DB.QueryRow(
		"SELECT COALESCE(bot_detected, 0) FROM data_records WHERE client_sid = ?",
		"sid-deep-clean").Scan(&botDetected); err != nil {
		t.Fatalf("read record: %v", err)
	}
	if botDetected != 0 {
		t.Fatalf("bot_detected = %d, want 0 for a clean browser", botDetected)
	}
}

// TestCaptureV5MergePreservesDeepSignals proves the parallel-payload merge keeps
// every deep signal on one row: the collector sends bot detection with the first
// batch and interaction with the final one, sharing client_sid.
func TestCaptureV5MergePreservesDeepSignals(t *testing.T) {
	env := newTestEnv(t)
	registerCaptureV5(t, env)
	const sid = "sid-deep-merge"

	first, _ := json.Marshal(map[string]interface{}{
		"campaign_id":   "test-campaign",
		"client_sid":    sid,
		"type":          "page",
		"bot_detection": `{"webdriver":false,"plugins_empty":true}`,
	})
	resp, raw := request(t, env.app, fiber.MethodPost, "/api/v1/events", first,
		map[string]string{"X-Real-IP": "203.0.113.12"})
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("first payload status = %d body=%s", resp.StatusCode, raw)
	}

	second, _ := json.Marshal(map[string]interface{}{
		"campaign_id": "test-campaign",
		"client_sid":  sid,
		"type":        "final",
		"interaction": `{"visible_ms":5000,"click_events":3}`,
		"environment": `{"color_gamut":"srgb"}`,
	})
	resp, raw = request(t, env.app, fiber.MethodPost, "/api/v1/events", second,
		map[string]string{"X-Real-IP": "203.0.113.12"})
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("second payload status = %d body=%s", resp.StatusCode, raw)
	}

	var rows int
	if err := database.DB.QueryRow(
		"SELECT COUNT(*) FROM data_records WHERE client_sid = ?", sid).Scan(&rows); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if rows != 1 {
		t.Fatalf("client_sid split across %d rows, want 1", rows)
	}

	var botDetected int
	var interactionData, environmentData string
	if err := database.DB.QueryRow(
		"SELECT COALESCE(bot_detected, 0), COALESCE(interaction_data, ''), COALESCE(environment_data, '') FROM data_records WHERE client_sid = ?",
		sid).Scan(&botDetected, &interactionData, &environmentData); err != nil {
		t.Fatalf("read merged record: %v", err)
	}
	if botDetected != 1 {
		t.Fatalf("bot_detected = %d, want 1 (plugins_empty=true)", botDetected)
	}
	if !strings.Contains(interactionData, "click_events") {
		t.Fatalf("merged row lost interaction_data: %q", interactionData)
	}
	if !strings.Contains(environmentData, "color_gamut") {
		t.Fatalf("merged row lost environment_data: %q", environmentData)
	}
}

// TestHitsListAndDetailExposeDeepSignals proves the admin API surfaces the new
// columns: the list row carries bot_detected, the detail carries all three.
func TestHitsListAndDetailExposeDeepSignals(t *testing.T) {
	env := newTestEnv(t)
	registerCaptureV5(t, env)
	registerHits(t, env)

	resp, raw := request(t, env.app, fiber.MethodPost, "/api/data/capture-v5",
		deepSignalsPayload(t, "sid-deep-hits"),
		map[string]string{"X-Real-IP": "203.0.113.13"})
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("capture-v5 status = %d body=%s", resp.StatusCode, raw)
	}

	var recordID string
	if err := database.DB.QueryRow(
		"SELECT CAST(id AS TEXT) FROM data_records WHERE client_sid = ?",
		"sid-deep-hits").Scan(&recordID); err != nil {
		t.Fatalf("read record id: %v", err)
	}

	auth := map[string]string{"Cookie": "jwt_token=" + loginToken(t, env)}

	resp, raw = request(t, env.app, fiber.MethodGet, "/api/data/hits?limit=50", nil, auth)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("hits list status = %d body=%s", resp.StatusCode, raw)
	}
	list := decode(t, raw)
	records, _ := list["data"].(map[string]interface{})["records"].([]interface{})
	found := false
	for _, item := range records {
		row, _ := item.(map[string]interface{})
		if row["id"] != recordID {
			continue
		}
		found = true
		// HitRow marshals bot_detected as a bool.
		if b, ok := row["bot_detected"].(bool); !ok || !b {
			t.Fatalf("hits list bot_detected = %v, want 1", row["bot_detected"])
		}
	}
	if !found {
		t.Fatalf("record %s missing from hits list", recordID)
	}

	resp, raw = request(t, env.app, fiber.MethodGet, "/api/data/hits/"+recordID, nil, auth)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("hits detail status = %d body=%s", resp.StatusCode, raw)
	}
	detail, _ := decode(t, raw)["data"].(map[string]interface{})
	if b, ok := detail["bot_detected"].(bool); !ok || !b {
		t.Fatalf("hits detail bot_detected = %v, want 1", detail["bot_detected"])
	}
	if s, _ := detail["interaction_data"].(string); !strings.Contains(s, "scroll_depth_pct") {
		t.Fatalf("hits detail interaction_data = %v", detail["interaction_data"])
	}
	if s, _ := detail["environment_data"].(string); !strings.Contains(s, "color_gamut") {
		t.Fatalf("hits detail environment_data = %v", detail["environment_data"])
	}
}

func loginToken(t *testing.T, env *testEnv) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"username": "admin", "password": "admin123"})
	resp, raw := request(t, env.app, fiber.MethodPost, "/api/auth/login", body, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("login status = %d body=%s", resp.StatusCode, raw)
	}
	for _, c := range resp.Cookies() {
		if c.Name == "jwt_token" {
			return c.Value
		}
	}
	if tok, ok := decode(t, raw)["token"].(string); ok {
		return tok
	}
	t.Fatal("login did not return a token")
	return ""
}

// TestRealtimeFeedQueryExposesBotDetected runs the exact UNION query the SSE
// handler uses against the test database. The handler itself streams forever
// (5s ticker), which app.Test cannot drain, so the query is the testable unit;
// TestRealtimeFeedSSEStream covers the wire format separately.
func TestRealtimeFeedQueryExposesBotDetected(t *testing.T) {
	env := newTestEnv(t)
	registerCaptureV5(t, env)

	resp, raw := request(t, env.app, fiber.MethodPost, "/api/data/capture-v5",
		deepSignalsPayload(t, "sid-deep-feed"),
		map[string]string{"X-Real-IP": "203.0.113.14"})
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("capture-v5 status = %d body=%s", resp.StatusCode, raw)
	}

	// Same query as AnalyticsHandler.GetRealtimeFeed, kept in sync by hand.
	cutoff := time.Now().UTC().Add(-5 * time.Minute).Format("2006-01-02 15:04:05")
	rows, err := database.DB.Query(
		"SELECT * FROM ("+
			"SELECT CAST(dr.id AS TEXT), "+
			"COALESCE(CAST(dr.campaign_id AS TEXT), CAST(dr.zero_campaign_id AS TEXT), ''), "+
			"COALESCE(CAST(dr.ip_address AS TEXT), ''), "+
			"COALESCE(CAST(dr.gps_data AS TEXT), '{}'), "+
			"COALESCE(CAST(dr.created_at AS TEXT), ''), "+
			"COALESCE(c.name, z.name, ''), "+
			"CASE WHEN dr.zero_campaign_id IS NOT NULL THEN 'zero_click' ELSE 'phishing' END, "+
			"COALESCE(dr.bot_detected, 0), "+
			"COALESCE(CAST(dr.device_info AS TEXT), '{}') "+
			"FROM data_records dr "+
			"LEFT JOIN campaigns c ON c.id = dr.campaign_id "+
			"LEFT JOIN zero_click_campaigns z ON z.id = dr.zero_campaign_id "+
			"WHERE dr.created_at > ? "+
			"UNION ALL "+
			"SELECT CAST(e.id AS TEXT), CAST(e.campaign_id AS TEXT), "+
			"COALESCE(CAST(e.ip_address AS TEXT), ''), '{}', "+
			"COALESCE(CAST(e.created_at AS TEXT), ''), "+
			"COALESCE(z.name, ''), 'zero_click_click', 0, "+
			"COALESCE((SELECT CAST(x.device_info AS TEXT) FROM data_records x "+
			"WHERE x.zero_campaign_id = e.campaign_id ORDER BY x.created_at DESC LIMIT 1), '{}') "+
			"FROM zero_click_events e "+
			"LEFT JOIN zero_click_campaigns z ON z.id = e.campaign_id "+
			"WHERE e.event_type = 'click' AND e.created_at > ? "+
			") AS feed ORDER BY 5 DESC LIMIT 20", cutoff, cutoff)
	if err != nil {
		t.Fatalf("feed query: %v", err)
	}
	defer rows.Close()

	found := false
	for rows.Next() {
		var id, campaignID, ip, gps, createdAt, campaignName, source string
		var botDetected int
		var deviceInfo string
		if err := rows.Scan(&id, &campaignID, &ip, &gps, &createdAt, &campaignName, &source, &botDetected, &deviceInfo); err != nil {
			t.Fatalf("scan feed row: %v", err)
		}
		if ip == "203.0.113.14" {
			found = true
			if botDetected != 1 {
				t.Fatalf("feed row bot_detected = %d, want 1", botDetected)
			}
		}
	}
	if !found {
		t.Fatal("captured record missing from realtime feed query")
	}
}

// TestCollectorSendsDeepSignalFamilies pins the client-side contract: capture.js
// must send bot_detection/environment/capabilities with the first batch and
// interaction with the final merge, under the exact keys CaptureDataV5 reads.
func TestCollectorSendsDeepSignalFamilies(t *testing.T) {
	page := renderCollector(t)
	for _, needle := range []string{
		"botDetection()",
		"environmentProbes()",
		"capabilityProbes()",
		"interactionSnapshot()",
		"extras.bot_detection",
		"extras.environment",
		"extras.capabilities",
		"merged.interaction",
		// bot signal fields the server flags on (the collector names it
		// plugins_empty; the server accepts both spellings)
		"webdriver",
		"headless_chrome",
		"call_phantom",
		"nightmare",
		"selenium",
		"plugins_empty",
		// interaction fields the report reads
		"visible_ms",
		"scroll_depth_pct",
		"click_events",
		"orientation_changes",
		"motion_max_g",
	} {
		if !contains(page, needle) {
			t.Fatalf("rendered collector is missing %q", needle)
		}
	}
}

// TestRealtimeFeedSSEStream drives the actual SSE endpoint over a real listener
// and reads the first event: the stream must open as text/event-stream and the
// first payload must carry bot_detected.
func TestRealtimeFeedSSEStream(t *testing.T) {
	env := newTestEnv(t)
	registerCaptureV5(t, env)
	ah := handlers.NewAnalyticsHandler(nil)
	env.app.Get("/api/analytics/realtime", ah.GetRealtimeFeed, middleware.Auth())

	resp, raw := request(t, env.app, fiber.MethodPost, "/api/data/capture-v5",
		deepSignalsPayload(t, "sid-deep-sse"),
		map[string]string{"X-Real-IP": "203.0.113.15"})
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("capture-v5 status = %d body=%s", resp.StatusCode, raw)
	}

	// Fiber v3's App is a fasthttp handler, not an http.Handler, so the SSE
	// stream is served over an in-memory listener instead of httptest.
	listener := fasthttputil.NewInmemoryListener()
	server := &fasthttp.Server{Handler: env.app.Handler()}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	defer func() {
		_ = listener.Close()
		_ = server.Shutdown()
		<-done
	}()

	req, err := http.NewRequest(http.MethodGet, "http://inmemory/api/analytics/realtime", nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	req.Header.Set("Cookie", "jwt_token="+loginToken(t, env))

	client := &http.Client{Timeout: 10 * time.Second}
	client.Transport = &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return listener.Dial()
		},
	}
	res, err := client.Do(req)
	if err != nil {
		t.Fatalf("SSE request: %v", err)
	}
	defer res.Body.Close()

	if ct := res.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("Content-Type = %q, want text/event-stream", ct)
	}

	scanner := bufio.NewScanner(res.Body)
	deadline := time.After(10 * time.Second)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		select {
		case <-deadline:
			t.Fatal("no data line within 10s")
		default:
		}
		var payload map[string]interface{}
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data:")), &payload); err != nil {
			t.Fatalf("decode SSE payload %q: %v", line, err)
		}
		events, _ := payload["records"].([]interface{})
		if len(events) == 0 {
			continue
		}
		for _, item := range events {
			row, _ := item.(map[string]interface{})
			if row["ip_address"] == "203.0.113.15" {
				// The feed struct marshals bot_detected as a bool with omitempty.
				if b, ok := row["bot_detected"].(bool); !ok || !b {
					t.Fatalf("SSE row bot_detected = %v, want true", row["bot_detected"])
				}
				return
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scan SSE stream: %v", err)
	}
}
