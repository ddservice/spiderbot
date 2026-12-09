package middleware

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"spider-bot/internal/config"

	"github.com/gofiber/fiber/v3"
)

func TestAuthProtectsAdminPages(t *testing.T) {
	SetGlobalConfig(&config.Config{JWTSecret: "test-secret", JWTExpiry: time.Hour})

	app := fiber.New()
	admin := app.Group("/admin", Auth())
	admin.Get("/dashboard", func(c fiber.Ctx) error { return c.SendString("secret dashboard") })

	resp, err := app.Test(httptest.NewRequest("GET", "/admin/dashboard", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusSeeOther {
		t.Fatalf("status = %d, want %d (redirect to login)", resp.StatusCode, fiber.StatusSeeOther)
	}
	loc := resp.Header.Get("Location")
	if !strings.HasPrefix(loc, "/admin/login") {
		t.Fatalf("Location = %q, want prefix /admin/login", loc)
	}
}

func TestAuthAllowsLoginPage(t *testing.T) {
	SetGlobalConfig(&config.Config{JWTSecret: "test-secret", JWTExpiry: time.Hour})

	app := fiber.New()
	admin := app.Group("/admin", Auth())
	admin.Get("/login", func(c fiber.Ctx) error { return c.SendString("login form") })

	resp, err := app.Test(httptest.NewRequest("GET", "/admin/login", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
}

func TestAuthRejectsAPIPlainJSON(t *testing.T) {
	SetGlobalConfig(&config.Config{JWTSecret: "test-secret", JWTExpiry: time.Hour})

	app := fiber.New()
	api := app.Group("/api", Auth())
	api.Get("/admin/dashboard", func(c fiber.Ctx) error { return c.SendString("should not reach") })

	resp, err := app.Test(httptest.NewRequest("GET", "/api/admin/dashboard", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusOK {
		// Fiber returns 200 with an error envelope by default, but either way
		// the handler must not run.
		t.Logf("status = %d", resp.StatusCode)
	}
	buf := make([]byte, 256)
	n, _ := resp.Body.Read(buf)
	body := string(buf[:n])
	if strings.Contains(body, "should not reach") {
		t.Fatal("unauthenticated API request reached the handler")
	}
	if !strings.Contains(body, "401") {
		t.Fatalf("expected a 401 error envelope, got %q", body)
	}
}

func TestAuthAcceptsValidToken(t *testing.T) {
	cfg := &config.Config{JWTSecret: "test-secret", JWTExpiry: time.Hour}
	SetGlobalConfig(cfg)

	token, err := GenerateJWT(cfg, "user-1", "admin", "admin", "")
	if err != nil {
		t.Fatalf("GenerateJWT: %v", err)
	}

	app := fiber.New()
	admin := app.Group("/admin", Auth())
	admin.Get("/dashboard", func(c fiber.Ctx) error { return c.SendString("secret dashboard") })

	req := httptest.NewRequest("GET", "/admin/dashboard", nil)
	req.Header.Set("Cookie", "jwt_token="+token)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	buf := make([]byte, 64)
	n, _ := resp.Body.Read(buf)
	if !strings.Contains(string(buf[:n]), "secret dashboard") {
		t.Fatal("authenticated request did not reach the handler")
	}
}

// TestAuthTreatsWebSocketAsAPI proves the WS endpoint answers 401 instead of a
// login redirect; a redirect is meaningless for an upgrade request.
func TestAuthTreatsWebSocketAsAPI(t *testing.T) {
	SetGlobalConfig(&config.Config{JWTSecret: "test-secret", JWTExpiry: time.Hour})

	app := fiber.New()
	app.Get("/ws/realtime", Auth(), func(c fiber.Ctx) error { return c.SendString("upgraded") })

	resp, err := app.Test(httptest.NewRequest("GET", "/ws/realtime", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("status = %d, want 401 (no redirect for websockets)", resp.StatusCode)
	}
}
