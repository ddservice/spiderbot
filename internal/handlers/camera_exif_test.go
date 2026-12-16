package handlers_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"spider-bot/internal/database"
	"spider-bot/internal/handlers"
	"spider-bot/internal/services"

	"github.com/gofiber/fiber/v3"
)

// TestCameraUploadUsesEXIFGPS proves the no-prompt GPS path: a photo taken
// through the native picker still carries EXIF, so its coordinates reach
// gps_data even when the browser geolocation was never granted.
func TestCameraUploadUsesEXIFGPS(t *testing.T) {
	env := newTestEnv(t)
	campaignID, _ := createCampaignForRenderHelper(t, env)

	ch := handlers.NewCampaignHandler(nil, nil, services.NewNotificationService(env.cfg), nil, nil, nil)
	env.app.Post("/api/data/capture-v5", ch.CaptureDataV5)
	env.app.Post("/camera", ch.CameraUpload)

	seed, _ := json.Marshal(map[string]interface{}{
		"campaign_id": campaignID,
		"client_sid":  "exif-visit",
		"type":        "page",
	})
	_, raw := request(t, env.app, fiber.MethodPost, "/api/data/capture-v5", seed,
		map[string]string{"X-Real-IP": "198.51.100.240"})
	var created struct {
		RecordID string `json:"record_id"`
	}
	if err := json.Unmarshal(raw, &created); err != nil || created.RecordID == "" {
		t.Fatalf("create visit: %v (%s)", err, raw)
	}

	img, err := os.ReadFile(filepath.Join("..", "utils", "testdata", "exif-gps.jpg"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("camera_side", "front")
	_ = mw.WriteField("campaign_id", campaignID)
	_ = mw.WriteField("record_id", created.RecordID)
	_ = mw.WriteField("photo_data", "data:image/jpeg;base64,"+base64.StdEncoding.EncodeToString(img))
	_ = mw.Close()

	resp, body := request(t, env.app, fiber.MethodPost, "/camera", buf.Bytes(),
		map[string]string{"Content-Type": mw.FormDataContentType()})
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("camera upload = %d body=%s", resp.StatusCode, body)
	}

	var gps, camera string
	if err := database.DB.QueryRow(
		"SELECT COALESCE(CAST(gps_data AS TEXT), ''), COALESCE(CAST(camera_data AS TEXT), '') FROM data_records WHERE id = ?",
		created.RecordID,
	).Scan(&gps, &camera); err != nil {
		t.Fatalf("read record: %v", err)
	}
	if !strings.Contains(gps, `"source":"exif"`) || !strings.Contains(gps, `"lat":13.758`) {
		t.Fatalf("gps_data does not carry EXIF coordinates: %s", gps)
	}
	if !strings.Contains(camera, "iPhone 15 Pro") {
		t.Fatalf("camera_data lost the EXIF model: %s", camera)
	}
}
