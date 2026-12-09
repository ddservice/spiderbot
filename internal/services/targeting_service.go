package services

import (
	"context"
	"encoding/json"
	"math"
	"spider-bot/internal/database"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// TargetProfilingService handles target profiling operations for spider-bot
type TargetProfilingService struct {
	ctx context.Context
}

// NewTargetProfilingService creates a new TargetProfilingService
func NewTargetProfilingService() *TargetProfilingService {
	return &TargetProfilingService{ctx: context.Background()}
}

// CalculateValueScore computes target value score 0.0-1.0
// based on device type, GPS accuracy, camera data, clipboard, and battery level
func (s *TargetProfilingService) CalculateValueScore(data map[string]interface{}) float64 {
	score := 0.0

	// Device type weight (0.0 - 0.25)
	if deviceType, ok := data["device_type"].(string); ok {
		switch deviceType {
		case "iphone", "ipad":
			score += 0.25
		case "samsung", "huawei":
			score += 0.20
		default:
			score += 0.10
		}
	}

	// GPS accuracy weight (0.0 - 0.20)
	if gpsData, ok := data["gps_data"].(map[string]interface{}); ok {
		if accuracy, ok := gpsData["accuracy"].(float64); ok {
			if accuracy < 10 {
				score += 0.20
			} else if accuracy < 100 {
				score += 0.15
			} else {
				score += 0.05
			}
		}
	}

	// Camera data weight (0.0 - 0.35)
	if cameraData, ok := data["camera_data"].(map[string]interface{}); ok {
		if _, exists := cameraData["front"]; exists {
			score += 0.20
		}
		if _, exists := cameraData["back"]; exists {
			score += 0.15
		}
	}

	// Clipboard data weight (0.0 - 0.10)
	if clipboard, ok := data["clipboard_data"].(string); ok && len(clipboard) > 10 {
		score += 0.10
	}

	// Battery level weight (0.0 - 0.05)
	if battery, ok := data["battery_level"].(float64); ok && battery > 80 {
		score += 0.05
	}

	// Cap at 1.0 and round to 2 decimal places
	if score > 1.0 {
		score = 1.0
	}
	return math.Round(score*100) / 100
}

// GetOrCreateProfile retrieves or creates a target profile by IP address
func (s *TargetProfilingService) GetOrCreateProfile(ipAddr string) (*database.TargetProfile, error) {
	var profile database.TargetProfile
	err := database.DB.QueryRow(
		"SELECT id, ip_address, name, value_score, traits, behavior_score, "+
			"interaction_count, last_interaction, preferred_channel, device_fingerprint, "+
			"assigned_template, status, created_at, updated_at "+
			"FROM target_profiles WHERE ip_address = ? LIMIT 1",
		ipAddr,
		&profile.ID, &profile.IPAddress, &profile.Name, &profile.ValueScore,
		&profile.Traits, &profile.BehaviorScore, &profile.InteractionCount,
		&profile.LastInteraction, &profile.PreferredChannel,
		&profile.DeviceFingerprint, &profile.AssignedTemplate,
		&profile.Status, &profile.CreatedAt, &profile.UpdatedAt,
	).Scan()

	if err != nil {
		// Create new profile
		log.Info().Str("ip", ipAddr).Msg("New target profile created")

		profile = database.TargetProfile{
			IPAddress:  ipAddr,
			ValueScore: 0.0,
			Traits:     []string{"new_target"},
			Status:     "active",
		}
		traitsJSON, _ := json.Marshal(profile.Traits)
		newID := uuid.New().String()
		_, err := database.DB.Exec(
			`INSERT INTO target_profiles (id, ip_address, value_score, traits, status, created_at)
			 VALUES (?, ?, 0, ?, 'active', CURRENT_TIMESTAMP)`,
			newID, ipAddr, string(traitsJSON))
		if err != nil {
			return nil, err
		}
		profile.ID = uuid.New()
		return &profile, nil
	}

	return &profile, nil
}

// UpdateProfileBehavior updates profile based on interaction data
func (s *TargetProfilingService) UpdateProfileBehavior(profileID uuid.UUID, data map[string]interface{}) error {
	score := s.CalculateValueScore(data)

	var currentScore float64
	var currentTraits []string
	var interactionCount int

	err := database.DB.QueryRow(
		"SELECT value_score, traits, interaction_count FROM target_profiles WHERE id = ?",
		profileID.String(),
		&currentScore, &currentTraits, &interactionCount,
	).Scan()
	if err != nil {
		return err
	}

	// Build trait list from interaction data
	traits := currentTraits
	if dt, ok := data["device_type"].(string); ok {
		traits = appendIfMissing(traits, dt+"_user")
	}
	if _, ok := data["gps_data"]; ok {
		traits = appendIfMissing(traits, "gps_enabled")
	}
	if _, ok := data["camera_data"]; ok {
		traits = appendIfMissing(traits, "camera_enabled")
	}
	if _, ok := data["clipboard_data"]; ok {
		traits = appendIfMissing(traits, "clipboard_accessed")
	}

	// Increment interaction count with engagement boost
	interactionCount++
	boostedScore := score
	if interactionCount > 3 {
		// Multi-interaction targets get a 0.1 score boost (capped at 1.0)
		boostedScore = math.Min(1.0, boostedScore+0.1)
	}

	traitsJSON, _ := json.Marshal(traits)
	_, err = database.DB.Exec(
		`UPDATE target_profiles SET value_score = ?, behavior_score = ?, interaction_count = ?,
		 last_interaction = CURRENT_TIMESTAMP, traits = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		boostedScore, score, interactionCount, string(traitsJSON), profileID.String())
	if err != nil {
		log.Error().Err(err).Str("profile_id", profileID.String()).Msg("Failed to update profile behavior")
	}
	return err
}

// IsHighValueTarget checks if a profile exceeds the HVT threshold (>= 0.8)
func (s *TargetProfilingService) IsHighValueTarget(profile *database.TargetProfile) bool {
	return profile.ValueScore >= 0.8
}

// AssignPremiumTemplate assigns a premium template to an HVT profile
func (s *TargetProfilingService) AssignPremiumTemplate(profileID uuid.UUID, templateSlug string) error {
	_, err := database.DB.Exec(
		"UPDATE target_profiles SET assigned_template = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		templateSlug, profileID.String())
	if err != nil {
		log.Error().Err(err).Str("profile", profileID.String()).Msg("Failed to assign premium template")
	}
	return err
}

// appendIfMissing returns a new slice with item added if not already present
func appendIfMissing(slice []string, item string) []string {
	for _, s := range slice {
		if s == item {
			return slice
		}
	}
	// Ensure we return a new slice (avoid mutating the original underlying array)
	newSlice := make([]string, len(slice), len(slice)+1)
	copy(newSlice, slice)
	newSlice = append(newSlice, item)
	return newSlice
}
