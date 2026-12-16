package handlers_test

import (
	"testing"

	"spider-bot/internal/database"
	"spider-bot/internal/services"
)

// TestABTestGroupsByID covers the grouped test view that the A/B page uses:
// both campaigns share an ab_test_id, so listing and stopping act on the pair.
func TestABTestGroupsByID(t *testing.T) {
	newTestEnv(t)

	var targetID, adminID string
	if err := database.DB.QueryRow("SELECT id FROM targets LIMIT 1").Scan(&targetID); err != nil {
		t.Fatalf("target: %v", err)
	}
	if err := database.DB.QueryRow("SELECT id FROM users WHERE username='admin'").Scan(&adminID); err != nil {
		t.Fatalf("admin: %v", err)
	}
	rows, err := database.DB.Query("SELECT id FROM templates LIMIT 2")
	if err != nil {
		t.Fatalf("templates: %v", err)
	}
	defer rows.Close()
	var templates []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err == nil {
			templates = append(templates, id)
		}
	}
	if len(templates) < 2 {
		t.Fatalf("need 2 templates, got %d", len(templates))
	}

	svc := services.NewABTestService()
	campaigns, err := svc.CreateABTestCampaign(targetID, "grouped A/B", "message", adminID, templates[:2])
	if err != nil {
		t.Fatalf("create A/B test: %v", err)
	}
	if campaigns[0].ABTestID == nil || campaigns[1].ABTestID == nil {
		t.Fatal("A/B campaigns did not get an ab_test_id")
	}
	abTestID := campaigns[0].ABTestID.String()
	if abTestID != campaigns[1].ABTestID.String() {
		t.Fatal("the two groups do not share an ab_test_id")
	}

	list, err := svc.ListABTests(adminID)
	if err != nil {
		t.Fatalf("list A/B tests: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("listed %d tests, want 1", len(list))
	}
	detail, err := svc.CompareABResults(abTestID)
	if err != nil {
		t.Fatalf("compare A/B tests: %v", err)
	}
	if detail.GroupA.CampaignID == detail.GroupB.CampaignID {
		t.Fatal("group A and B returned the same campaign")
	}

	if err := svc.StopABTestByID(abTestID); err != nil {
		t.Fatalf("stop A/B test: %v", err)
	}
	var active int
	if err := database.DB.QueryRow(
		"SELECT COUNT(*) FROM campaigns WHERE CAST(ab_test_id AS TEXT) = ? AND status = 'active'",
		abTestID,
	).Scan(&active); err != nil {
		t.Fatalf("count active: %v", err)
	}
	if active != 0 {
		t.Fatalf("active campaigns after stop = %d, want 0", active)
	}
}
