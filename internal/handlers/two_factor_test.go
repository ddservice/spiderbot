package handlers_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"spider-bot/internal/database"
	"spider-bot/internal/handlers"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"

	"github.com/gofiber/fiber/v3"
	"github.com/pquerna/otp/totp"
)

// new2FAApp wires the 2FA routes against the throwaway test database.
func new2FAApp(t *testing.T) (*fiber.App, map[string]string) {
	t.Helper()
	env := newTestEnv(t)

	authService := services.NewAuthService(env.cfg)
	twoFactorService := services.NewTwoFactorService()
	authHandler := handlers.NewAuthHandler(authService, twoFactorService, env.cfg)

	app := fiber.New()
	api := app.Group("/api")
	api.Post("/auth/login", authHandler.Login)
	api.Post("/auth/2fa/setup", middleware.Auth(), authHandler.Setup2FA)
	api.Post("/auth/2fa/verify", middleware.Auth(), authHandler.Verify2FA)
	api.Post("/auth/2fa/disable", middleware.Auth(), authHandler.Disable2FA)
	api.Post("/auth/2fa/verify-login", authHandler.Verify2FALogin)
	api.Get("/auth/me", middleware.Auth(), authHandler.Me)

	// Log in once to obtain the JWT for the authenticated 2FA routes.
	loginBody, _ := json.Marshal(map[string]string{"username": "admin", "password": "admin123"})
	resp, raw := request(t, app, fiber.MethodPost, "/api/auth/login", loginBody, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("login: %d %s", resp.StatusCode, raw)
	}
	jwt := ""
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "jwt_token" {
			jwt = cookie.Value
		}
	}
	if jwt == "" {
		t.Fatal("login did not return a token")
	}
	headers := map[string]string{"Authorization": "Bearer " + jwt}
	return app, headers
}

// currentCode computes the TOTP code for a secret right now.
func currentCode(t *testing.T, secret string) string {
	t.Helper()
	code, err := totp.GenerateCode(secret, time.Now())
	if err != nil {
		t.Fatalf("generate code: %v", err)
	}
	return code
}

// TestTwoFactorFlow walks the full 2FA lifecycle: setup -> verify ->
// login requires 2FA -> verify-login -> disable.
func TestTwoFactorFlow(t *testing.T) {
	app, auth := new2FAApp(t)

	// --- 1. Setup returns a secret and a provisioning URL ---
	resp, raw := request(t, app, fiber.MethodPost, "/api/auth/2fa/setup", []byte("{}"), auth)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("setup: %d %s", resp.StatusCode, raw)
	}
	setupData, _ := decode(t, raw)["data"].(map[string]interface{})
	if setupData == nil {
		t.Fatalf("setup missing data: %s", raw)
	}
	secret, _ := setupData["secret"].(string)
	provURL, _ := setupData["provisioning_url"].(string)
	if secret == "" {
		t.Fatalf("setup returned no secret: %s", raw)
	}
	if provURL == "" {
		t.Fatalf("setup returned no provisioning_url: %s", raw)
	}
	// The URL must carry the real username, not a hardcoded label.
	if want := "Spider-BOT:admin"; !strings.Contains(provURL, want) {
		t.Fatalf("provisioning URL %q does not contain %q", provURL, want)
	}

	// --- 2. Verify with a wrong code fails ---
	resp, raw = request(t, app, fiber.MethodPost, "/api/auth/2fa/verify", []byte(`{"code":"000000"}`), auth)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("verify(bad): %d %s", resp.StatusCode, raw)
	}
	if decode(t, raw)["success"] == true {
		t.Fatalf("verify accepted a wrong code: %s", raw)
	}

	// --- 3. Verify with the real code enables 2FA ---
	resp, raw = request(t, app, fiber.MethodPost, "/api/auth/2fa/verify",
		[]byte(`{"code":"`+currentCode(t, secret)+`"}`), auth)
	if resp.StatusCode != fiber.StatusOK || decode(t, raw)["success"] != true {
		t.Fatalf("verify: %d %s", resp.StatusCode, raw)
	}

	// --- 4. A fresh login now reports two_factor_required and no token ---
	loginBody, _ := json.Marshal(map[string]string{"username": "admin", "password": "admin123"})
	resp, raw = request(t, app, fiber.MethodPost, "/api/auth/login", loginBody, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("login2: %d %s", resp.StatusCode, raw)
	}
	body := decode(t, raw)
	if body["two_factor_required"] != true {
		t.Fatalf("login should require 2FA: %s", raw)
	}
	if _, hasToken := body["token"]; hasToken {
		t.Fatalf("login should not issue a token while 2FA is pending: %s", raw)
	}

	// --- 5. verify-login with a good code issues a working token ---
	vlBody, _ := json.Marshal(map[string]string{"username": "admin", "code": currentCode(t, secret)})
	resp, raw = request(t, app, fiber.MethodPost, "/api/auth/2fa/verify-login", vlBody, nil)
	if resp.StatusCode != fiber.StatusOK || decode(t, raw)["success"] != true {
		t.Fatalf("verify-login: %d %s", resp.StatusCode, raw)
	}
	newJWT, _ := decode(t, raw)["token"].(string)
	if newJWT == "" {
		t.Fatalf("verify-login returned no token: %s", raw)
	}

	// The new token must work on an authenticated route.
	resp, raw = request(t, app, fiber.MethodGet, "/api/auth/me", nil,
		map[string]string{"Authorization": "Bearer " + newJWT})
	if resp.StatusCode != fiber.StatusOK || decode(t, raw)["success"] != true {
		t.Fatalf("me with new token: %d %s", resp.StatusCode, raw)
	}

	// --- 6. A wrong code on verify-login is rejected ---
	vlBody, _ = json.Marshal(map[string]string{"username": "admin", "code": "123456"})
	resp, raw = request(t, app, fiber.MethodPost, "/api/auth/2fa/verify-login", vlBody, nil)
	if resp.StatusCode != fiber.StatusOK || decode(t, raw)["success"] == true {
		// 123456 could theoretically be valid this step; only fail if the
		// code we know is wrong is also accepted.
		if code := currentCode(t, secret); code != "123456" && decode(t, raw)["success"] == true {
			t.Fatalf("verify-login accepted wrong code 123456: %s", raw)
		}
	}

	// --- 7. Disable clears the secret and restores plain login ---
	resp, raw = request(t, app, fiber.MethodPost, "/api/auth/2fa/disable", []byte("{}"), auth)
	if resp.StatusCode != fiber.StatusOK || decode(t, raw)["success"] != true {
		t.Fatalf("disable: %d %s", resp.StatusCode, raw)
	}

	loginBody, _ = json.Marshal(map[string]string{"username": "admin", "password": "admin123"})
	resp, raw = request(t, app, fiber.MethodPost, "/api/auth/login", loginBody, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("login3: %d %s", resp.StatusCode, raw)
	}
	body = decode(t, raw)
	if _, required := body["two_factor_required"]; required {
		t.Fatalf("login should not require 2FA after disable: %s", raw)
	}
	if _, hasToken := body["token"]; !hasToken {
		t.Fatalf("login should issue a token after disable: %s", raw)
	}
}

