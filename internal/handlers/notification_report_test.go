package handlers_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"spider-bot/internal/database"
	"spider-bot/internal/handlers"
	"spider-bot/internal/services"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

// insertReportFixture creates a campaign owner (with LINE ID), a campaign and
// a fully-enriched data_record plus a camera row, mirroring what production
// stores after a completed capture.
func insertReportFixture(t *testing.T) (campaignID, recordID string) {
	t.Helper()

	var adminID string
	if err := database.DB.QueryRow("SELECT id FROM users WHERE username='admin'").Scan(&adminID); err != nil {
		t.Fatalf("admin lookup: %v", err)
	}
	if _, err := database.DB.Exec("UPDATE users SET line_id = ? WHERE id = ?", "U-report-test", adminID); err != nil {
		t.Fatalf("set line_id: %v", err)
	}

	var targetID, templateID string
	if err := database.DB.QueryRow("SELECT id FROM targets LIMIT 1").Scan(&targetID); err != nil {
		t.Fatalf("target lookup: %v", err)
	}
	if err := database.DB.QueryRow("SELECT id FROM templates LIMIT 1").Scan(&templateID); err != nil {
		t.Fatalf("template lookup: %v", err)
	}

	campaignID = uuid.New().String()
	if _, err := database.DB.Exec(
		`INSERT INTO campaigns (id, target_id, template_id, name, link, short_link, user_id, status, permissions, max_clicks, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, 'active', 'gps', 0, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		campaignID, targetID, templateID, "รายงานทดสอบ", "https://example.com", "/s/reporttest", adminID,
	); err != nil {
		t.Fatalf("insert campaign: %v", err)
	}

	deviceInfo, _ := json.Marshal(map[string]interface{}{
		"manufacturer":         "Apple",
		"model":                "iPhone",
		"application":          "unknown",
		"browser":              "Chrome",
		"os":                   "iOS",
		"hardware_concurrency": 4,
		"device_memory":        0,
		"max_touch_points":     5,
		"online":               true,
		"connection":           `{"effectiveType":"4g","downlink":10,"rtt":50}`,
		"extra":                `{"screen":"{\"width\":430,\"height\":932,\"devicePixelRatio\":3}"}`,
	})
	location, _ := json.Marshal(map[string]interface{}{
		"ip": "49.49.23.145", "country": "Thailand", "country_code": "TH",
		"region": "Chiang Mai", "city": "Chiang Mai",
		"isp": "Triple T Broadband Public Company Limited", "org": "3BB",
		"asn": "AS45758", "ip_type": "ISP/องค์กร", "ip_owner": "3BB",
		"ip_confidence": "ปานกลาง", "ip_radius_km": 20,
		"ip_source": "IP ที่เชื่อมต่อถึงเซิร์ฟเวอร์", "timezone": "Asia/Bangkok",
	})
	gpsData, _ := json.Marshal(map[string]interface{}{
		"lat": 18.754288, "lng": 99.017181, "accuracy": 5, "altitude": 307.241,
		"speed": 0, "source": "watch", "samples": 1,
		"gps_time": "2026-08-16T09:51:48+07:00",
	})

	recordID = uuid.New().String()
	if _, err := database.DB.Exec(
		`INSERT INTO data_records (id, campaign_id, ip_address, user_agent, device_info, gps_data, location,
			camera_data, osint_address, trust_score, touch_enabled, webvpn_detected, webrtc_leak, language, timezone, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, '{}', ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)`,
		recordID, campaignID, "49.49.23.145", "test-ua",
		string(deviceInfo), string(gpsData), string(location),
		"106/40 หมู่ 4 ตำบลหนองหอย อำเภอเมืองเชียงใหม่ จังหวัดเชียงใหม่ 50000",
		95, 1, 0, "49.49.23.145", "en-GB", "Asia/Bangkok",
	); err != nil {
		t.Fatalf("insert data_record: %v", err)
	}

	cameraData, _ := json.Marshal(map[string]interface{}{
		"front_url":  "/data/photos/" + campaignID + "/front_abc.jpg",
		"front_size": 143360,
		"back_url":   "/data/photos/" + campaignID + "/back_def.jpg",
		"back_size":  105472,
	})
	if _, err := database.DB.Exec(
		`INSERT INTO data_records (id, campaign_id, ip_address, user_agent, device_info, gps_data, location, camera_data, created_at)
		 VALUES (?, ?, ?, ?, '{}', '{}', '{}', ?, CURRENT_TIMESTAMP)`,
		uuid.New().String(), campaignID, "49.49.23.145", "test-ua", string(cameraData),
	); err != nil {
		t.Fatalf("insert camera record: %v", err)
	}

	return campaignID, recordID
}

// TestCaptureV5WithoutWebRTCStoresNull covers the production PostgreSQL bug:
// webrtc_leak is an `inet` column, so an empty string aborted the insert
// ("invalid input syntax for type inet") and the capture was silently lost.
// The handler must store NULL when WebRTC yields nothing valid.
func TestCaptureV5WithoutWebRTCStoresNull(t *testing.T) {
	env := newTestEnv(t)
	campaignID, _ := createCampaignForRenderHelper(t, env)

	ch := handlers.NewCampaignHandler(nil, nil, services.NewNotificationService(env.cfg), nil, nil, nil)
	env.app.Post("/api/data/capture-v5", ch.CaptureDataV5)

	body, _ := json.Marshal(map[string]interface{}{
		"campaign_id":   campaignID,
		"lat":           13.7563,
		"lng":           100.5018,
		"gps_acc":       8,
		"touch_enabled": true,
		"onLine":        true,
		// no webrtc_ip — the exact production scenario
	})
	resp, raw := request(t, env.app, fiber.MethodPost, "/api/data/capture-v5", body,
		map[string]string{"X-Real-IP": "203.0.113.55"})
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("capture status = %d body=%s", resp.StatusCode, raw)
	}

	var leak interface{}
	if err := database.DB.QueryRow(
		"SELECT webrtc_leak FROM data_records WHERE ip_address = ?", "203.0.113.55",
	).Scan(&leak); err != nil {
		t.Fatalf("read webrtc_leak: %v", err)
	}
	if leak != nil {
		t.Fatalf("webrtc_leak = %v, want NULL (empty string breaks inet columns on PostgreSQL)", leak)
	}
}

// TestSendFullCampaignReport verifies the merged LINE notification contains
// every report section, the GPS map button and both camera photos in ONE push.
func TestSendFullCampaignReport(t *testing.T) {
	env := newTestEnv(t)
	campaignID, recordID := insertReportFixture(t)

	env.cfg.LINEAccessToken = "test-token"
	env.cfg.BaseURL = "https://pub.example"

	var captured map[string]interface{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &captured)
		w.WriteHeader(200)
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	svc := services.NewNotificationService(env.cfg)
	svc.SetLineAPIURL(srv.URL)
	svc.SendFullCampaignReport(campaignID, recordID)

	msgs, ok := captured["messages"].([]interface{})
	if !ok {
		t.Fatalf("LINE payload missing messages: %v", captured)
	}
	if len(msgs) != 4 {
		t.Fatalf("messages = %d, want 4 (text + map button + 2 photos)", len(msgs))
	}

	text, _ := msgs[0].(map[string]interface{})["text"].(string)
	if text == "" {
		t.Fatal("first message is not text")
	}
	for _, want := range []string{
		"ข้อมูลทั่วไป", "Session Information",
		"คะแนนความน่าเชื่อถือ: 95/100 (สูง)",
		"สถานะออนไลน์: ใช่",
		"ผู้ผลิต: Apple", "รุ่นอุปกรณ์: iPhone", "แอปพลิเคชัน: ไม่ทราบ",
		"ความละเอียดหน้าจอ: 430 × 932", "Device Pixel Ratio: 3x",
		"CPU: 4 Cores", "Maximum Touch Points: 5",
		"Timezone: Asia/Bangkok", "ภาษา: en-GB",
		"ISP: Triple T Broadband Public Company Limited",
		"ASN: AS45758", "ประเภท IP: ISP/องค์กร", "เจ้าของเครือข่าย: 3BB",
		"ความน่าเชื่อถือ IP: ปานกลาง", "รัศมีประมาณ 20 กิโลเมตร",
		"VPN/Proxy: ไม่พบ (WebRTC IP ตรงกัน)",
		"106/40 หมู่ 4 ตำบลหนองหอย",
		"Latitude: 18.754288", "Longitude: 99.017181",
		"แหล่ง GPS: watch", "จำนวนตัวอย่าง: 1 ครั้ง",
		"ระดับความสูง: 307.241 เมตร",
		"ได้รับภาพครบ 2 กล้อง", "140 KB", "103 KB",
		"รองรับการแตะเพื่อดูภาพต้นฉบับ",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("report text missing %q", want)
		}
	}

	// Map button (template with uri action).
	tmplMsg, _ := msgs[1].(map[string]interface{})
	if tmplMsg["type"] != "template" {
		t.Fatalf("second message type = %v, want template", tmplMsg["type"])
	}
	tmpl, _ := tmplMsg["template"].(map[string]interface{})
	actions, _ := tmpl["actions"].([]interface{})
	if len(actions) == 0 {
		t.Fatal("map button template has no actions")
	}
	action, _ := actions[0].(map[string]interface{})
	uri, _ := action["uri"].(string)
	if !strings.Contains(uri, "google.com/maps?q=18.754288,99.017181") {
		t.Fatalf("map uri = %q", uri)
	}

	// Camera photos, public URLs via BaseURL, in the same push.
	for i, side := range []string{"front", "back"} {
		img, _ := msgs[2+i].(map[string]interface{})
		if img["type"] != "image" {
			t.Fatalf("message %d type = %v, want image", 2+i, img["type"])
		}
		prefix := "https://pub.example/data/photos/" + campaignID + "/" + side + "_"
		imgURL, _ := img["originalContentUrl"].(string)
		if !strings.HasPrefix(imgURL, prefix) {
			t.Fatalf("%s image url = %q, want prefix %q", side, imgURL, prefix)
		}
	}
}

// TestCaptureV5Enrichment verifies that a completed capture (collection_complete)
// triggers server-side enrichment: IP geolocation into location JSON, GPS
// reverse geocoding into osint_address and a trust score — against mocked
// ip-api/Nominatim servers (no real network).
func TestCaptureV5Enrichment(t *testing.T) {
	env := newTestEnv(t)

	ipSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"status":"success","country":"Thailand","countryCode":"TH",
			"regionName":"Chiang Mai","city":"Chiang Mai",
			"isp":"Triple T","org":"3BB","as":"AS45758","asname":"CAT",
			"mobile":false,"proxy":false,"hosting":false,
			"timezone":"Asia/Bangkok","query":"49.49.23.145"
		}`))
	}))
	defer ipSrv.Close()

	nomSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"display_name":"x",
			"address":{"road":"106/40 หมู่ 4","suburb":"ตำบลหนองหอย","city":"อำเภอเมืองเชียงใหม่","state":"จังหวัดเชียงใหม่","postcode":"50000","country":"Thailand"}
		}`))
	}))
	defer nomSrv.Close()

	var targetID, templateID, adminID string
	if err := database.DB.QueryRow("SELECT id FROM targets LIMIT 1").Scan(&targetID); err != nil {
		t.Fatalf("target: %v", err)
	}
	if err := database.DB.QueryRow("SELECT id FROM templates LIMIT 1").Scan(&templateID); err != nil {
		t.Fatalf("template: %v", err)
	}
	if err := database.DB.QueryRow("SELECT id FROM users WHERE username='admin'").Scan(&adminID); err != nil {
		t.Fatalf("admin: %v", err)
	}
	campaignID := uuid.New().String()
	if _, err := database.DB.Exec(
		`INSERT INTO campaigns (id, target_id, template_id, name, link, short_link, user_id, status, permissions, max_clicks, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, 'active', 'gps', 0, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		campaignID, targetID, templateID, "enrich test", "https://example.com", "/s/enrichtest", adminID,
	); err != nil {
		t.Fatalf("insert campaign: %v", err)
	}

	ch := handlers.NewCampaignHandler(nil, nil, services.NewNotificationService(env.cfg), nil, nil, nil)
	ch.SetGeoService(services.NewGeoService(ipSrv.URL, nomSrv.URL))
	ch.SetEnrichGrace(50 * time.Millisecond)
	env.app.Post("/api/data/capture-v5", ch.CaptureDataV5)

	body, _ := json.Marshal(map[string]interface{}{
		"campaign_id":         campaignID,
		"collection_complete": true,
		"lat":                 18.754288,
		"lng":                 99.017181,
		"gps_acc":             5,
		"gps_source":          "watch",
		"gps_samples":         1,
		"screen":              `{"width":430,"height":932,"devicePixelRatio":3}`,
		"timezone":            `{"timezone":"Asia/Bangkok","offset":420,"lang":"en-GB"}`,
		"language":            "en-GB",
		"touch_enabled":       true,
		"onLine":              true,
		"webrtc_ip":           "49.49.23.145",
	})
	resp, raw := request(t, env.app, fiber.MethodPost, "/api/data/capture-v5", body,
		map[string]string{"X-Real-IP": "49.49.23.145"})
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("capture status = %d body=%s", resp.StatusCode, raw)
	}

	// Enrichment runs in a goroutine — poll until the row is updated.
	var trustScore *int
	var osint, location string
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var ts interface{}
		if err := database.DB.QueryRow(
			"SELECT trust_score, COALESCE(osint_address,''), COALESCE(location,'') FROM data_records WHERE campaign_id = ? ORDER BY created_at DESC LIMIT 1",
			campaignID).Scan(&ts, &osint, &location); err == nil {
			if ts != nil {
				v := 0
				switch n := ts.(type) {
				case int64:
					v = int(n)
				case float64:
					v = int(n)
				}
				trustScore = &v
				break
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	if trustScore == nil {
		t.Fatal("enrichment did not set trust_score within 5s")
	}

	// GPS ≤10m (28) + city IP (14) + screen (12) + touch (8) + tz (5) + lang (3)
	// + WebRTC match (5) + online (5) = 80 → "สูง"
	if *trustScore != 80 {
		t.Fatalf("trust_score = %d, want 80", *trustScore)
	}
	if !strings.Contains(osint, "ตำบลหนองหอย") {
		t.Fatalf("osint_address = %q, want reverse-geocoded address", osint)
	}
	for _, want := range []string{"Thailand", "Chiang Mai", "AS45758", "3BB"} {
		if !strings.Contains(location, want) {
			t.Fatalf("location %q missing %q", location, want)
		}
	}
}
