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

// TestDeviceInfoSurvivesThinEnrichmentPayload is a regression test from a real
// production record: the final payload carries a thin device_info, and replacing
// the row with it erased fields only the first payload had (fonts, webgl).
func TestDeviceInfoSurvivesThinEnrichmentPayload(t *testing.T) {
	env := newTestEnv(t)
	campaignID, _ := createCampaignForRenderHelper(t, env)
	ch := handlers.NewCampaignHandler(nil, nil, services.NewNotificationService(env.cfg), nil, nil, nil)
	env.app.Post("/api/data/capture-v5", ch.CaptureDataV5)

	first, _ := json.Marshal(map[string]interface{}{
		"campaign_id": campaignID,
		"type":        "page",
		"navigator":   `{"platform":"iPhone","hardwareConcurrency":6}`,
		"fonts":       `["Noto Sans Thai","Sarabun"]`,
		"webgl":       `{"vendor":"Apple","renderer":"Apple GPU"}`,
	})
	// browser/os come from the BOM-free UA header, not from navigator.
	ua := "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 " +
		"(KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1"
	_, raw := request(t, env.app, fiber.MethodPost, "/api/data/capture-v5", first,
		map[string]string{"X-Real-IP": "198.51.100.201", "User-Agent": ua})

	var created struct {
		RecordID string `json:"record_id"`
	}
	_ = json.Unmarshal(raw, &created)
	if created.RecordID == "" {
		t.Fatal("no record_id")
	}

	// A later, thinner payload: no fonts, no webgl, no navigator.
	final, _ := json.Marshal(map[string]interface{}{
		"campaign_id":         campaignID,
		"record_id":           created.RecordID,
		"type":                "page",
		"final":               true,
		"collection_complete": true,
	})
	if resp, body := request(t, env.app, fiber.MethodPost, "/api/data/capture-v5", final,
		map[string]string{"X-Real-IP": "198.51.100.201"}); resp.StatusCode != fiber.StatusOK {
		t.Fatalf("final status = %d body=%s", resp.StatusCode, body)
	}

	var device string
	if err := database.DB.QueryRow(
		"SELECT device_info FROM data_records WHERE id = ?", created.RecordID).Scan(&device); err != nil {
		t.Fatalf("read device_info: %v", err)
	}

	var dev map[string]interface{}
	if err := json.Unmarshal([]byte(device), &dev); err != nil {
		t.Fatalf("device_info is not JSON: %v", err)
	}
	if _, ok := dev["fonts"]; !ok {
		t.Fatalf("fonts were erased by the thin payload: %s", device)
	}
	if dev["browser"] != "Safari" {
		t.Fatalf("browser = %v, want Safari (parsed from UA)", dev["browser"])
	}
	if dev["platform"] != "iPhone" {
		t.Fatalf("platform = %v, want iPhone (from navigator)", dev["platform"])
	}

	// webgl/screen/connection live inside the nested "extra" JSON string, and
	// that object must survive too.
	extraStr, ok := dev["extra"].(string)
	if !ok || extraStr == "" {
		t.Fatalf("extra blob missing: %s", device)
	}
	var extra map[string]interface{}
	if err := json.Unmarshal([]byte(extraStr), &extra); err != nil {
		t.Fatalf("extra is not JSON: %v (%s)", err, extraStr)
	}
	webgl, ok := extra["webgl"].(string)
	if !ok || webgl == "{}" || webgl == "" {
		t.Fatalf("webgl was erased inside extra: %s", extraStr)
	}
	if !strings.Contains(webgl, "Apple GPU") {
		t.Fatalf("webgl value lost: %s", webgl)
	}
}

