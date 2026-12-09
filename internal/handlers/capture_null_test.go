package handlers_test

import (
	"encoding/json"
	"testing"

	"github.com/gofiber/fiber/v3"

	"spider-bot/internal/database"
)

// TestCaptureWithoutCampaignID proves an anonymous capture (no campaign id)
// stores SQL NULL instead of an empty string, so the foreign key holds on
// PostgreSQL and the row is still recorded.
func TestCaptureWithoutCampaignID(t *testing.T) {
	env := newTestEnv(t)

	body, _ := json.Marshal(map[string]interface{}{
		"lat":        13.7563,
		"lng":        100.5018,
		"accuracy":   7.5,
		"user_agent": "anonymous-capture",
		"battery":    `{"level":55,"charging":false}`,
	})

	resp, raw := request(t, env.app, fiber.MethodPost, "/api/data/capture", body,
		map[string]string{"X-Real-IP": "198.51.100.44"})
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("capture status = %d body=%s", resp.StatusCode, raw)
	}

	var nullCount, emptyCount int
	if err := database.DB.QueryRow(
		"SELECT COUNT(*) FROM data_records WHERE campaign_id IS NULL").Scan(&nullCount); err != nil {
		t.Fatalf("count null campaign ids: %v", err)
	}
	if err := database.DB.QueryRow(
		"SELECT COUNT(*) FROM data_records WHERE campaign_id = ''").Scan(&emptyCount); err != nil {
		t.Fatalf("count empty campaign ids: %v", err)
	}

	if nullCount < 1 {
		t.Fatalf("expected at least one row with NULL campaign_id, got %d (empty strings: %d)", nullCount, emptyCount)
	}
	if emptyCount != 0 {
		t.Fatalf("found %d rows with an empty-string campaign_id; expected NULL", emptyCount)
	}

	var ip string
	if err := database.DB.QueryRow(
		"SELECT ip_address FROM data_records WHERE campaign_id IS NULL ORDER BY created_at DESC LIMIT 1").Scan(&ip); err != nil {
		t.Fatalf("read ip: %v", err)
	}
	if ip != "198.51.100.44" {
		t.Fatalf("captured ip = %q, want 198.51.100.44", ip)
	}
}
