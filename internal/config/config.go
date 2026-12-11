package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config holds all application configuration
type Config struct {
	// Server
	Port        string
	Env         string
	Prefork     bool
	BaseURL     string
	AdminSecret string

	// Database
	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string
	DBSSLMode  string
	DBDriver   string
	SQLitePath string

	// Redis
	RedisURL string

	// JWT
	JWTSecret string
	JWTExpiry time.Duration
	JWTIssuer string

	// LINE
	LINEChannelID     string
	LINEChannelSecret string
	LINEAccessToken   string
	LIFFID            string
	LIFFAdminID       string

	// Telegram
	TelegramBotToken string
	TelegramChatID   string

	// SMS Gateway
	SMSGatewayURL string
	SMSGatewayKey string

	// Storage
	PhotoStoragePath   string
	ThumbnailQuality   int
	MaxUploadSizeMB    int
	SupportedMIMETypes []string

	// Cloudflare
	CloudflareAPIKey string
	CloudflareEmail  string
	CloudflareZoneID string

	// Email
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPassword string
	SMTPFrom     string

	// Rate Limiting
	RateLimitWindow time.Duration
	RateLimitMax    int

	// Geo enrichment (IP geolocation + GPS reverse geocoding)
	GeoIPURL     string
	NominatimURL string

	// Geofencing
	GeofenceMinRadius float64
	GeofenceMaxRadius float64

	// Campaign
	DefaultCampaignExpiry time.Duration
	MaxCampaignsPerUser   int
	ShortLinkExpiry       time.Duration
}

