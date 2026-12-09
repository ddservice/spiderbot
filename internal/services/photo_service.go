package services

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"spider-bot/internal/config"
	"spider-bot/internal/database"

	"github.com/google/uuid"
)

// PhotoService handles photo upload and management
type PhotoService struct {
	cfg *config.Config
}

func NewPhotoService(cfg *config.Config) *PhotoService {
	return &PhotoService{cfg: cfg}
}

// UploadPhoto handles the business logic of saving a photo and its metadata
func (s *PhotoService) UploadPhoto(nameTh, category, userID string, file []byte, mimeType string) (*database.Photo, error) {
	userUUID := uuid.MustParse(userID)

	// Generate photo UUID and persist the bytes so the library has real files.
	photoUUID := uuid.New()
	ext := extensionForMime(mimeType)
	fileName := photoUUID.String() + ext

	uploadDir := "./data/uploads"
	if s.cfg != nil && s.cfg.PhotoStoragePath != "" {
		uploadDir = s.cfg.PhotoStoragePath
	}
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		return nil, fmt.Errorf("cannot create upload directory: %w", err)
	}
	if err := os.WriteFile(filepath.Join(uploadDir, fileName), file, 0o644); err != nil {
		return nil, fmt.Errorf("cannot store photo: %w", err)
	}

	publicURL := "/data/uploads/" + fileName
	thumbJSON := fmt.Sprintf(`{"small":%q,"medium":%q,"large":%q,"preview":%q}`,
		publicURL, publicURL, publicURL, publicURL)

	// Construct the Photo model
	photo := &database.Photo{
		ID:              photoUUID,
		NameTh:          nameTh,
		PrimaryCategory: category,
		UserID:          userUUID,
		SourceType:      "uploaded",
		MimeType:        mimeType,
		FileSize:        int64(len(file)),
		Status:          "active",
		EmotionTags:     []string{},
		TargetGroups:    []string{},
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	_, err := database.DB.Exec(
		`INSERT INTO photos (id, name_th, primary_category, user_id, source_type, source_url, mime_type, file_size,
		 thumbnail_paths, status, emotion_tags, target_groups, created_at, updated_at)
		 VALUES (?, ?, ?, ?, 'uploaded', ?, ?, ?, ?, 'active', '[]', '[]', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		photoUUID.String(), nameTh, category, userUUID.String(), publicURL, mimeType, len(file), thumbJSON)
	if err != nil {
		return nil, err
	}

	photo.SourceURL = &publicURL
	photo.ThumbnailPaths = []byte(thumbJSON)
	photo.MimeType = mimeType

	return photo, nil
}

// extensionForMime maps a detected MIME type to a safe file extension.
func extensionForMime(mimeType string) string {
	switch strings.ToLower(strings.TrimSpace(strings.Split(mimeType, ";")[0])) {
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	default:
		return ".jpg"
	}
}

// GetPhoto retrieves a photo by its UUID
func (s *PhotoService) GetPhoto(id string) (*database.Photo, error) {
	photoUUID := uuid.MustParse(id)

	var p database.Photo
	// Use string scanning compatible with both pg and sqlite
	var idStr, nameTh, primaryCategory, mimeType, status, createdAtStr string
	var subTypeRaw *string
	var viralScore int16
	var emotionTagsBytes, targetGroupsBytes []byte

	err := database.DB.QueryRow(
		"SELECT id, name_th, primary_category, sub_type, emotion_tags, target_groups, viral_score, source_type, file_size, mime_type, status, created_at FROM photos WHERE id = ?",
		photoUUID.String()).Scan(
		&idStr, &nameTh, &primaryCategory, &subTypeRaw, &emotionTagsBytes,
		&targetGroupsBytes, &viralScore, &p.SourceType, &p.FileSize, &mimeType, &status, &createdAtStr,
	)

	if err != nil {
		return nil, err
	}

	p.ID, _ = uuid.Parse(idStr)
	p.NameTh = nameTh
	p.PrimaryCategory = primaryCategory
	p.ViralScore = viralScore
	p.MimeType = mimeType
	p.Status = status

	sub := ""
	if subTypeRaw != nil {
		sub = *subTypeRaw
	}
	if sub != "" && sub != "{}" {
		p.SubType = &sub
	}

	p.EmotionTags = []string{}
	if len(emotionTagsBytes) > 0 {
		json.Unmarshal(emotionTagsBytes, &p.EmotionTags)
	}
	p.TargetGroups = []string{}
	if len(targetGroupsBytes) > 0 {
		json.Unmarshal(targetGroupsBytes, &p.TargetGroups)
	}

	if t, e := time.Parse(time.RFC3339, createdAtStr); e == nil {
		p.CreatedAt = t
	} else if t2, e2 := time.Parse("2006-01-02 15:04:05", createdAtStr); e2 == nil {
		p.CreatedAt = t2
	}

	return &p, nil
}

// UpdatePhotoMetadata updates the classification and scoring of a photo
func (s *PhotoService) UpdatePhotoMetadata(id string, emotionTags []string, targetGroups []string, viralScore int) error {
	photoUUID := uuid.MustParse(id)

	// Format JSON arrays for both pg and sqlite compatibility
	emotionJSON := "[]"
	if len(emotionTags) > 0 {
		et, _ := json.Marshal(emotionTags)
		emotionJSON = string(et)
	}
	groupJSON := "[]"
	if len(targetGroups) > 0 {
		gt, _ := json.Marshal(targetGroups)
		groupJSON = string(gt)
	}

	_, err := database.DB.Exec(
		"UPDATE photos SET emotion_tags = ?, target_groups = ?, viral_score = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		emotionJSON, groupJSON, viralScore, photoUUID.String())

	return err
}

// ListPhotos retrieves all active photos for the library
func (s *PhotoService) ListPhotos() ([]database.Photo, error) {
	rows, err := database.DB.Query("SELECT id, name_th, name_en, primary_category, sub_type, emotion_tags, target_groups, viral_score, source_type, source_url, file_size, mime_type, thumbnail_paths, status, created_at, updated_at FROM photos WHERE status = 'active' ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	photos := make([]database.Photo, 0)
	for rows.Next() {
		var p database.Photo
		// Use string scanning for UUID, []byte for arrays/jsonb — compatible with both pg and sqlite
		var idStr, nameTh, primaryCategory, sourceType, mimeType, status, createdAtStr, updatedAtStr string
		var nameEn, subTypeRaw, sourceURL *string
		var viralScore int16
		var fileSize int64
		var emotionTagsBytes, targetGroupsBytes, thumbnailBytes []byte

		if err := rows.Scan(
			&idStr, &nameTh, &nameEn, &primaryCategory, &subTypeRaw, &emotionTagsBytes,
			&targetGroupsBytes, &viralScore, &sourceType, &sourceURL, &fileSize, &mimeType,
			&thumbnailBytes, &status, &createdAtStr, &updatedAtStr,
		); err != nil {
			return nil, err
		}

		if uid, e := uuid.Parse(idStr); e == nil {
			p.ID = uid
		}
		p.NameTh = nameTh
		p.NameEn = nameEn
		p.PrimaryCategory = primaryCategory
		p.ViralScore = viralScore
		p.SourceType = sourceType
		p.SourceURL = sourceURL
		p.FileSize = fileSize
		p.MimeType = mimeType
		p.Status = status
		if len(thumbnailBytes) > 0 {
			p.ThumbnailPaths = thumbnailBytes
		}

		// Parse sub_type (nullable)
		if subTypeRaw != nil && *subTypeRaw != "" && *subTypeRaw != "{}" {
			val := *subTypeRaw
			p.SubType = &val
		}

		// Parse JSONB/text arrays — try JSON first, fallback to raw string
		p.EmotionTags = []string{}
		if len(emotionTagsBytes) > 0 {
			json.Unmarshal(emotionTagsBytes, &p.EmotionTags)
		}

		p.TargetGroups = []string{}
		if len(targetGroupsBytes) > 0 {
			json.Unmarshal(targetGroupsBytes, &p.TargetGroups)
		}

		// Parse created_at
		if t, e := time.Parse(time.RFC3339, createdAtStr); e == nil {
			p.CreatedAt = t
		} else if t2, e2 := time.Parse("2006-01-02 15:04:05", createdAtStr); e2 == nil {
			p.CreatedAt = t2
		}

		photos = append(photos, p)
	}
	return photos, nil
}
