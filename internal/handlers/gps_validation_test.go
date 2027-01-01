package handlers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"spider-bot/internal/database"
	"spider-bot/internal/handlers"
	"spider-bot/internal/services"

	"github.com/gofiber/fiber/v3"
)

// TestGPSRangeValidationGuardsTheRecord is the regression test for the accuracy
// gap: the collector's lat/lng/accuracy are trusted for structure but were stored
// as-is, so a malformed client or a bot could put lat=999 into a record and every
// map and report that read it would show a place that does not exist.
//
// The handler now range-checks each GPS field, so an out-of-world value is
// dropped instead of poisoning the row.
func TestGPSRangeValidationGuardsTheRecord(t *testing.T) {
	env := newTestEnv(t)
	campaignID, _ := createCampaignForRenderHelper(t, env)
	ch := handlers.NewCampaignHandler(nil, nil, services.NewNotificationService(env.cfg), nil, nil, nil)
	env.app.Post("/api/data/capture-v5", ch.CaptureDataV5)

	hdr := map[string]string{"X-Real-IP": "198.51.100.231"}

	cases := []struct {
		name    string
		lat     float64
		lng     float64
		acc     float64
		wantLat bool // whether lat should survive into gps_data
		wantLng bool
		wantAcc bool
	}{
		{"valid fix", 13.75, 100.5, 6.0, true, true, true},
		{"boundary lat", 90, 0, 0, true, true, true},
		{"boundary lng", 0, 180, 0, true, true, true},
		{"lat out of range", 999, 100.5, 6.0, false, true, true},
		{"lng out of range", 13.75, -500, 6.0, true, false, true},
		{"negative accuracy", 13.75, 100.5, -5, true, true, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sid := "sid-" + tc.name
			payload := map[string]interface{}{
				"campaign_id": campaignID, "client_sid": sid, "type": "gps",
				"lat": tc.lat, "lng": tc.lng, "gps_acc": tc.acc,
			}
			body, _ := json.Marshal(payload)
			resp, raw := request(t, env.app, fiber.MethodPost, "/api/data/capture-v5", body, hdr)
			if resp.StatusCode != fiber.StatusOK {
				t.Fatalf("capture status = %d body=%s", resp.StatusCode, raw)
			}

			var gpsJSON string
			if err := database.DB.QueryRow(
				"SELECT COALESCE(gps_data,'{}') FROM data_records WHERE client_sid = ?", sid,
			).Scan(&gpsJSON); err != nil {
				t.Fatalf("read row: %v", err)
			}
			var g map[string]interface{}
			if err := json.Unmarshal([]byte(gpsJSON), &g); err != nil {
				t.Fatalf("decode gps_data %q: %v", gpsJSON, err)
			}

			_, hasLat := g["lat"]
			_, hasLng := g["lng"]
			_, hasAcc := g["accuracy"]

			if hasLat != tc.wantLat {
				t.Fatalf("lat present = %v, want %v (gps_data=%s)", hasLat, tc.wantLat, gpsJSON)
			}
			if hasLng != tc.wantLng {
				t.Fatalf("lng present = %v, want %v (gps_data=%s)", hasLng, tc.wantLng, gpsJSON)
			}
			if hasAcc != tc.wantAcc {
				t.Fatalf("accuracy present = %v, want %v (gps_data=%s)", hasAcc, tc.wantAcc, gpsJSON)
			}
		})
	}
}

// TestTrustScoreIgnoresOutOfRangeGPS checks the same range rules apply to the
// trust computation: an out-of-world coordinate must not earn the GPS bonus.
//
// The trust score is computed in enrichAndNotify (a goroutine with a grace
// period), so this test wires a stub geo service and waits for enrichment to
// finish before reading the score back.
func TestTrustScoreIgnoresOutOfRangeGPS(t *testing.T) {
	env := newTestEnv(t)
	campaignID, _ := createCampaignForRenderHelper(t, env)

	ipSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"status":"success","country":"Thailand","countryCode":"TH",
			"regionName":"Bangkok","city":"Bangkok",
			"isp":"AIS","org":"AIS","as":"AS38","asname":"CAT",
			"mobile":false,"proxy":false,"hosting":false,
			"timezone":"Asia/Bangkok","query":"198.51.100.232"
		}`))
	}))
	defer ipSrv.Close()

	nomSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"display_name":"x","address":{}}`))
	}))
	defer nomSrv.Close()

	ch := handlers.NewCampaignHandler(nil, nil, services.NewNotificationService(env.cfg), nil, nil, nil)
	ch.SetGeoService(services.NewGeoService(ipSrv.URL, nomSrv.URL))
	ch.SetEnrichGrace(50 * time.Millisecond)
	env.app.Post("/api/data/capture-v5", ch.CaptureDataV5)

	hdr := map[string]string{"X-Real-IP": "198.51.100.232"}

	// A record with a valid fix and one with an out-of-world fix. The valid one
	// must score at least as high on the GPS signal. collection_complete triggers
	// the enrichment goroutine that computes the trust score.
	validBody, _ := json.Marshal(map[string]interface{}{
		"campaign_id": campaignID, "client_sid": "trust-valid", "type": "gps",
		"lat": 13.75, "lng": 100.5, "gps_acc": 6.0,
		"collection_complete": true,
	})
	badBody, _ := json.Marshal(map[string]interface{}{
		"campaign_id": campaignID, "client_sid": "trust-bad", "type": "gps",
		"lat": 999, "lng": 100.5, "gps_acc": 6.0,
		"collection_complete": true,
	})

	for _, body := range [][]byte{validBody, badBody} {
		resp, raw := request(t, env.app, fiber.MethodPost, "/api/data/capture-v5", body, hdr)
		if resp.StatusCode != fiber.StatusOK {
			t.Fatalf("capture status = %d body=%s", resp.StatusCode, raw)
		}
	}

	// Wait for the enrichment goroutines (grace 50ms + work) to land the trust score.
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		var n int
		if err := database.DB.QueryRow(
			"SELECT COUNT(*) FROM data_records WHERE trust_score > 0").Scan(&n); err == nil && n >= 2 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	trustOf := func(sid string) int {
		var score int
		if err := database.DB.QueryRow(
			"SELECT COALESCE(trust_score,0) FROM data_records WHERE client_sid = ?", sid,
		).Scan(&score); err != nil {
			t.Fatalf("read trust: %v", err)
		}
		return score
	}

	valid := trustOf("trust-valid")
	bad := trustOf("trust-bad")
	if valid <= bad {
		t.Fatalf("valid GPS fix (trust %d) should score at least as high as out-of-range (trust %d)", valid, bad)
	}
}