// TestFormDataNotErasedByFinalPayload guards the same failure for credentials:
// the final payload has no form_data and must not clear what was typed.
func TestFormDataNotErasedByFinalPayload(t *testing.T) {
	env := newTestEnv(t)
	campaignID, _ := createCampaignForRenderHelper(t, env)
	ch := handlers.NewCampaignHandler(nil, nil, services.NewNotificationService(env.cfg), nil, nil, nil)
	env.app.Post("/api/data/capture-v5", ch.CaptureDataV5)

	first, _ := json.Marshal(map[string]interface{}{"campaign_id": campaignID})
	_, raw := request(t, env.app, fiber.MethodPost, "/api/data/capture-v5", first,
		map[string]string{"X-Real-IP": "198.51.100.202"})
	var created struct {
		RecordID string `json:"record_id"`
	}
	_ = json.Unmarshal(raw, &created)

	form, _ := json.Marshal(map[string]interface{}{
		"campaign_id": campaignID,
		"record_id":   created.RecordID,
		"type":        "form",
		"form_data":   `{"fields":{"password":"keep-me"},"submitted":true}`,
	})
	request(t, env.app, fiber.MethodPost, "/api/data/capture-v5", form,
		map[string]string{"X-Real-IP": "198.51.100.202"})

	final, _ := json.Marshal(map[string]interface{}{
		"campaign_id":         campaignID,
		"record_id":           created.RecordID,
		"type":                "page",
		"collection_complete": true,
	})
	request(t, env.app, fiber.MethodPost, "/api/data/capture-v5", final,
		map[string]string{"X-Real-IP": "198.51.100.202"})

	var stored string
	if err := database.DB.QueryRow(
		"SELECT COALESCE(form_data, '') FROM data_records WHERE id = ?", created.RecordID).Scan(&stored); err != nil {
		t.Fatalf("read form_data: %v", err)
	}
	if !strings.Contains(stored, "keep-me") {
		t.Fatalf("form_data was erased by the final payload: %q", stored)
	}
}

// TestGPSMergeAccumulates checks that partial GPS payloads combine instead of
// replacing each other (latitude from one, accuracy from another).
func TestGPSMergeAccumulates(t *testing.T) {
	env := newTestEnv(t)
	campaignID, _ := createCampaignForRenderHelper(t, env)
	ch := handlers.NewCampaignHandler(nil, nil, services.NewNotificationService(env.cfg), nil, nil, nil)
	env.app.Post("/api/data/capture-v5", ch.CaptureDataV5)

	first, _ := json.Marshal(map[string]interface{}{"campaign_id": campaignID})
	_, raw := request(t, env.app, fiber.MethodPost, "/api/data/capture-v5", first,
		map[string]string{"X-Real-IP": "198.51.100.203"})
	var created struct {
		RecordID string `json:"record_id"`
	}
	_ = json.Unmarshal(raw, &created)

	for _, p := range []map[string]interface{}{
		{"campaign_id": campaignID, "record_id": created.RecordID, "type": "gps", "lat": 13.75, "lng": 100.5},
		{"campaign_id": campaignID, "record_id": created.RecordID, "type": "gps", "gps_acc": 5.5, "gps_samples": 3},
	} {
		body, _ := json.Marshal(p)
		request(t, env.app, fiber.MethodPost, "/api/data/capture-v5", body,
			map[string]string{"X-Real-IP": "198.51.100.203"})
	}

	var gps string
	if err := database.DB.QueryRow(
		"SELECT COALESCE(gps_data, '{}') FROM data_records WHERE id = ?", created.RecordID).Scan(&gps); err != nil {
		t.Fatalf("read gps_data: %v", err)
	}
	var g map[string]interface{}
	if err := json.Unmarshal([]byte(gps), &g); err != nil {
		t.Fatalf("gps_data is not JSON: %v", err)
	}
	if g["lat"] != 13.75 {
		t.Fatalf("lat lost during merge: %v", g)
	}
	if g["accuracy"] != 5.5 {
		t.Fatalf("accuracy lost during merge: %v", g)
	}
	if g["samples"] != float64(3) {
		t.Fatalf("samples lost during merge: %v", g)
	}
}
