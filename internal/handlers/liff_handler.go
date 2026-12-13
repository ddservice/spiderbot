package handlers

import (
	"encoding/json"
	"strings"
	"time"

	"spider-bot/internal/config"
	"spider-bot/internal/database"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// LIFFHandler serves LIFF bootstrap config and exchanges a LIFF/LINE ID token
// for a local session.
//
// Two LIFF apps share this backend:
//   - member: the operator app opened from the LINE rich menu (liff.line.me)
//   - admin:  the same admin panel, opened inside LINE
//
// The client passes which one it booted (`app`), and only the matching LIFF id
// is returned so a member app can never initialise with the admin id.
type LIFFHandler struct {
	cfg  *config.Config
	liff *services.LIFFService
}

func NewLIFFHandler(cfg *config.Config, liff *services.LIFFService) *LIFFHandler {
	return &LIFFHandler{cfg: cfg, liff: liff}
}

// Config returns the public LIFF bootstrap data. No auth: the SPA needs this
// before it can call liff.init().
func (h *LIFFHandler) Config(c fiber.Ctx) error {
	memberID, adminID := "", ""
	configured := false
	if h.liff != nil {
		memberID = h.liff.MemberLIFFID()
		adminID = h.liff.AdminLIFFID()
		configured = h.liff.Configured()
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"configured": configured,
			"member": fiber.Map{
				"liff_id":   memberID,
				"available": memberID != "" && configured,
			},
			"admin": fiber.Map{
				"liff_id":   adminID,
				"available": adminID != "" && configured,
			},
		},
	})
}

// authRequest is the LIFF login payload.
type liffAuthRequest struct {
	IDToken string `json:"id_token"`
	// AccessToken authorises the profile endpoint, where the display name, avatar and status
	// line live. The ID token carries a subset and is not live, so the profile is the better
	// source when it is available.
	AccessToken string `json:"access_token"`
	App         string `json:"app"` // "member" | "admin"
}

