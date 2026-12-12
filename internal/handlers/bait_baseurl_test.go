package handlers

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
)

// TestPublicBaseURLUsesForwardedHost is the fix for a link nobody could open: behind
// nginx the app sees http://127.0.0.1:8081, so a shared link has to come from the
// forwarded host and protocol instead.
func TestPublicBaseURLUsesForwardedHost(t *testing.T) {
	app := fiber.New()
	var got string
	app.Get("/x", func(c fiber.Ctx) error {
		got = publicBaseURL(c)
		return c.SendString("ok")
	})

	req := httptest.NewRequest("GET", "/x", nil)
	req.Host = "id-verifyth.com"
	req.Header.Set("X-Forwarded-Host", "id-verifyth.com")
	req.Header.Set("X-Forwarded-Proto", "https")
	if _, err := app.Test(req); err != nil {
		t.Fatalf("request: %v", err)
	}
	if got != "https://id-verifyth.com" {
		t.Fatalf("publicBaseURL = %q", got)
	}
}

// TestPublicBaseURLDefaultsToHttps stops an http link reaching a recipient.
func TestPublicBaseURLDefaultsToHttps(t *testing.T) {
	app := fiber.New()
	var got string
	app.Get("/x", func(c fiber.Ctx) error {
		got = publicBaseURL(c)
		return c.SendString("ok")
	})

	req := httptest.NewRequest("GET", "/x", nil)
	req.Host = "id-verifyth.com"
	req.Header.Set("X-Forwarded-Host", "id-verifyth.com")
	if _, err := app.Test(req); err != nil {
		t.Fatalf("request: %v", err)
	}
	if got != "https://id-verifyth.com" {
		t.Fatalf("publicBaseURL = %q, want https", got)
	}
}

// TestPublicBaseURLIgnoresLocalhost keeps an internal address out of a shared link.
func TestPublicBaseURLIgnoresLocalhost(t *testing.T) {
	app := fiber.New()
	var got string
	app.Get("/x", func(c fiber.Ctx) error {
		got = publicBaseURL(c)
		return c.SendString("ok")
	})

	req := httptest.NewRequest("GET", "/x", nil)
	req.Host = "127.0.0.1:8081"
	if _, err := app.Test(req); err != nil {
		t.Fatalf("request: %v", err)
	}
	if got != "" {
		t.Fatalf("publicBaseURL = %q, want empty for a loopback host", got)
	}
}
