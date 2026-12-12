package middleware

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"spider-bot/internal/config"
	"spider-bot/internal/database"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/golang-jwt/jwt/v5"
)

type ctxKey string

const (
	ctxUserID   ctxKey = "user_id"
	ctxUsername ctxKey = "username"
	ctxRole     ctxKey = "role"
	ctxLineID   ctxKey = "line_id"
)

var (
	globalConfig     *config.Config
	globalConfigOnce sync.Once
)

// SetGlobalConfig sets the application config for use in middleware
func SetGlobalConfig(cfg *config.Config) {
	globalConfigOnce.Do(func() {
		globalConfig = cfg
	})
}

// isAPIPath reports paths that must answer with a status code instead of a
// login redirect: the JSON API and the WebSocket endpoint.
func isAPIPath(path string) bool {
	return strings.HasPrefix(path, "/api/") || strings.HasPrefix(path, "/ws/")
}

// Auth extracts JWT token from Authorization header or cookie
func Auth() fiber.Handler {
	return func(c fiber.Ctx) error {
		// Skip auth for login/register pages
		path := string(c.Request().URI().Path())
		if path == "/admin/login" || path == "/admin/register" ||
			path == "/login" || path == "/register" {
			return c.Next()
		}

		tokenStr := ""

		// For API/WebSocket routes try the Authorization header first; neither
		// can follow a login redirect.
		if isAPIPath(path) {
			authHeader := c.Get("Authorization")
			if authHeader != "" {
				tokenStr = strings.TrimPrefix(authHeader, "Bearer ")
			}
		}

		// Fall back to cookie for all routes
		if tokenStr == "" {
			cookie := c.Cookies("jwt_token", "")
			if cookie != "" {
				tokenStr = cookie
			}
		}

		if tokenStr == "" {
			// Page routes bounce to the login form, API/WS routes get JSON 401.
			if !isAPIPath(path) {
				return redirectToLogin(c, path)
			}
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    401,
					"message": "Missing authorization header",
				},
			})
		}

		token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.ErrUnauthorized
			}
			if globalConfig == nil {
				return nil, fiber.ErrUnauthorized
			}
			return []byte(globalConfig.JWTSecret), nil
		})

		if err != nil || !token.Valid {
			if !isAPIPath(path) {
				c.ClearCookie("jwt_token")
				return redirectToLogin(c, path)
			}
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    401,
					"message": "Invalid or expired token",
				},
			})
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    401,
					"message": "Invalid token claims",
				},
			})
		}

		// Extract claims
		userID, _ := claims.GetSubject()
		username, _ := claims["username"].(string)
		role, _ := claims["role"].(string)
		lineID, _ := claims["line_id"].(string)

		// Store in context
		ctx := context.WithValue(c.Context(), ctxUserID, userID)
		ctx = context.WithValue(ctx, ctxUsername, username)
		ctx = context.WithValue(ctx, ctxRole, role)
		ctx = context.WithValue(ctx, ctxLineID, lineID)
		c.SetContext(ctx)

		return c.Next()
	}
}

// RequireRole checks if user has one of the required roles
func RequireRole(roles ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		role, ok := c.Context().Value(ctxRole).(string)
		c.Set("X-Auth-Role", role)
		c.Set("X-Auth-Ok", fmt.Sprintf("%v", ok))
		if !ok || role == "" {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    403,
					"message": "Insufficient permissions",
				},
			})
		}

		for _, r := range roles {
			if role == r {
				return c.Next()
			}
		}

		return c.JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    403,
				"message": "Insufficient permissions",
			},
		})
	}
}

// RequireAdmin checks if user is admin
func RequireAdmin() fiber.Handler {
	return RequireRole("admin")
}

// RequireManagerOrAdmin checks if user is manager or admin
func RequireManagerOrAdmin() fiber.Handler {
	return RequireRole("admin", "manager")
}

