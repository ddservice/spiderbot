package handlers_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"testing"

	"github.com/gofiber/fiber/v3"

	"spider-bot/internal/handlers"
	"spider-bot/internal/services"
)

// signLineWebhook reproduces the signature LINE sends in X-Line-Signature.
func signLineWebhook(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// TestLineWebhookSignatureEnforcement proves unauthenticated callers cannot make
// the bot process events. Before this check anyone could POST fake payloads.
func TestLineWebhookSignatureEnforcement(t *testing.T) {
	const secret = "test-channel-secret-0123456789"

	newTestEnv(t) // DB + seeds

	svc := services.NewLineBotService("2000000001", secret, "test-access-token", "2010000000-testliff")
	h := handlers.NewLineBotHandler(svc)
	env := &testEnv{}
	_ = env

	app := fiber.New()
	app.Post("/line/webhook", h.Webhook)

	// "unfollow" only logs, no outbound LINE API call.
	body, _ := json.Marshal(map[string]interface{}{
		"destination": "U000",
		"events": []map[string]interface{}{{
			"type":           "unfollow",
			"timestamp":      1700000000000,
			"source":         map[string]string{"type": "user", "userId": "U1234567890"},
			"webhookEventId": "01H00000000000000000000000",
		}},
	})
	validSig := signLineWebhook(secret, body)

	t.Run("missing signature is rejected", func(t *testing.T) {
		resp, raw := request(t, app, fiber.MethodPost, "/line/webhook", body, nil)
		if resp.StatusCode != fiber.StatusForbidden {
			t.Fatalf("status = %d, want 403 (body=%s)", resp.StatusCode, raw)
		}
	})

	t.Run("invalid signature is rejected", func(t *testing.T) {
		resp, raw := request(t, app, fiber.MethodPost, "/line/webhook", body,
			map[string]string{"X-Line-Signature": "bm90LXRoZS1yaWdodC1zaWc="})
		if resp.StatusCode != fiber.StatusForbidden {
			t.Fatalf("status = %d, want 403 (body=%s)", resp.StatusCode, raw)
		}
	})

	t.Run("signature from a different secret is rejected", func(t *testing.T) {
		wrong := signLineWebhook("some-other-secret", body)
		resp, _ := request(t, app, fiber.MethodPost, "/line/webhook", body,
			map[string]string{"X-Line-Signature": wrong})
		if resp.StatusCode != fiber.StatusForbidden {
			t.Fatalf("status = %d, want 403", resp.StatusCode)
		}
	})

	t.Run("valid signature is accepted", func(t *testing.T) {
		resp, raw := request(t, app, fiber.MethodPost, "/line/webhook", body,
			map[string]string{"X-Line-Signature": validSig})
		if resp.StatusCode != fiber.StatusOK {
			t.Fatalf("status = %d, want 200 (body=%s)", resp.StatusCode, raw)
		}
	})

	t.Run("tampered body with the old signature is rejected", func(t *testing.T) {
		tampered := append([]byte(nil), body...)
		tampered = append(tampered, []byte(" ")...)
		resp, _ := request(t, app, fiber.MethodPost, "/line/webhook", tampered,
			map[string]string{"X-Line-Signature": validSig})
		if resp.StatusCode != fiber.StatusForbidden {
			t.Fatalf("status = %d, want 403 for tampered body", resp.StatusCode)
		}
	})

	t.Run("valid signature but bad JSON is a 400", func(t *testing.T) {
		badBody := []byte(`{not json`)
		sig := signLineWebhook(secret, badBody)
		resp, _ := request(t, app, fiber.MethodPost, "/line/webhook", badBody,
			map[string]string{"X-Line-Signature": sig})
		if resp.StatusCode != fiber.StatusBadRequest {
			t.Fatalf("status = %d, want 400", resp.StatusCode)
		}
	})
}