// TestTwoFactorVerifyLoginRejectsBadCode covers the failure path.
func TestTwoFactorVerifyLoginRejectsBadCode(t *testing.T) {
	app, _ := new2FAApp(t)

	// Log in fresh to obtain the auth header for the 2FA routes.
	loginBody, _ := json.Marshal(map[string]string{"username": "admin", "password": "admin123"})
	resp, raw := request(t, app, fiber.MethodPost, "/api/auth/login", loginBody, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("login: %d %s", resp.StatusCode, raw)
	}
	jwt := ""
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "jwt_token" {
			jwt = cookie.Value
		}
	}
	auth := map[string]string{"Authorization": "Bearer " + jwt}

	// Enable 2FA first.
	resp, raw = request(t, app, fiber.MethodPost, "/api/auth/2fa/setup", []byte("{}"), auth)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("setup: %d %s", resp.StatusCode, raw)
	}
	secret, _ := decode(t, raw)["data"].(map[string]interface{})["secret"].(string)
	resp, raw = request(t, app, fiber.MethodPost, "/api/auth/2fa/verify",
		[]byte(`{"code":"`+currentCode(t, secret)+`"}`), auth)
	if resp.StatusCode != fiber.StatusOK || decode(t, raw)["success"] != true {
		t.Fatalf("verify: %d %s", resp.StatusCode, raw)
	}

	// Unknown username.
	vlBody, _ := json.Marshal(map[string]string{"username": "ghost", "code": "123456"})
	resp, raw = request(t, app, fiber.MethodPost, "/api/auth/2fa/verify-login", vlBody, nil)
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("unknown user should be 401, got %d %s", resp.StatusCode, raw)
	}

	// Missing fields.
	vlBody, _ = json.Marshal(map[string]string{"username": "admin"})
	resp, raw = request(t, app, fiber.MethodPost, "/api/auth/2fa/verify-login", vlBody, nil)
	if decode(t, raw)["success"] == true {
		t.Fatalf("missing code should fail: %s", raw)
	}
}

// TestTwoFactorSecretPersisted checks the secret survives a restart-style
// re-read (the DB is the source of truth, not memory).
func TestTwoFactorSecretPersisted(t *testing.T) {
	app, headers := new2FAApp(t)

	resp, raw := request(t, app, fiber.MethodPost, "/api/auth/2fa/setup", []byte("{}"), headers)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("setup: %d %s", resp.StatusCode, raw)
	}
	secret, _ := decode(t, raw)["data"].(map[string]interface{})["secret"].(string)

	var stored string
	err := database.DB.QueryRow("SELECT two_factor_secret FROM users WHERE username = 'admin'").Scan(&stored)
	if err != nil {
		t.Fatalf("read secret: %v", err)
	}
	if stored == "" {
		t.Fatal("secret not persisted")
	}
	if stored != secret {
		t.Fatalf("stored secret %q != returned secret %q", stored, secret)
	}

	// After disable the secret is cleared.
	request(t, app, fiber.MethodPost, "/api/auth/2fa/disable", []byte("{}"), headers)
	err = database.DB.QueryRow("SELECT COALESCE(two_factor_secret, '') FROM users WHERE username = 'admin'").Scan(&stored)
	if err != nil {
		t.Fatalf("read secret after disable: %v", err)
	}
	if stored != "" {
		t.Fatalf("secret should be cleared after disable, got %q", stored)
	}
}