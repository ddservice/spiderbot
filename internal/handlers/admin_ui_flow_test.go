package handlers_test

import (
	"encoding/json"
	"testing"

	"github.com/gofiber/fiber/v3"

	"spider-bot/internal/database"
	"spider-bot/internal/handlers"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"
)

// newAdminApp wires the admin JSON routes used by the Users page.
func newAdminApp(t *testing.T) (*fiber.App, map[string]string) {
	t.Helper()
	env := newTestEnv(t)

	authService := services.NewAuthService(env.cfg)
	domainService := services.NewDomainService()
	notificationService := services.NewNotificationService(env.cfg)
	adminAPI := handlers.NewAdminAPIHandler(authService, domainService, notificationService)

	app := fiber.New()
	api := app.Group("/api")
	api.Post("/auth/login", handlers.NewAuthHandler(authService, services.NewTwoFactorService(), env.cfg).Login)

	admin := api.Group("/admin", middleware.Auth(), middleware.RequireRole("admin", "manager"))
	admin.Get("/users", adminAPI.ListUsers)
	admin.Post("/users", adminAPI.CreateUser)
	admin.Put("/users/:id", adminAPI.UpdateUser)
	admin.Delete("/users/:id", adminAPI.DeleteUser)

	loginBody, _ := json.Marshal(map[string]string{"username": "admin", "password": "admin123"})
	resp, raw := request(t, app, fiber.MethodPost, "/api/auth/login", loginBody, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("login: %d %s", resp.StatusCode, raw)
	}
	headers := map[string]string{}
	for _, c := range resp.Cookies() {
		if c.Name == "jwt_token" {
			headers["Cookie"] = "jwt_token=" + c.Value
		}
	}
	return app, headers
}

// TestAdminUserCRUD covers what the Users page does: create, duplicate, edit,
// delete — plus the validation the form relies on.
func TestAdminUserCRUD(t *testing.T) {
	app, auth := newAdminApp(t)

	create := map[string]string{
		"username": "ui_operator", "password": "secret123", "name": "UI Operator",
		"email": "ui_operator@example.com", "phone": "0800000002",
		"role": "manager", "status": "active",
	}
	body, _ := json.Marshal(create)

	resp, raw := request(t, app, fiber.MethodPost, "/api/admin/users", body, auth)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("create: %d %s", resp.StatusCode, raw)
	}
	created, _ := decode(t, raw)["data"].(map[string]interface{})
	if created["role"] != "manager" || created["status"] != "active" {
		t.Fatalf("role/status not honoured: %v", created)
	}
	userID, _ := created["id"].(string)
	if userID == "" {
		t.Fatalf("no id returned: %s", raw)
	}

	// duplicate username -> 409
	resp, _ = request(t, app, fiber.MethodPost, "/api/admin/users", body, auth)
	if resp.StatusCode != fiber.StatusConflict {
		t.Fatalf("duplicate status = %d, want 409", resp.StatusCode)
	}

	// short password -> 400
	shortPw, _ := json.Marshal(map[string]string{"username": "shortpw", "password": "123", "name": "X"})
	resp, _ = request(t, app, fiber.MethodPost, "/api/admin/users", shortPw, auth)
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("short password status = %d, want 400", resp.StatusCode)
	}

	// invalid role -> 400
	badRole, _ := json.Marshal(map[string]string{
		"username": "badrole", "password": "secret123", "name": "X", "role": "superuser",
	})
	resp, _ = request(t, app, fiber.MethodPost, "/api/admin/users", badRole, auth)
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("invalid role status = %d, want 400", resp.StatusCode)
	}

	// edit
	edit, _ := json.Marshal(map[string]string{"name": "Edited Name", "role": "viewer", "status": "suspended"})
	resp, raw = request(t, app, fiber.MethodPut, "/api/admin/users/"+userID, edit, auth)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("edit: %d %s", resp.StatusCode, raw)
	}

	resp, raw = request(t, app, fiber.MethodGet, "/api/admin/users", nil, auth)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("list: %d %s", resp.StatusCode, raw)
	}
	list, _ := decode(t, raw)["data"].([]interface{})
	var found map[string]interface{}
	for _, item := range list {
		u, _ := item.(map[string]interface{})
		if u["id"] == userID {
			found = u
		}
	}
	if found == nil {
		t.Fatalf("created user missing from list")
	}
	if found["name"] != "Edited Name" || found["role"] != "viewer" || found["status"] != "suspended" {
		t.Fatalf("edit not persisted: %v", found)
	}

	// delete
	resp, raw = request(t, app, fiber.MethodDelete, "/api/admin/users/"+userID, nil, auth)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("delete: %d %s", resp.StatusCode, raw)
	}
	resp, raw = request(t, app, fiber.MethodGet, "/api/admin/users", nil, auth)
	list, _ = decode(t, raw)["data"].([]interface{})
	for _, item := range list {
		u, _ := item.(map[string]interface{})
		if u["id"] == userID {
			t.Fatalf("deleted user still listed: %v", u)
		}
	}
}

