package handlers_test

import (
	"testing"

	"spider-bot/internal/database"
	"spider-bot/internal/services"

	"github.com/google/uuid"
)

// TestZeroClickCounters locks in the parameterised counter updates.
func TestZeroClickCounters(t *testing.T) {
	newTestEnv(t) // sets up the database + seeds

	var targetID, adminID string
	if err := database.DB.QueryRow("SELECT id FROM targets LIMIT 1").Scan(&targetID); err != nil {
		t.Fatalf("target: %v", err)
	}
	if err := database.DB.QueryRow("SELECT id FROM users WHERE username='admin'").Scan(&adminID); err != nil {
		t.Fatalf("admin: %v", err)
	}

	svc := services.NewZeroClickService()
	campaign, err := svc.CreateZeroClickCampaign("counter test 'x'", targetID, "line", "msg 'y'", "card", "", "", adminID)
	if err != nil {
		t.Fatalf("create campaign: %v", err)
	}

	// Quotes must survive parameterisation untouched.
	var name string
	if err := database.DB.QueryRow("SELECT name FROM zero_click_campaigns WHERE id = ?", campaign.ID.String()).Scan(&name); err != nil {
		t.Fatalf("read name: %v", err)
	}
	if name != "counter test 'x'" {
		t.Fatalf("name mangled: %q", name)
	}

	if err := svc.TrackPixel(campaign.ID.String(), "203.0.113.5", map[string]interface{}{
		"device_info": `{"os":"Android"}`,
		"location":    `{"city":"Bangkok"}`,
		"user_agent":  `agent 'quoted'`,
	}); err != nil {
		t.Fatalf("track pixel: %v", err)
	}
	if err := svc.TrackClick(campaign.ID.String(), "203.0.113.5"); err != nil {
		t.Fatalf("track click: %v", err)
	}
	if err := svc.TrackShare(campaign.ID.String()); err != nil {
		t.Fatalf("track share: %v", err)
	}

	var pixel, click, share int
	if err := database.DB.QueryRow(
		"SELECT pixel_count, click_count, share_count FROM zero_click_campaigns WHERE id = ?",
		campaign.ID.String()).Scan(&pixel, &click, &share); err != nil {
		t.Fatalf("read counters: %v", err)
	}
	if pixel != 1 || click != 1 || share != 1 {
		t.Fatalf("counters = pixel:%d click:%d share:%d, want 1/1/1", pixel, click, share)
	}

	// list must return the campaign for its owner
	list, total, err := svc.ListZeroClickCampaigns(adminID, 1, 20)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total < 1 || len(list) < 1 {
		t.Fatalf("list returned total=%d len=%d, want >= 1", total, len(list))
	}

	// soft delete then it must disappear from the list
	if err := svc.DeleteZeroClickCampaign(campaign.ID.String()); err != nil {
		t.Fatalf("delete: %v", err)
	}
	_, totalAfter, err := svc.ListZeroClickCampaigns(adminID, 1, 50)
	if err != nil {
		t.Fatalf("list after delete: %v", err)
	}
	if totalAfter != total-1 {
		t.Fatalf("total after delete = %d, want %d", totalAfter, total-1)
	}
}

// TestDomainRotationIncrementsCounter covers the B6 domain pool behaviour.
func TestDomainRotationIncrementsCounter(t *testing.T) {
	newTestEnv(t)

	var count int
	if err := database.DB.QueryRow("SELECT COUNT(*) FROM domains").Scan(&count); err != nil {
		t.Fatalf("count domains: %v", err)
	}
	if count != 5 {
		t.Fatalf("seeded domains = %d, want 5", count)
	}

	svc := services.NewDomainService()
	first, err := svc.RotateDomains()
	if err != nil {
		t.Fatalf("rotate: %v", err)
	}
	if len(first) != 5 {
		t.Fatalf("rotation returned %d domains, want 5", len(first))
	}

	var rotations int
	if err := database.DB.QueryRow(
		"SELECT rotation_count FROM domains WHERE domain = ?", first[0]).Scan(&rotations); err != nil {
		t.Fatalf("read rotation count: %v", err)
	}
	if rotations != 1 {
		t.Fatalf("rotation_count = %d, want 1", rotations)
	}

	// second call must pick a different (less used) domain
	second, err := svc.RotateDomains()
	if err != nil {
		t.Fatalf("rotate 2: %v", err)
	}
	if second[0] == first[0] {
		t.Fatalf("second rotation reused %q, expected the next least-used domain", first[0])
	}

	// health check bookkeeping
	if err := svc.HealthCheckDomain(first[0], "blocked"); err != nil {
		t.Fatalf("health check: %v", err)
	}
	var status string
	var checks int
	if err := database.DB.QueryRow(
		"SELECT status, health_checks FROM domains WHERE domain = ?", first[0]).Scan(&status, &checks); err != nil {
		t.Fatalf("read health: %v", err)
	}
	if status != "blocked" || checks != 1 {
		t.Fatalf("health = %q/%d, want blocked/1", status, checks)
	}

	_ = uuid.Nil
}
