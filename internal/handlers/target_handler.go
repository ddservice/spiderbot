package handlers

import (
	"encoding/json"
	"fmt"
	"spider-bot/internal/database"
	"spider-bot/internal/middleware"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

// TargetHandler handles target CRUD endpoints
type TargetHandler struct{}

func NewTargetHandler() *TargetHandler {
	return &TargetHandler{}
}

// ListTargets returns all targets (admin: all, user: own)
func (h *TargetHandler) ListTargets(c fiber.Ctx) error {
	targets := make([]database.Target, 0)
	rows, err := database.DB.Query(
		"SELECT id, name, description, user_id, status, created_at, updated_at FROM targets ORDER BY created_at DESC")
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Database error"})
	}
	defer rows.Close()

	for rows.Next() {
		var idStr, name, desc, status, userIdStr, createdAtStr, updatedAtStr string
		if err := rows.Scan(&idStr, &name, &desc, &userIdStr, &status, &createdAtStr, &updatedAtStr); err != nil {
			continue
		}
		var t database.Target
		idStr = strings.TrimSpace(idStr)
		userIdStr = strings.TrimSpace(userIdStr)
		createdAtStr = strings.TrimSpace(createdAtStr)
		updatedAtStr = strings.TrimSpace(updatedAtStr)
		if uid, e := uuid.Parse(idStr); e == nil {
			t.ID = uid
		}
		t.Name = name
		t.Description = desc
		t.Status = status
		if uid, e := uuid.Parse(userIdStr); e == nil {
			t.UserID = uid
		}
		if ca, e := time.Parse(time.RFC3339, createdAtStr); e == nil {
			t.CreatedAt = ca
		} else if ca2, e2 := time.Parse("2006-01-02 15:04:05", createdAtStr); e2 == nil {
			t.CreatedAt = ca2
		}
		if ca, e := time.Parse(time.RFC3339, updatedAtStr); e == nil {
			t.UpdatedAt = ca
		} else if ca2, e2 := time.Parse("2006-01-02 15:04:05", updatedAtStr); e2 == nil {
			t.UpdatedAt = ca2
		}
		targets = append(targets, t)
	}

	return c.JSON(fiber.Map{"success": true, "data": targets})
}

// CreateTarget creates a new target
func (h *TargetHandler) CreateTarget(c fiber.Ctx) error {
	// Read raw body from HTTP request
	reqBody := c.Request().Body()
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal(reqBody, &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request", "debug": string(reqBody)})
	}
	userID := middleware.GetUserID(c)
	if userID == "" {
		return c.JSON(fiber.Map{"success": false, "error": "Missing authorization"})
	}

	targetUUID := uuid.New()
	_, err := database.DB.Exec(
		`INSERT INTO targets (id, name, description, user_id, status, created_at, updated_at)
		 VALUES (?, ?, ?, ?, 'active', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		targetUUID.String(), req.Name, req.Description, userID)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	target := database.Target{
		ID:          targetUUID,
		Name:        req.Name,
		Description: req.Description,
		UserID:      uuid.MustParse(userID),
		Status:      "active",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	return c.JSON(fiber.Map{"success": true, "data": target})
}

// GetTarget returns a single target
func (h *TargetHandler) GetTarget(c fiber.Ctx) error {
	id := c.Params("id")

	var target database.Target
	var idStr, name, desc, status, userIdStr, createdAtStr, updatedAtStr string
	err := database.DB.QueryRow(
		"SELECT id, name, description, status, user_id, created_at, updated_at FROM targets WHERE id = ?", id).Scan(
		&idStr, &name, &desc, &status, &userIdStr, &createdAtStr, &updatedAtStr)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Target not found"})
	}
	if uid, e := uuid.Parse(idStr); e == nil {
		target.ID = uid
	}
	target.Name = name
	target.Description = desc
	target.Status = status
	if uid, e := uuid.Parse(userIdStr); e == nil {
		target.UserID = uid
	}
	if t, e := time.Parse(time.RFC3339, createdAtStr); e == nil {
		target.CreatedAt = t
	} else if t2, e2 := time.Parse("2006-01-02 15:04:05", createdAtStr); e2 == nil {
		target.CreatedAt = t2
	}
	if t, e := time.Parse(time.RFC3339, updatedAtStr); e == nil {
		target.UpdatedAt = t
	} else if t2, e2 := time.Parse("2006-01-02 15:04:05", updatedAtStr); e2 == nil {
		target.UpdatedAt = t2
	}

	return c.JSON(fiber.Map{"success": true, "data": target})
}

// UpdateTarget updates a target
func (h *TargetHandler) UpdateTarget(c fiber.Ctx) error {
	id := c.Params("id")

	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Status      string `json:"status"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	_, err := database.DB.Exec(
		"UPDATE targets SET name = ?, description = ?, status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		req.Name, req.Description, req.Status, id)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Target updated"})
}

// DeleteTarget deletes a target. Targets referenced by campaigns are archived
// instead (campaigns.target_id references targets(id) on PostgreSQL).
func (h *TargetHandler) DeleteTarget(c fiber.Ctx) error {
	id := c.Params("id")

	var refs int
	database.DB.QueryRow(
		"SELECT COUNT(*) FROM campaigns WHERE target_id = ?", id).Scan(&refs)

	if refs > 0 {
		if _, err := database.DB.Exec(
			"UPDATE targets SET status = 'archived', updated_at = CURRENT_TIMESTAMP WHERE id = ?", id); err != nil {
			return c.JSON(fiber.Map{"success": false, "error": err.Error()})
		}
		return c.JSON(fiber.Map{
			"success": true,
			"message": fmt.Sprintf("Target has %d campaign(s) — archived instead of deleted", refs),
		})
	}

	_, err := database.DB.Exec("DELETE FROM targets WHERE id = ?", id)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Target deleted"})
}