func Load() *Config {
	// Set defaults
	viper.SetDefault("PORT", "8081")
	viper.SetDefault("ENV", "development")
	viper.SetDefault("DB_HOST", "localhost")
	viper.SetDefault("DB_PORT", "5432")
	viper.SetDefault("DB_NAME", "spider_bot")
	viper.SetDefault("DB_USER", "spider_bot")
	viper.SetDefault("DB_PASSWORD", "changeme")
	viper.SetDefault("DB_SSLMODE", "disable")
	viper.SetDefault("DB_DRIVER", "postgres")
	viper.SetDefault("SQLITE_PATH", "./data/spider_bot.db")
	viper.SetDefault("REDIS_URL", "redis://localhost:6379")
	viper.SetDefault("REDIS_SKIP", "0")
	viper.SetDefault("JWT_SECRET", "spider-bot-dev-secret-change-in-production")
	viper.SetDefault("JWT_EXPIRY", "24h")
	viper.SetDefault("LINE_CHANNEL_ID", "")
	viper.SetDefault("LINE_CHANNEL_SECRET", "")
	viper.SetDefault("LINE_ACCESS_TOKEN", "")
	viper.SetDefault("LIFF_ID", "")
	viper.SetDefault("LIFF_ADMIN_ID", "")
	viper.SetDefault("TELEGRAM_BOT_TOKEN", "")
	viper.SetDefault("TELEGRAM_CHAT_ID", "")
	viper.SetDefault("PHOTO_STORAGE_PATH", "./data/uploads")
	viper.SetDefault("THUMBNAIL_QUALITY", 85)
	viper.SetDefault("MAX_UPLOAD_SIZE_MB", 10)
	viper.SetDefault("RATE_LIMIT_WINDOW", "1m")
	viper.SetDefault("RATE_LIMIT_MAX", 100)
	viper.SetDefault("GEOIP_URL", "http://ip-api.com/json/")
	viper.SetDefault("NOMINATIM_URL", "https://nominatim.openstreetmap.org/reverse")

	// Read config file (.env) if exists
	viper.AddConfigPath(".")
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	_ = viper.ReadInConfig()

	// Read environment variables
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Parse JWT expiry
	jwtExpiry, _ := time.ParseDuration(viper.GetString("JWT_EXPIRY"))
	rateLimitWindow, _ := time.ParseDuration(viper.GetString("RATE_LIMIT_WINDOW"))

	// Parse supported mimetypes
	mimeStr := viper.GetStringSlice("SUPPORTED_MIMETYPES")
	if len(mimeStr) == 0 {
		mimeStr = []string{"image/jpeg", "image/png", "image/webp"}
	}

	return &Config{
		Port:                  viper.GetString("PORT"),
		Env:                   viper.GetString("ENV"),
		Prefork:               viper.GetBool("PREFORK"),
		BaseURL:               viper.GetString("BASE_URL"),
		AdminSecret:           viper.GetString("ADMIN_SECRET"),
		DBHost:                viper.GetString("DB_HOST"),
		DBPort:                viper.GetString("DB_PORT"),
		DBName:                viper.GetString("DB_NAME"),
		DBUser:                viper.GetString("DB_USER"),
		DBPassword:            viper.GetString("DB_PASSWORD"),
		DBSSLMode:             viper.GetString("DB_SSLMODE"),
		DBDriver:              viper.GetString("DB_DRIVER"),
		SQLitePath:            viper.GetString("SQLITE_PATH"),
		RedisURL:              viper.GetString("REDIS_URL"),
		JWTSecret:             viper.GetString("JWT_SECRET"),
		JWTExpiry:             jwtExpiry,
		JWTIssuer:             "spider-bot-v5",
		LINEChannelID:         viper.GetString("LINE_CHANNEL_ID"),
		LINEChannelSecret:     viper.GetString("LINE_CHANNEL_SECRET"),
		LINEAccessToken:       viper.GetString("LINE_ACCESS_TOKEN"),
		LIFFID:                viper.GetString("LIFF_ID"),
		LIFFAdminID:           viper.GetString("LIFF_ADMIN_ID"),
		TelegramBotToken:      viper.GetString("TELEGRAM_BOT_TOKEN"),
		TelegramChatID:        viper.GetString("TELEGRAM_CHAT_ID"),
		SMSGatewayURL:         viper.GetString("SMS_GATEWAY_URL"),
		SMSGatewayKey:         viper.GetString("SMS_GATEWAY_KEY"),
		PhotoStoragePath:      viper.GetString("PHOTO_STORAGE_PATH"),
		ThumbnailQuality:      viper.GetInt("THUMBNAIL_QUALITY"),
		MaxUploadSizeMB:       viper.GetInt("MAX_UPLOAD_SIZE_MB"),
		SupportedMIMETypes:    mimeStr,
		CloudflareAPIKey:      viper.GetString("CLOUDFLARE_API_KEY"),
		CloudflareEmail:       viper.GetString("CLOUDFLARE_EMAIL"),
		CloudflareZoneID:      viper.GetString("CLOUDFLARE_ZONE_ID"),
		SMTPHost:              viper.GetString("SMTP_HOST"),
		SMTPPort:              viper.GetInt("SMTP_PORT"),
		SMTPUser:              viper.GetString("SMTP_USER"),
		SMTPPassword:          viper.GetString("SMTP_PASSWORD"),
		SMTPFrom:              viper.GetString("SMTP_FROM"),
		RateLimitWindow:       rateLimitWindow,
		RateLimitMax:          viper.GetInt("RATE_LIMIT_MAX"),
		GeoIPURL:              viper.GetString("GEOIP_URL"),
		NominatimURL:          viper.GetString("NOMINATIM_URL"),
		GeofenceMinRadius:     50,
		GeofenceMaxRadius:     1000,
		DefaultCampaignExpiry: 30 * 24 * time.Hour,
		MaxCampaignsPerUser:   100,
		ShortLinkExpiry:       24 * time.Hour,
	}
}

// DSN returns PostgreSQL DSN string (postgres:// format for pgdriver)
func (c *Config) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName, c.DBSSLMode,
	)
}

// IsSQLite returns true when running local development with SQLite
func (c *Config) IsSQLite() bool {
	return strings.EqualFold(c.DBDriver, "sqlite")
}

// GetSQLitePath returns the SQLite database file path
func (c *Config) GetSQLitePath() string {
	return c.SQLitePath
}

// RedisAddr returns Redis address string
func (c *Config) RedisAddr() string {
	addr := os.Getenv("REDIS_URL")
	if addr == "" {
		addr = c.RedisURL
	}
	// Remove redis:// prefix if present
	addr = strings.TrimPrefix(addr, "redis://")
	return addr
}
