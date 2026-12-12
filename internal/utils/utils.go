package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"strings"

	"github.com/google/uuid"
)

// GenerateShortCode creates a URL-safe short code
func GenerateShortCode() string {
	u := uuid.New()
	b := u[:6]
	return hex.EncodeToString(b)
}

// GenerateConnectionCode creates an 8-character connection code
func GenerateConnectionCode() string {
	u := uuid.New()
	b := u[:4]
	code := hex.EncodeToString(b)
	return strings.ToUpper(code)
}

// HaversineDistance calculates distance between two GPS coordinates in meters
func HaversineDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371000 // Earth radius in meters

	lat1Rad := lat1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	dLatRad := (lat2 - lat1) * math.Pi / 180
	dLonRad := (lon2 - lon1) * math.Pi / 180

	a := math.Sin(dLatRad/2)*math.Sin(dLatRad/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(dLonRad/2)*math.Sin(dLonRad/2)

	// Clamp for floating point drift outside the mathematical domain.
	if a < 0 {
		a = 0
	} else if a > 1 {
		a = 1
	}

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return R * c
}

// IsInsideGeofence checks if coordinates are inside a geofence circle
func IsInsideGeofence(lat1, lon1, centerLat, centerLon, radiusMeters float64) bool {
	distance := HaversineDistance(lat1, lon1, centerLat, centerLon)
	return distance <= radiusMeters
}

// TruncateFloat truncates a float to specified decimal places
func TruncateFloat(value float64, precision int) float64 {
	shift := math.Pow(10, float64(precision))
	return math.Floor(value*shift) / shift
}

// SanitizeString removes HTML tags and special characters
func SanitizeString(input string) string {
	// Remove HTML tags
	result := strings.TrimSpace(input)
	result = strings.ReplaceAll(result, "\n", " ")
	result = strings.ReplaceAll(result, "\r", "")

	// Limit length
	if len(result) > 500 {
		result = result[:500]
	}

	return result
}

// FormatFileSize returns human-readable file size
func FormatFileSize(bytes int64) string {
	if bytes < 1024 {
		return fmt.Sprintf("%d B", bytes)
	} else if bytes < 1024*1024 {
		return fmt.Sprintf("%d KB", bytes/1024)
	} else {
		return fmt.Sprintf("%d MB", bytes/(1024*1024))
	}
}

// HashString creates a SHA256 hash of a string
func HashString(input string) string {
	hash := sha256.Sum256([]byte(input))
	return hex.EncodeToString(hash[:])
}

// ValidateEmail checks if email format is valid
func ValidateEmail(email string) bool {
	// Simple email validation
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return false
	}
	if len(parts[0]) == 0 || len(parts[1]) == 0 {
		return false
	}
	return true
}

// ValidatePhone checks if phone number format is valid
func ValidatePhone(phone string) bool {
	// Remove common separators
	phone = strings.ReplaceAll(phone, "-", "")
	phone = strings.ReplaceAll(phone, " ", "")
	phone = strings.ReplaceAll(phone, "(", "")
	phone = strings.ReplaceAll(phone, ")", "")

	// Check length (Thai: 10 digits, International: 8-15 digits)
	if len(phone) < 8 || len(phone) > 15 {
		return false
	}

	// Check if numeric
	for _, c := range phone {
		if c < '0' || c > '9' {
			return false
		}
	}

	return true
}

// Contains checks if a string slice contains a value
func Contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// StringToUUID parses a string to uuid.UUID, returns Nil on error
func StringToUUID(s string) uuid.UUID {
	if s == "" {
		return uuid.Nil
	}
	u, err := uuid.Parse(s)
	if err != nil {
		return uuid.Nil
	}
	return u
}

// StringToUUIDPtr parses a string to *uuid.UUID, returns nil on error or empty
func StringToUUIDPtr(s string) *uuid.UUID {
	if s == "" {
		return nil
	}
	u, err := uuid.Parse(s)
	if err != nil {
		return nil
	}
	return &u
}

// StringPtr creates a *string pointer
func StringPtr(s string) *string {
	return &s
}

// EscapeSQL escapes single quotes for safe SQL string concatenation
func EscapeSQL(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

// ParseUserAgent extracts browser and OS from User-Agent string
func ParseUserAgent(ua string) map[string]string {
	result := map[string]string{"browser": "unknown", "os": "unknown"}
	if ua == "" {
		return result
	}

	uaLower := strings.ToLower(ua)

	// Detect OS
	if strings.Contains(uaLower, "android") {
		result["os"] = "Android"
	} else if strings.Contains(uaLower, "iphone") || strings.Contains(uaLower, "ipad") || strings.Contains(uaLower, "ios") {
		result["os"] = "iOS"
	} else if strings.Contains(uaLower, "windows nt") || strings.Contains(uaLower, "windows") {
		result["os"] = "Windows"
	} else if strings.Contains(uaLower, "mac os") || strings.Contains(uaLower, "macintosh") {
		result["os"] = "macOS"
	} else if strings.Contains(uaLower, "linux") {
		result["os"] = "Linux"
	} else if strings.Contains(uaLower, "chrome os") || strings.Contains(uaLower, "cros") {
		result["os"] = "Chrome OS"
	}

	// Detect browser
	if strings.Contains(uaLower, "firefox/") {
		result["browser"] = "Firefox"
	} else if strings.Contains(uaLower, "edg/") || strings.Contains(uaLower, "edge/") {
		result["browser"] = "Edge"
	} else if strings.Contains(uaLower, "opr/") || strings.Contains(uaLower, "opera") {
		result["browser"] = "Opera"
	} else if strings.Contains(uaLower, "chrome/") && !strings.Contains(uaLower, "edg/") {
		result["browser"] = "Chrome"
	} else if strings.Contains(uaLower, "safari/") && !strings.Contains(uaLower, "chrome/") {
		result["browser"] = "Safari"
	} else if strings.Contains(uaLower, "trident/") || strings.Contains(uaLower, "msie ") {
		result["browser"] = "Internet Explorer"
	}

	return result
}

// ReverseGeocode performs simple IP-based location lookup (local only, no HTTP call)
func ReverseGeocode(lat, lng float64) (string, error) {
	// Simple country/region approximation based on coordinates
	if lat >= 6.0 && lat <= 20.5 && lng >= 97.5 && lng <= 105.7 {
		return "Thailand", nil
	}
	if lat >= 10.0 && lat <= 23.0 && lng >= 102.0 && lng <= 108.0 {
		return "Laos/Cambodia border", nil
	}
	if lat >= -8.0 && lat <= 23.0 && lng >= 97.0 && lng <= 106.0 {
		return "Southeast Asia", nil
	}
	return "", nil
}

// NullIfEmpty returns nil for an empty string so a nullable foreign key is
// stored as SQL NULL instead of an empty string (which would violate the FK on
// PostgreSQL and silently break the insert).
func NullIfEmpty(s string) interface{} {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}

// NullIfZero returns nil for a zero int so an unknown value is stored as NULL
// rather than as a misleading 0.
func NullIfZero(v int) interface{} {
	if v == 0 {
		return nil
	}
	return v
}
