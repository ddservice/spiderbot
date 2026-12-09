package handlers_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"spider-bot/internal/database"
	"spider-bot/internal/services"
)

// TestWebhookDeliveryAndSignature proves the delivery path end to end:
// payload shape, HMAC signature header, status bookkeeping and failure counter.
func TestWebhookDeliveryAndSignature(t *testing.T) {
	newTestEnv(t)

	type received struct {
		body      []byte
		signature string
		status    int
	}
	got := make(chan received, 2)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got <- received{body: body, signature: r.Header.Get("X-Webhook-Signature")}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	var adminID string
	if err := database.DB.QueryRow("SELECT id FROM users WHERE username='admin'").Scan(&adminID); err != nil {
		t.Fatalf("admin: %v", err)
	}

	svc := services.NewWebhookService()
	wh, err := svc.CreateWebhook(adminID, "delivery test", srv.URL+"/hook", "hit,data_received")
	if err != nil {
		t.Fatalf("create webhook: %v", err)
	}
	if wh.Secret == "" {
		t.Fatal("webhook has no secret; signature would be forgeable")
	}

	if err := svc.TriggerWebhook(wh.ID.String(), "hit", map[string]interface{}{
		"campaign_id": "abc-123",
		"ip_address":  "203.0.113.7",
	}); err != nil {
		t.Fatalf("trigger: %v", err)
	}

	r := <-got

	// --- payload shape ---
	var event struct {
		Type      string                 `json:"type"`
		Timestamp string                 `json:"timestamp"`
		Data      map[string]interface{} `json:"data"`
	}
	if err := json.Unmarshal(r.body, &event); err != nil {
		t.Fatalf("payload is not valid JSON: %v (%s)", err, string(r.body))
	}
	if event.Type != "hit" {
		t.Fatalf("event.type = %q, want hit", event.Type)
	}
	if event.Data["campaign_id"] != "abc-123" {
		t.Fatalf("payload data lost: %v", event.Data)
	}

	// --- signature ---
	mac := hmac.New(sha256.New, []byte(wh.Secret))
	mac.Write(r.body)
	want := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if r.signature != want {
		t.Fatalf("signature mismatch\n got: %s\nwant: %s", r.signature, want)
	}

	// --- bookkeeping ---
	var statusCode *int
	var failed int
	if err := database.DB.QueryRow(
		"SELECT last_status_code, failed_attempts FROM webhooks WHERE id = ?", wh.ID.String()).
		Scan(&statusCode, &failed); err != nil {
		t.Fatalf("read webhook state: %v", err)
	}
	if statusCode == nil || *statusCode != http.StatusOK {
		t.Fatalf("last_status_code = %v, want 200", statusCode)
	}
	if failed != 0 {
		t.Fatalf("failed_attempts = %d, want 0", failed)
	}

	// --- event filtering: a webhook not subscribed to the event is skipped ---
	if err := svc.TriggerWebhook(wh.ID.String(), "unsubscribed_event", nil); err != nil {
		t.Fatalf("trigger (filtered): %v", err)
	}
	select {
	case extra := <-got:
		t.Fatalf("webhook fired for an unsubscribed event: %s", string(extra.body))
	default:
	}

	// --- failure path: unreachable endpoint bumps the counter ---
	bad, err := svc.CreateWebhook(adminID, "broken", "http://127.0.0.1:1/nope", "hit")
	if err != nil {
		t.Fatalf("create broken webhook: %v", err)
	}
	if err := svc.TriggerWebhook(bad.ID.String(), "hit", map[string]interface{}{"x": 1}); err == nil {
		t.Fatal("expected delivery error for unreachable endpoint")
	}
	if err := database.DB.QueryRow(
		"SELECT failed_attempts FROM webhooks WHERE id = ?", bad.ID.String()).Scan(&failed); err != nil {
		t.Fatalf("read failed attempts: %v", err)
	}
	if failed != 1 {
		t.Fatalf("failed_attempts = %d, want 1", failed)
	}
}

// TestABTestFlow covers creating an A/B test and reading its comparison.
func TestABTestFlow(t *testing.T) {
	newTestEnv(t)

	var targetID, adminID, tplA, tplB string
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
	var tpls []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err == nil {
			tpls = append(tpls, id)
		}
	}
	if len(tpls) < 2 {
		t.Fatalf("need 2 templates, got %d", len(tpls))
	}
	tplA, tplB = tpls[0], tpls[1]

	svc := services.NewABTestService()
	campaigns, err := svc.CreateABTestCampaign(targetID, "split 'quoted' test", "msg", adminID, []string{tplA, tplB})
	if err != nil {
		t.Fatalf("create ab test: %v", err)
	}
	if len(campaigns) != 2 {
		t.Fatalf("created %d campaigns, want 2", len(campaigns))
	}
	for _, c := range campaigns {
		if c.ABTestGroup == nil || *c.ABTestGroup == "" {
			t.Fatalf("campaign %s has no ab group", c.ID)
		}
	}

	// The two groups must differ, otherwise comparison is meaningless.
	if campaigns[0].ID == campaigns[1].ID {
		t.Fatal("both groups share the same campaign id")
	}

	// Record a hit in group A and compare.
	groupA := campaigns[0]
	if err := svc.RecordABTestData(groupA.ID.String(), "203.0.113.9", map[string]interface{}{
		"user_agent":  "ab-test",
		"device_info": `{"os":"Android"}`,
		"gps_data":    `{"lat":13.7,"lng":100.5}`,
		"location":    `{"city":"Bangkok"}`,
	}); err != nil {
		t.Fatalf("record ab data: %v", err)
	}

	comparison, err := svc.GetABTestComparison(groupA.ID.String())
	if err != nil {
		t.Fatalf("compare: %v", err)
	}
	if comparison == nil {
		t.Fatal("comparison is nil")
	}

	// Listing returns the pair.
	list, err := svc.GetABTestCampaigns(adminID)
	if err != nil {
		t.Fatalf("list ab campaigns: %v", err)
	}
	if len(list) < 2 {
		t.Fatalf("listed %d campaigns, want >= 2", len(list))
	}

	// Stopping pauses both groups.
	if err := svc.StopABTest(groupA.ID.String()); err != nil {
		t.Fatalf("stop ab test: %v", err)
	}
	var paused int
	if err := database.DB.QueryRow(
		"SELECT COUNT(*) FROM campaigns WHERE status = 'paused'").Scan(&paused); err != nil {
		t.Fatalf("count paused: %v", err)
	}
	if paused == 0 {
		t.Fatal("no campaign paused after StopABTest")
	}
}