// RateLimit limits request rate per IP (skip if Redis unavailable)
func RateLimit(window time.Duration, maxRequests int) fiber.Handler {
	return func(c fiber.Ctx) error {
		if database.Redis == nil {
			return c.Next()
		}
		ip := c.IP()
		key := fmt.Sprintf("rate:%s", ip)
		count, err := database.Redis.Incr(database.Ctx, key).Result()
		if err != nil {
			return c.Next() // Fail open
		}
		if count == 1 {
			database.Redis.Expire(database.Ctx, key, window)
		}
		if count > int64(maxRequests) {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    429,
					"message": "Too many requests. Please try again later.",
				},
			})
		}
		return c.Next()
	}
}

// CorsConfig returns CORS middleware
func CorsConfig() fiber.Handler {
	return cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With"},
		ExposeHeaders:    []string{"X-Request-Id"},
		MaxAge:           3600,
		AllowCredentials: true,
	})
}

// AdminSecret checks admin secret header for internal API calls
func AdminSecret() fiber.Handler {
	return func(c fiber.Ctx) error {
		if globalConfig == nil {
			return c.JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    500,
					"message": "Configuration not initialized",
				},
			})
		}
		secret := c.Get("X-Admin-Secret")
		if secret != globalConfig.AdminSecret {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    403,
					"message": "Invalid admin secret",
				},
			})
		}
		return c.Next()
	}
}

// GenerateJWT generates a JWT token for the user
func GenerateJWT(cfg *config.Config, userID, username, role, lineID string) (string, error) {
	claims := jwt.MapClaims{
		"sub":      userID,
		"username": username,
		"role":     role,
		"line_id":  lineID,
		"exp":      time.Now().Add(cfg.JWTExpiry).Unix(),
		"iat":      time.Now().Unix(),
		"iss":      cfg.JWTIssuer,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.JWTSecret))
}

// ParseJWT parses and validates a JWT token
func ParseJWT(cfg *config.Config, tokenStr string) (*jwt.Token, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(cfg.JWTSecret), nil
	})
	if err != nil {
		return nil, err
	}
	return token, nil
}

// redirectToLogin sends an unauthenticated page request to the login form,
// preserving the requested path so the user lands where they intended.
func redirectToLogin(c fiber.Ctx, path string) error {
	target := "/admin/login"
	if path != "" && path != "/admin/" && path != "/admin/dashboard" {
		target += "?next=" + url.QueryEscape(path)
	}
	return c.Redirect().To(target)
}

// GetUserID extracts user ID from context
func GetUserID(c fiber.Ctx) string {
	if id, ok := c.Context().Value(ctxUserID).(string); ok {
		return id
	}
	return ""
}

// GetUsername extracts username from context
func GetUsername(c fiber.Ctx) string {
	if name, ok := c.Context().Value(ctxUsername).(string); ok {
		return name
	}
	return ""
}

// GetRole extracts role from context
func GetRole(c fiber.Ctx) string {
	if role, ok := c.Context().Value(ctxRole).(string); ok {
		return role
	}
	return ""
}

// GetLineID extracts LINE ID from context
func GetLineID(c fiber.Ctx) string {
	if id, ok := c.Context().Value(ctxLineID).(string); ok {
		return id
	}
	return ""
}

// ClientPort returns the source port of the connection the client used.
//
// It exists for one purpose: CGNAT attribution. On mobile networks hundreds of
// subscribers share a single public IPv4 address, so an ISP cannot resolve a
// record from an IP and a timestamp alone — they need the source port as well.
// Nginx forwards $remote_port as X-Client-Port; when that header is absent (local
// development, or a proxy that does not set it) this returns 0 and the report
// omits the field rather than inventing one.
func ClientPort(c fiber.Ctx) int {
	for _, header := range []string{"X-Client-Port", "X-Source-Port"} {
		raw := strings.TrimSpace(c.Get(header))
		if raw == "" {
			continue
		}
		n, err := strconv.Atoi(raw)
		if err == nil && n > 0 && n <= 65535 {
			return n
		}
	}
	return 0
}