// Auth verifies a LIFF ID token and starts a local session.
//
// Outcomes:
//   - known active account     -> 200, cookie set, needs_onboarding=false
//   - known but not active     -> 403 with the account status (pending/suspended)
//   - unknown LINE user        -> account created with status=pending,
//     200 with needs_onboarding=true; the member app then shows the
//     registration/approval screen instead of the app.
func (h *LIFFHandler) Auth(c fiber.Ctx) error {
	if h.liff == nil || !h.liff.Configured() {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    "line_not_configured",
				"message": "LINE channel is not configured on this server",
			},
		})
	}

	var req liffAuthRequest
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "bad_request", "message": "Invalid request body"},
		})
	}

	profile, err := h.liff.VerifyIDToken(req.IDToken)
	if err != nil {
		log.Warn().Err(err).Str("app", req.App).Msg("LIFF token verification failed")
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "invalid_token", "message": "LINE identity could not be verified"},
		})
	}

	// The published profile: display name, avatar, status line. A failure here must not block
	// sign-in — the ID token already proved who they are — so the error is logged at debug and
	// the token's subset is used.
	var lineProfile *services.LINEProfile
	if strings.TrimSpace(req.AccessToken) != "" {
		if p, pErr := h.liff.FetchProfile(req.AccessToken); pErr == nil {
			lineProfile = p
			profile = services.MergeProfile(profile, p)
		} else {
			log.Debug().Err(pErr).Msg("LIFF profile lookup failed; using the ID token only")
		}
	}

	// Map the LINE user id (profile.Sub) to a local account.
	var idStr, name, username, role, status string
	err = database.DB.QueryRow(
		"SELECT id, name, COALESCE(username,''), role, status FROM users WHERE line_id = ?",
		profile.Sub,
	).Scan(&idStr, &name, &username, &role, &status)

	if err != nil {
		// First contact: create a pending account so an admin can approve it.
		newID := uuid.New()
		defaultName := profile.Name
		if strings.TrimSpace(defaultName) == "" {
			defaultName = "LINE " + lastN(profile.Sub, 6)
		}
		uname := "line_" + lastN(profile.Sub, 8)

		if _, insErr := database.DB.Exec(
			`INSERT INTO users (id, name, username, password_hash, line_id, role, status,
			                    line_display_name, line_avatar_url, line_status_message, line_language,
			                    created_at, updated_at)
			 VALUES (?, ?, ?, '', ?, 'operator', 'pending', ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
			newID.String(), defaultName, uname, profile.Sub,
			nullIfBlank(profile.Name), nullIfBlank(profile.Picture),
			nullIfBlank(lineProfileStatus(lineProfile)), nullIfBlank(lineProfileLang(lineProfile)),
		); insErr != nil {
			log.Error().Err(insErr).Msg("LIFF: failed to create pending account")
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"success": false,
				"error":   fiber.Map{"code": "account_error", "message": "Could not create the account"},
			})
		}

		return c.JSON(fiber.Map{
			"success": true,
			"data": fiber.Map{
				"needs_onboarding": true,
				"authenticated":    false,
				"profile": fiber.Map{
					"name":    defaultName,
					"picture": profile.Picture,
				},
				"message": "บัญชีถูกสร้างแล้ว รอผู้ดูแลระบบอนุมัติก่อนใช้งาน",
			},
		})
	}

	if status != "active" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"success": true,
			"data": fiber.Map{
				"authenticated":    false,
				"needs_onboarding": true,
				"status":           status,
				"profile": fiber.Map{
					"name":           name,
					"picture":        profile.Picture,
					"display_name":   profile.Name,
					"status_message": lineProfileStatus(lineProfile),
				},
				"message": statusMessage(status),
			},
		})
	}

	token, err := middleware.GenerateJWT(h.cfg, idStr, username, role, profile.Sub)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "token_error", "message": "Could not issue a session"},
		})
	}

	setSessionCookie(c, token, h.cfg)
	// Refresh the stored profile: a display name or avatar set months ago is probably wrong
	// by now, and this is the only moment the live values are available.
	if _, err := database.DB.Exec(
		`UPDATE users SET last_login = ?,
		        line_display_name   = COALESCE(?, line_display_name),
		        line_avatar_url     = COALESCE(?, line_avatar_url),
		        line_status_message = COALESCE(?, line_status_message),
		        line_language       = COALESCE(?, line_language)
		  WHERE id = ?`,
		nullIfBlank(profile.Name), nullIfBlank(profile.Picture),
		nullIfBlank(lineProfileStatus(lineProfile)), nullIfBlank(lineProfileLang(lineProfile)),
		idStr,
	); err != nil {
		log.Warn().Err(err).Str("user_id", idStr).Msg("LIFF: failed to update last_login")
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"authenticated": true,
			"user": fiber.Map{
				"id":       idStr,
				"name":     name,
				"username": username,
				"role":     role,
				"line_id":  profile.Sub,
				"picture":  profile.Picture,
			},
		},
	})
}

// Logout clears the session cookie.
func (h *LIFFHandler) Logout(c fiber.Ctx) error {
	c.ClearCookie("jwt_token")
	return c.JSON(fiber.Map{"success": true})
}

// setSessionCookie mirrors the HTML login cookie so both entry points share one
// session. SameSite=Lax is required for the LIFF webview (top-level navigation,
// not an iframe) and keeps the cookie off cross-site sub-requests.
func setSessionCookie(c fiber.Ctx, token string, cfg *config.Config) {
	secure := true
	if cfg != nil && strings.EqualFold(cfg.Env, "development") {
		secure = false
	}
	c.Cookie(&fiber.Cookie{
		Name:     "jwt_token",
		Value:    token,
		Expires:  time.Now().Add(24 * time.Hour),
		HTTPOnly: true,
		Secure:   secure,
		SameSite: "Lax",
		Path:     "/",
	})
}

func statusMessage(status string) string {
	switch status {
	case "pending":
		return "บัญชีรอการอนุมัติจากผู้ดูแลระบบ"
	case "suspended":
		return "บัญชีถูกระงับการใช้งาน"
	case "inactive":
		return "บัญชียังไม่เปิดใช้งาน"
	case "expired":
		return "บัญชีหมดอายุการใช้งาน"
	default:
		return "บัญชีไม่พร้อมใช้งาน (" + status + ")"
	}
}

// lastN returns the last n characters of s (LINE user ids are long; the tail
// keeps generated usernames readable and stable).
func lastN(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}

// nullIfBlank stores an absent profile field as NULL rather than an empty string.
func nullIfBlank(s string) interface{} {
	if s = strings.TrimSpace(s); s == "" {
		return nil
	}
	return s
}

// lineProfileStatus and lineProfileLang read a field that only the profile endpoint returns.
// They exist so a nil profile — no access token, or a failed lookup — cannot panic a sign-in.
func lineProfileStatus(p *services.LINEProfile) string {
	if p == nil {
		return ""
	}
	return p.StatusMessage
}

func lineProfileLang(p *services.LINEProfile) string {
	if p == nil {
		return ""
	}
	return p.Language
}
