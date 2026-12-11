package handlers_test

import (
	"encoding/json"
	"testing"

	"spider-bot/internal/handlers"
	"spider-bot/internal/services"

	"github.com/gofiber/fiber/v3"
)

// TestLineWebhookAnswers200WhenUnconfigured is a regression test for the setup
// trap: LINE's console "Verify" button requires a 200, so an unconfigured server
// that answered 503 made a perfectly correct URL look broken and blocked the
// whole channel setup.
func TestLineWebhookAnswers200WhenUnconfigured(t *testing.T) {
	env := newTestEnv(t)

	// nil service: the exact state of a server before LINE env vars are set.
	h := handlers.NewLineBotHandler(nil)

	for _, path := range []string{"/line/webhook", "/api/line/webhook"} {
		env.app.Post(path, h.Webhook)

		body, _ := json.Marshal(map[string]interface{}{"events": []interface{}{}})
		resp, raw := request(t, env.app, fiber.MethodPost, path, body,
			map[string]string{"Content-Type": "application/json"})

		if resp.StatusCode != fiber.StatusOK {
			t.Fatalf("POST %s status = %d, want 200 (LINE verify needs 200); body=%s",
				path, resp.StatusCode, raw)
		}

		var parsed map[string]interface{}
		if err := json.Unmarshal(raw, &parsed); err != nil {
			t.Fatalf("POST %s returned non-JSON: %s", path, raw)
		}
		// The body should say why nothing happened, not pretend it worked.
		if msg, _ := parsed["message"].(string); msg == "" {
			t.Fatalf("POST %s should explain that LINE is not configured: %s", path, raw)
		}
	}
}

// TestLineWebhookRejectsUnsignedWhenConfigured keeps the security property: once a
// channel secret exists, an unsigned payload must not be accepted.
func TestLineWebhookRejectsUnsignedWhenConfigured(t *testing.T) {
	env := newTestEnv(t)

	svc := servicesNewLineBot(env)
	h := handlers.NewLineBotHandler(svc)
	env.app.Post("/line/webhook", h.Webhook)

	body, _ := json.Marshal(map[string]interface{}{"events": []interface{}{}})
	resp, raw := request(t, env.app, fiber.MethodPost, "/line/webhook", body,
		map[string]string{"Content-Type": "application/json"})

	if resp.StatusCode == fiber.StatusOK {
		t.Fatalf("unsigned webhook accepted while configured: %s", raw)
	}
	if resp.StatusCode != fiber.StatusForbidden && resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("status = %d, want 400/403 for an unsigned payload; body=%s", resp.StatusCode, raw)
	}
}

// servicesNewLineBot builds a configured service so the signature path can be
// exercised. The secret only has to be non-empty for VerifySignature to run.
func servicesNewLineBot(env *testEnv) *services.LineBotService {
	env.cfg.LINEChannelID = "2001234567"
	env.cfg.LINEChannelSecret = "test-channel-secret"
	env.cfg.LINEAccessToken = "test-access-token"
	return services.NewLineBotService(
		env.cfg.LINEChannelID, env.cfg.LINEChannelSecret, env.cfg.LINEAccessToken, "")
}