// TestBulkCampaignCreate covers the Bulk Send modal's backend.
func TestBulkCampaignCreate(t *testing.T) {
	env := newTestEnv(t)

	campaignService := services.NewCampaignServiceNil()
	notificationService := services.NewNotificationService(env.cfg)
	schedulerService := services.NewSchedulerService(notificationService)
	workflowService := services.NewWorkflowService(env.cfg)
	autoReplyService := services.NewAutoReplyService(notificationService)
	webhookService := services.NewWebhookService()
	campaignHandler := handlers.NewCampaignHandler(campaignService, workflowService, notificationService,
		schedulerService, autoReplyService, webhookService)

	app := fiber.New()
	api := app.Group("/api")
	api.Post("/auth/login", handlers.NewAuthHandler(services.NewAuthService(env.cfg), services.NewTwoFactorService(), env.cfg).Login)
	phishing := api.Group("/phishing", middleware.Auth())
	phishing.Post("/campaigns/bulk", campaignHandler.BulkCreateCampaigns)
	phishing.Get("/campaigns", campaignHandler.ListCampaigns)

	loginBody, _ := json.Marshal(map[string]string{"username": "admin", "password": "admin123"})
	resp, raw := request(t, app, fiber.MethodPost, "/api/auth/login", loginBody, nil)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("login: %d %s", resp.StatusCode, raw)
	}
	auth := map[string]string{}
	for _, c := range resp.Cookies() {
		if c.Name == "jwt_token" {
			auth["Cookie"] = "jwt_token=" + c.Value
		}
	}

	var targetID, templateID string
	if err := database.DB.QueryRow("SELECT id FROM targets LIMIT 1").Scan(&targetID); err != nil {
		t.Fatalf("target: %v", err)
	}
	if err := database.DB.QueryRow("SELECT id FROM templates LIMIT 1").Scan(&templateID); err != nil {
		t.Fatalf("template: %v", err)
	}

	names := []string{"bulk one", "bulk two 'quoted'", "bulk three"}
	payload, _ := json.Marshal(map[string]interface{}{
		"target_id": targetID, "template_id": templateID, "names": names,
	})
	resp, raw = request(t, app, fiber.MethodPost, "/api/phishing/campaigns/bulk", payload, auth)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("bulk: %d %s", resp.StatusCode, raw)
	}
	data, _ := decode(t, raw)["data"].(map[string]interface{})
	if got := toInt(data["count"]); got != 3 {
		t.Fatalf("created %v campaigns, want 3", data["count"])
	}

	resp, raw = request(t, app, fiber.MethodGet, "/api/phishing/campaigns", nil, auth)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("list: %d %s", resp.StatusCode, raw)
	}
	list, _ := decode(t, raw)["data"].([]interface{})
	var matched int
	for _, item := range list {
		c, _ := item.(map[string]interface{})
		for _, n := range names {
			if c["name"] == n {
				matched++
			}
		}
	}
	if matched != 3 {
		t.Fatalf("found %d of the bulk campaigns in the list", matched)
	}
}
