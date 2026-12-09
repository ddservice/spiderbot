package middleware

import (
	"encoding/json"
	"strings"

	"spider-bot/internal/database"

	"github.com/gofiber/fiber/v3"
	"github.com/rs/zerolog/log"
)

// auditSkipPrefixes are paths that must never be written to audit_logs:
// public tracking endpoints fire constantly and would flood the table.
var auditSkipPrefixes = []string{
	"/health",
	"/manifest.json",
	"/static/",
	"/s/",
	"/track.gif",
	"/zero-click/track/",
	"/api/zero-click/track/",
	"/api/data/capture",
	"/mobilocate/track/",
	"/mobilocate/push",
	"/mobilocate/pair",
	"/admin/login",
	"/admin/register",
	"/api/auth/login",
	"/api/auth/register",
}

// AuditLog persists every state-changing request (POST/PUT/PATCH/DELETE).
//
// Register it globally *before* the routes: it calls c.Next() and only then
// reads the caller identity, so middleware.Auth has already populated the
// context by the time the record is written.
func AuditLog() fiber.Handler {
	return func(c fiber.Ctx) error {
		err := c.Next()

		method := c.Method()
		if method == fiber.MethodGet || method == fiber.MethodHead || method == fiber.MethodOptions {
			return err
		}
		if auditSkip(string(c.Request().URI().Path())) {
			return err
		}
		if database.DB == nil {
			return err
		}

		details, _ := json.Marshal(fiber.Map{
			"method": method,
			"path":   string(c.Request().URI().Path()),
			"query":  string(c.Request().URI().QueryString()),
			"status": c.Response().StatusCode(),
		})

		userID := GetUserID(c)
		var userArg interface{}
		if userID != "" {
			userArg = userID
		}

		action := method + " " + string(c.Request().URI().Path())
		query := `INSERT INTO audit_logs (user_id, action, resource_type, details, ip_address, user_agent, created_at)
			VALUES (?, ?, 'http', ?, ?, ?, CURRENT_TIMESTAMP)`

		if _, err := database.DB.Exec(query, userArg, action, string(details), ClientIP(c), c.Get("User-Agent")); err != nil {
			log.Error().Err(err).Str("action", action).Msg("Failed to write audit log")
		}
		return err
	}
}

func auditSkip(path string) bool {
	for _, p := range auditSkipPrefixes {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}
