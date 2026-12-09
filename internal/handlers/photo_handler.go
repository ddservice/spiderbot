package handlers

import (
	"encoding/json"
	"spider-bot/internal/database"
	"spider-bot/internal/middleware"
	"spider-bot/internal/services"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

// PhotoHandler handles photo management endpoints
type PhotoHandler struct {
	photoService *services.PhotoService
}

func NewPhotoHandler(photoService *services.PhotoService) *PhotoHandler {
	return &PhotoHandler{photoService: photoService}
}

// UploadPhoto handles the upload of a photo and its metadata
func (h *PhotoHandler) UploadPhoto(c fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	// 1. Extract form values
	nameTh := c.FormValue("name_th")
	category := c.FormValue("category")

	// 2. Parse file
	file, err := c.FormFile("file")
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "File is required"})
	}

	// 3. Read file content
	src, err := file.Open()
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Failed to open file"})
	}
	defer src.Close()

	fileBytes := make([]byte, file.Size)
	n, _ := src.Read(fileBytes)
	fileBytes = fileBytes[:n]

	// 4. Call Service with simplified 5-param signature
	photo, err := h.photoService.UploadPhoto(nameTh, category, userID, fileBytes, "")
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "data": photo})
}

// GetPhoto retrieves a photo by its UUID
func (h *PhotoHandler) GetPhoto(c fiber.Ctx) error {
	id := c.Params("id")
	photo, err := h.photoService.GetPhoto(id)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Photo not found"})
	}

	return c.JSON(fiber.Map{"success": true, "data": photo})
}

// ListPhotos retrieves all active photos
func (h *PhotoHandler) ListPhotos(c fiber.Ctx) error {
	photos, err := h.photoService.ListPhotos()
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	// Flatten the thumbnail JSON + source URL into a single usable image URL so
	// the browser does not have to parse base64 JSON blobs.
	views := make([]fiber.Map, 0, len(photos))
	category := c.Query("category", "")
	for _, p := range photos {
		if category != "" && p.PrimaryCategory != category {
			continue
		}
		views = append(views, fiber.Map{
			"id":               p.ID,
			"name_th":          p.NameTh,
			"name_en":          p.NameEn,
			"primary_category": p.PrimaryCategory,
			"sub_type":         p.SubType,
			"emotion_tags":     p.EmotionTags,
			"target_groups":    p.TargetGroups,
			"viral_score":      p.ViralScore,
			"source_type":      p.SourceType,
			"source_url":       p.SourceURL,
			"thumb":            photoThumbURL(p),
			"file_size":        p.FileSize,
			"mime_type":        p.MimeType,
			"status":           p.Status,
			"created_at":       p.CreatedAt,
		})
	}

	return c.JSON(fiber.Map{"success": true, "data": views, "count": len(views)})
}

// photoThumbURL picks the best available image URL for a photo record.
func photoThumbURL(p database.Photo) string {
	if len(p.ThumbnailPaths) > 0 {
		var paths map[string]string
		if err := json.Unmarshal(p.ThumbnailPaths, &paths); err == nil {
			for _, key := range []string{"medium", "small", "large", "preview"} {
				if v := paths[key]; v != "" {
					return v
				}
			}
		}
	}
	if p.SourceURL != nil && *p.SourceURL != "" {
		return *p.SourceURL
	}
	return ""
}

// UpdatePhotoMetadata updates the classification and scoring (v5 feature)
func (h *PhotoHandler) UpdatePhotoMetadata(c fiber.Ctx) error {
	id := c.Params("id")

	var req struct {
		EmotionTags  []string `json:"emotion_tags"`
		TargetGroups []string `json:"target_groups"`
		ViralScore   int      `json:"viral_score"`
	}

	if err := c.Bind().Body(&req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request body"})
	}

	err := h.photoService.UpdatePhotoMetadata(id, req.EmotionTags, req.TargetGroups, req.ViralScore)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Metadata updated successfully"})
}

// DeletePhoto soft-deletes a photo
func (h *PhotoHandler) DeletePhoto(c fiber.Ctx) error {
	id := c.Params("id")

	_, err := uuid.Parse(id)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid photo ID"})
	}

	_, err = database.DB.Exec("UPDATE photos SET status = 'deleted', updated_at = CURRENT_TIMESTAMP WHERE id = ?", id)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Photo deleted"})
}

// UpdatePhoto updates photo metadata via form body
func (h *PhotoHandler) UpdatePhoto(c fiber.Ctx) error {
	id := c.Params("id")

	var req struct {
		NameTh       string   `json:"name_th"`
		Category     string   `json:"category"`
		SubType      string   `json:"sub_type"`
		EmotionTags  []string `json:"emotion_tags"`
		TargetGroups []string `json:"target_groups"`
		ViralScore   int      `json:"viral_score"`
	}
	if err := json.Unmarshal(c.Request().Body(), &req); err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	err := h.photoService.UpdatePhotoMetadata(id, req.EmotionTags, req.TargetGroups, req.ViralScore)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Photo updated"})
}

// ListPhotoCategories returns available photo categories
func (h *PhotoHandler) ListPhotoCategories(c fiber.Ctx) error {
	categories := []fiber.Map{
		{"slug": "character", "name": "Character", "count": 0},
		{"slug": "person", "name": "Person", "count": 0},
		{"slug": "animal", "name": "Animal", "count": 0},
		{"slug": "meme", "name": "Meme", "count": 0},
		{"slug": "news", "name": "News", "count": 0},
		{"slug": "nature", "name": "Nature", "count": 0},
		{"slug": "info", "name": "Info", "count": 0},
		{"slug": "illusion", "name": "Illusion", "count": 0},
		{"slug": "game", "name": "Game", "count": 0},
		{"slug": "celebrity", "name": "Celebrity", "count": 0},
		{"slug": "scenery", "name": "Scenery", "count": 0},
		{"slug": "food", "name": "Food", "count": 0},
		{"slug": "baby", "name": "Baby", "count": 0},
		{"slug": "couple", "name": "Couple", "count": 0},
		{"slug": "abstract", "name": "Abstract", "count": 0},
	}
	return c.JSON(fiber.Map{"success": true, "data": categories})
}

// ListPhotoTypes returns available photo sub-types grouped by category
func (h *PhotoHandler) ListPhotoTypes(c fiber.Ctx) error {
	types := []fiber.Map{
		{"category": "character", "types": []string{"robot", "animal_char", "cartoon", "mascot", "original"}},
		{"category": "person", "types": []string{"model", "random", "celebrity", "baby", "athlete"}},
		{"category": "meme", "types": []string{"trending", "classic", "relatable", "reaction", "comparison"}},
		{"category": "news", "types": []string{"breaking", "invest", "viral_news", "opinion", "sports_news"}},
	}
	return c.JSON(fiber.Map{"success": true, "data": types})
}

// GetPhotoAnalytics returns aggregated photo performance metrics
func (h *PhotoHandler) GetPhotoAnalytics(c fiber.Ctx) error {
	type Stat struct {
		TotalPhotos   int     `json:"total_photos"`
		TotalViews    int64   `json:"total_views"`
		TotalClicks   int64   `json:"total_clicks"`
		AvgViralScore float64 `json:"avg_viral_score"`
	}
	var stats Stat

	// Compatible with both pg and sqlite: use COALESCE with CAST
	err := database.DB.QueryRow(`
		SELECT COUNT(*), COALESCE(SUM(CAST(analytics->>'total_views' AS INTEGER)),0),
		       COALESCE(SUM(CAST(analytics->>'total_clicks' AS INTEGER)),0),
		       COALESCE(AVG(viral_score),0)
		FROM photos WHERE status = 'active'
	`).Scan(&stats.TotalPhotos, &stats.TotalViews, &stats.TotalClicks, &stats.AvgViralScore)
	if err != nil {
		return c.JSON(fiber.Map{"success": false, "error": "Database error: " + err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "data": stats})
}
