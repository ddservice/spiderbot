package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"spider-bot/internal/config"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	"github.com/uptrace/bun/driver/pgdriver"
	_ "github.com/uptrace/bun/driver/sqliteshim"
	"golang.org/x/crypto/bcrypt"
)

var (
	DB    *bun.DB
	Redis *redis.Client
	Ctx   = context.Background()

	// isSQLite reports whether the active dialect is SQLite. Set by the
	// connectors before AutoMigrate runs; used to keep DDL portable.
	isSQLite bool
)

// autoIDColumn returns the dialect-appropriate auto-incrementing PK clause.
func autoIDColumn() string {
	if isSQLite {
		return "INTEGER PRIMARY KEY AUTOINCREMENT"
	}
	return "BIGSERIAL PRIMARY KEY"
}

// adaptSchema rewrites SQLite-only DDL fragments so the same migration set
// runs on PostgreSQL without a separate schema file.
func adaptSchema(stmt string) string {
	if isSQLite {
		return stmt
	}
	stmt = strings.ReplaceAll(stmt, "INTEGER PRIMARY KEY AUTOINCREMENT", "BIGSERIAL PRIMARY KEY")
	// PostgreSQL has no DOUBLE type.
	stmt = strings.ReplaceAll(stmt, " DOUBLE", " DOUBLE PRECISION")

	// The deployed production schema stores IDs as UUID, so new tables must use
	// the same type or their foreign keys fail with SQLSTATE 42804.
	stmt = regexp.MustCompile(`(^|[\s,(])([a-z_]*_id|id)( TEXT)`).ReplaceAllString(stmt, "${1}${2} UUID")
	return stmt
}

// ensureColumn adds a column to a table if it is missing, using an existence
// check that works on both SQLite (pragma_table_info) and PostgreSQL
// (information_schema.columns). CREATE TABLE IF NOT EXISTS never alters an
// existing table, so columns added after a schema shipped need this guarded
// ALTER. columnType is raw DDL (e.g. "TEXT", "INTEGER"); table and column are
// compile-time constants, never user input, so they are safe to splice.
func ensureColumn(table, column, columnType string) {
	exists := false
	if isSQLite {
		var n int
		if err := DB.QueryRow(
			"SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?", table, column,
		).Scan(&n); err == nil {
			exists = n > 0
		}
	} else {
		var n int
		if err := DB.QueryRow(
			`SELECT COUNT(*) FROM information_schema.columns
			 WHERE table_name = ? AND column_name = ?`, table, column,
		).Scan(&n); err == nil {
			exists = n > 0
		}
	}
	if exists {
		return
	}
	if _, err := DB.Exec("ALTER TABLE " + table + " ADD COLUMN " + column + " " + columnType); err != nil {
		log.Printf("[database] %s.%s add error: %v", table, column, err)
	} else {
		log.Printf("[database] %s.%s column added", table, column)
	}
}

// ConnectPostgres establishes PostgreSQL connection (or SQLite for local dev)
func ConnectPostgres(cfg *config.Config) error {
	// Local development: use SQLite
	if cfg.IsSQLite() {
		return connectSQLite(cfg)
	}
	isSQLite = false

	// Production: use PostgreSQL
	conn := pgdriver.NewConnector(pgdriver.WithDSN(cfg.DSN()))
	sqlDB := sql.OpenDB(conn)

	// Test connection
	if err := sqlDB.PingContext(Ctx); err != nil {
		return err
	}

	DB = bun.NewDB(sqlDB, pgdialect.New())

	log.Println("[database] PostgreSQL connected successfully")
	return nil
}

// connectSQLite establishes local development database using SQLite
func connectSQLite(cfg *config.Config) error {
	isSQLite = true
	dbPath := cfg.GetSQLitePath()

	// Ensure data directory exists
	dbDir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return fmt.Errorf("failed to create data directory: %w", err)
	}

	// Use a relative path (relative to cwd) for SQLite. On this Windows setup,
	// Go processes can only write to files in the cwd root — absolute paths and
	// subdirectory paths fail with "Access is denied". A relative path like
	// "spider_bot.db" resolves against cwd and allows writes.
	// The DB file must be in the cwd root (M:\PZ), not in a subdirectory.
	dsn := fmt.Sprintf("file:%s?cache=shared&_busy_timeout=5000", dbPath)
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return fmt.Errorf("failed to open SQLite database: %w", err)
	}

	// Test connection
	if err := sqlDB.PingContext(Ctx); err != nil {
		sqlDB.Close()
		return fmt.Errorf("failed to ping SQLite database: %w", err)
	}

	// Set connection pool settings for SQLite
	sqlDB.SetMaxOpenConns(1) // SQLite needs single writer
	sqlDB.SetMaxIdleConns(1)
	sqlDB.SetConnMaxLifetime(0)

	DB = bun.NewDB(sqlDB, sqlitedialect.New())

	log.Printf("[database] SQLite connected successfully (path: %s)", dbPath)
	log.Println("[database] ⚠️  SQLite mode — use .env with DB_DRIVER=sqlite for local dev")
	return nil
}

// ConnectRedis establishes Redis connection (skip for local dev)
func ConnectRedis(cfg *config.Config) error {
	// Skip Redis in local SQLite mode
	if cfg.IsSQLite() {
		log.Println("[database] Redis skipped (SQLite local mode)")
		return nil
	}

	addr := cfg.RedisAddr()
	rdb := redis.NewClient(&redis.Options{
		Addr: addr,
		DB:   0,
	})

	if err := rdb.Ping(Ctx).Err(); err != nil {
		return err
	}

	Redis = rdb
	log.Println("[database] Redis connected successfully")
	return nil
}

// AutoMigrate runs all schema migrations
func AutoMigrate() {
	log.Println("[database] Running auto-migrations...")

	// Create tables if not exist (SQLite-compatible)
	migrations := []string{
		// Users & Auth
		`CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			phone VARCHAR(20) UNIQUE,
			email VARCHAR(255) UNIQUE,
			username VARCHAR(100) UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			line_id VARCHAR(100) UNIQUE,
			role VARCHAR(20) NOT NULL DEFAULT 'operator',
			status VARCHAR(20) NOT NULL DEFAULT 'pending',
			subscription TEXT DEFAULT '{}',
			two_factor_enabled INTEGER DEFAULT 0,
			two_factor_secret VARCHAR(64),
			last_login TIMESTAMP,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// Domains
		`CREATE TABLE IF NOT EXISTS domains (
			id TEXT PRIMARY KEY,
			domain VARCHAR(255) UNIQUE NOT NULL,
			status VARCHAR(20) NOT NULL DEFAULT 'active',
			ssl_status VARCHAR(20) NOT NULL DEFAULT 'valid',
			proxy_status VARCHAR(20) NOT NULL DEFAULT 'proxied',
			health_checks INTEGER NOT NULL DEFAULT 0,
			last_health_check TIMESTAMP,
			rotation_count INTEGER NOT NULL DEFAULT 0,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// Targets
		`CREATE TABLE IF NOT EXISTS targets (
			id TEXT PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			description TEXT,
			status VARCHAR(20) NOT NULL DEFAULT 'active',
			user_id TEXT REFERENCES users(id),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(user_id, name)
		)`,

		// Templates
		`CREATE TABLE IF NOT EXISTS templates (
			id TEXT PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			slug VARCHAR(255) NOT NULL,
			category VARCHAR(100) NOT NULL,
			subcategory VARCHAR(100),
			description TEXT,
			html_body TEXT NOT NULL,
			head_tags TEXT,
			og_title VARCHAR(255),
			og_description TEXT,
			og_image_url VARCHAR(500),
			redirect_url VARCHAR(500),
			display_url VARCHAR(500),
			permissions VARCHAR(255) NOT NULL DEFAULT 'gps',
			template_type VARCHAR(20) NOT NULL DEFAULT 'standard',
			preview_url VARCHAR(500),
			status VARCHAR(20) NOT NULL DEFAULT 'active',
			version INTEGER NOT NULL DEFAULT 1,
			user_id TEXT REFERENCES users(id),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(slug, category, version)
		)`,

		// Template Versions
		`CREATE TABLE IF NOT EXISTS template_versions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			template_id TEXT REFERENCES templates(id),
			version INTEGER NOT NULL,
			html_body TEXT NOT NULL,
			head_tags TEXT,
			og_title VARCHAR(255),
			og_description TEXT,
			og_image_url VARCHAR(500),
			redirect_url VARCHAR(500),
			permissions VARCHAR(255),
			changes TEXT,
			created_by TEXT REFERENCES users(id),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// Campaigns
		`CREATE TABLE IF NOT EXISTS campaigns (
			id TEXT PRIMARY KEY,
			target_id TEXT REFERENCES targets(id),
			template_id TEXT REFERENCES templates(id),
			name VARCHAR(255) NOT NULL,
			message TEXT,
			link VARCHAR(500) NOT NULL,
			short_link VARCHAR(100) NOT NULL UNIQUE,
			status VARCHAR(20) NOT NULL DEFAULT 'active',
			scheduled_at TIMESTAMP,
			expires_at TIMESTAMP,
			max_clicks INTEGER DEFAULT 0,
			click_count INTEGER NOT NULL DEFAULT 0,
			permissions VARCHAR(255) NOT NULL DEFAULT 'gps',
			user_id TEXT REFERENCES users(id),
			ab_test_id TEXT,
			a_b_test_group VARCHAR(20),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// Photos (must be before zero_click_campaigns due to FK)
		`CREATE TABLE IF NOT EXISTS photos (
			id TEXT PRIMARY KEY,
			name_th VARCHAR(255) NOT NULL,
			name_en VARCHAR(255),
			primary_category VARCHAR(50) NOT NULL,
			sub_type VARCHAR(50),
			emotion_tags TEXT DEFAULT '[]',
			target_groups TEXT DEFAULT '[]',
			viral_score SMALLINT NOT NULL DEFAULT 0,
			source_type VARCHAR(20) NOT NULL DEFAULT 'uploaded',
			source_url VARCHAR(500),
			original_name VARCHAR(255),
			file_size INTEGER NOT NULL DEFAULT 0,
			mime_type VARCHAR(100) NOT NULL DEFAULT 'image/webp',
			width INTEGER,
			height INTEGER,
			thumbnail_paths TEXT,
			analytics TEXT DEFAULT '{}',
			status VARCHAR(20) NOT NULL DEFAULT 'active',
			user_id TEXT REFERENCES users(id),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// Zero Click Campaigns (must be after photos due to FK)
		`CREATE TABLE IF NOT EXISTS zero_click_campaigns (
			id TEXT PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			target_id TEXT REFERENCES targets(id),
			channel VARCHAR(20) NOT NULL,
			message TEXT,
			card_message VARCHAR(500),
			photo_id TEXT REFERENCES photos(id),
			landing_campaign_id TEXT REFERENCES campaigns(id),
			status VARCHAR(20) NOT NULL DEFAULT 'active',
			scheduled_at TIMESTAMP,
			expires_at TIMESTAMP,
			click_count INTEGER NOT NULL DEFAULT 0,
			share_count INTEGER NOT NULL DEFAULT 0,
			pixel_count INTEGER NOT NULL DEFAULT 0,
			user_id TEXT REFERENCES users(id),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// Zero Click Events
		`CREATE TABLE IF NOT EXISTS zero_click_events (
			id TEXT PRIMARY KEY,
			campaign_id TEXT REFERENCES zero_click_campaigns(id),
			ip_address TEXT NOT NULL,
			user_agent TEXT,
			device_info TEXT,
			location TEXT,
			event_type VARCHAR(20) NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// Data Records
		`CREATE TABLE IF NOT EXISTS data_records (
			id TEXT PRIMARY KEY,
			campaign_id TEXT REFERENCES campaigns(id),
			zero_campaign_id TEXT REFERENCES zero_click_campaigns(id),
			ip_address TEXT NOT NULL,
			user_agent TEXT,
			device_info TEXT,
			location TEXT,
			gps_data TEXT,
			camera_data TEXT,
			clipboard_data TEXT,
			apps_installed TEXT,
			wifi_networks TEXT,
			battery_level SMALLINT,
			network_type VARCHAR(20),
			language VARCHAR(20),
			timezone VARCHAR(50),
			os_version VARCHAR(100),
			browser_version VARCHAR(100),
			touch_enabled INTEGER DEFAULT 0,
			touch_points SMALLINT,
			webvpn_detected INTEGER DEFAULT 0,
			webrtc_leak TEXT,
			osint_address TEXT,
			trust_score INTEGER,
			form_data TEXT,
			client_sid VARCHAR(64),
			client_port INTEGER,
			bot_detected INTEGER DEFAULT 0,
			interaction_data TEXT,
			environment_data TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// MobiLocate Sessions
		`CREATE TABLE IF NOT EXISTS mobilocate_sessions (
			id TEXT PRIMARY KEY,
			target_id TEXT REFERENCES targets(id),
			device_id VARCHAR(100),
			device_name VARCHAR(255),
			device_model VARCHAR(255),
			os_version VARCHAR(100),
			status VARCHAR(20) NOT NULL DEFAULT 'connecting',
			last_position TEXT,
			current_position TEXT,
			connection_info TEXT,
			battery_level SMALLINT,
			wifi_networks TEXT,
			apps_installed TEXT,
			contacts_count INTEGER,
			sms_count INTEGER,
			photos_count INTEGER,
			session_started TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			session_ended TIMESTAMP,
			user_id TEXT REFERENCES users(id),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// Location History
		`CREATE TABLE IF NOT EXISTS location_history (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			session_id TEXT REFERENCES mobilocate_sessions(id),
			latitude DOUBLE NOT NULL,
			longitude DOUBLE NOT NULL,
			accuracy DOUBLE,
			altitude DOUBLE,
			speed DOUBLE,
			heading DOUBLE,
			source VARCHAR(20),
			"timestamp" TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// Geofences
		`CREATE TABLE IF NOT EXISTS geofences (
			id TEXT PRIMARY KEY,
			session_id TEXT REFERENCES mobilocate_sessions(id),
			name VARCHAR(255) NOT NULL,
			latitude DOUBLE NOT NULL,
			longitude DOUBLE NOT NULL,
			radius DOUBLE NOT NULL,
			enabled INTEGER NOT NULL DEFAULT 1,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// Geofence Alerts
		`CREATE TABLE IF NOT EXISTS geofence_alerts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			geofence_id TEXT REFERENCES geofences(id),
			session_id TEXT REFERENCES mobilocate_sessions(id),
			alert_type VARCHAR(20) NOT NULL,
			latitude DOUBLE,
			longitude DOUBLE,
			distance_from_center DOUBLE,
			accuracy DOUBLE,
			notified INTEGER NOT NULL DEFAULT 0,
			notified_at TIMESTAMP,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// Audit Logs
		`CREATE TABLE IF NOT EXISTS audit_logs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id TEXT REFERENCES users(id),
			action VARCHAR(100) NOT NULL,
			resource_type VARCHAR(50),
			resource_id TEXT,
			details TEXT,
			ip_address TEXT,
			user_agent TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// Target Profiles (spider-bot)
		`CREATE TABLE IF NOT EXISTS target_profiles (
			id TEXT PRIMARY KEY,
			ip_address TEXT UNIQUE NOT NULL,
			name VARCHAR(255) NOT NULL DEFAULT '',
			value_score DOUBLE NOT NULL DEFAULT 0,
			traits TEXT DEFAULT '[]',
			behavior_score DOUBLE NOT NULL DEFAULT 0,
			interaction_count INTEGER NOT NULL DEFAULT 0,
			last_interaction TIMESTAMP,
			preferred_channel VARCHAR(100),
			device_fingerprint TEXT,
			assigned_template VARCHAR(255),
			status VARCHAR(20) NOT NULL DEFAULT 'active',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// Template Categories
		`CREATE TABLE IF NOT EXISTS template_categories (
			id TEXT PRIMARY KEY,
			name_th VARCHAR(100) NOT NULL,
			name_en VARCHAR(100) NOT NULL,
			slug VARCHAR(100) UNIQUE NOT NULL,
			icon VARCHAR(50),
			sort_order INTEGER NOT NULL DEFAULT 0,
			is_active INTEGER NOT NULL DEFAULT 1,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// App Settings (key-value store)
		`CREATE TABLE IF NOT EXISTS app_settings (
			key VARCHAR(100) PRIMARY KEY,
			value TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// Auto Reply Rules
		`CREATE TABLE IF NOT EXISTS auto_reply_rules (
			id TEXT PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			campaign_id TEXT REFERENCES campaigns(id),
			trigger_event VARCHAR(50) NOT NULL DEFAULT 'hit',
			delay_seconds INTEGER NOT NULL DEFAULT 0,
			message_th TEXT NOT NULL,
			message_en TEXT,
			enabled INTEGER NOT NULL DEFAULT 1,
			user_id TEXT REFERENCES users(id),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// Webhooks
		`CREATE TABLE IF NOT EXISTS webhooks (
			id TEXT PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			url TEXT NOT NULL,
			events TEXT NOT NULL DEFAULT '',
			enabled INTEGER NOT NULL DEFAULT 1,
			secret TEXT,
			last_triggered TIMESTAMP,
			last_status_code INTEGER,
			failed_attempts INTEGER NOT NULL DEFAULT 0,
			user_id TEXT REFERENCES users(id),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// MobiLocate device pairing: short-lived code -> long-lived device token
		`CREATE TABLE IF NOT EXISTS mobilocate_pairings (
			id TEXT PRIMARY KEY,
			session_id TEXT NOT NULL REFERENCES mobilocate_sessions(id),
			code VARCHAR(16) NOT NULL,
			device_token VARCHAR(128) NOT NULL,
			expires_at TIMESTAMP NOT NULL,
			used_at TIMESTAMP,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// MobiLocate device data snapshots (contacts, sms, apps, wifi, photos)
		`CREATE TABLE IF NOT EXISTS mobilocate_device_data (
			id TEXT PRIMARY KEY,
			session_id TEXT NOT NULL REFERENCES mobilocate_sessions(id),
			data_type VARCHAR(32) NOT NULL,
			payload TEXT NOT NULL,
			item_count INTEGER NOT NULL DEFAULT 0,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
	}

	for i, migration := range migrations {
		if _, err := DB.Exec(adaptSchema(migration)); err != nil {
			log.Printf("[database] Migration %d error: %v", i+1, err)
		}
	}

	// Create indexes
	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_campaigns_status ON campaigns(status)`,
		`CREATE INDEX IF NOT EXISTS idx_campaigns_user ON campaigns(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_data_records_ip ON data_records(ip_address)`,
		`CREATE INDEX IF NOT EXISTS idx_data_records_created ON data_records(created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_photos_category ON photos(primary_category)`,
		`CREATE INDEX IF NOT EXISTS idx_photos_emotion ON photos(emotion_tags)`,
		`CREATE INDEX IF NOT EXISTS idx_zero_campaigns_channel ON zero_click_campaigns(channel)`,
		`CREATE INDEX IF NOT EXISTS idx_zero_click_events_campaign ON zero_click_events(campaign_id)`,
		`CREATE INDEX IF NOT EXISTS idx_mobilocate_status ON mobilocate_sessions(status)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_logs_user ON audit_logs(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_logs_action ON audit_logs(action)`,
		`CREATE INDEX IF NOT EXISTS idx_location_history_session ON location_history(session_id)`,
		`CREATE INDEX IF NOT EXISTS idx_location_history_timestamp ON location_history(timestamp)`,
		`CREATE INDEX IF NOT EXISTS idx_geofence_alerts_geofence ON geofence_alerts(geofence_id)`,
		`CREATE INDEX IF NOT EXISTS idx_template_versions_template ON template_versions(template_id)`,
		`CREATE INDEX IF NOT EXISTS idx_target_profiles_status ON target_profiles(status)`,
		`CREATE INDEX IF NOT EXISTS idx_target_profiles_score ON target_profiles(value_score DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_mobilocate_pairings_code ON mobilocate_pairings(code)`,
		`CREATE INDEX IF NOT EXISTS idx_mobilocate_device_data ON mobilocate_device_data(session_id, data_type)`,
	}

	for _, index := range indexes {
		if _, err := DB.Exec(index); err != nil {
			log.Printf("[database] Index error: %v", err)
		}
	}

	// data_records.trust_score was added after the original schema shipped.
	// CREATE TABLE IF NOT EXISTS never alters existing tables, so existing
	// databases need a guarded ADD COLUMN (existence check is dialect-safe).
	{
		exists := false
		if isSQLite {
			var n int
			if err := DB.QueryRow(
				"SELECT COUNT(*) FROM pragma_table_info('data_records') WHERE name = ?", "trust_score",
			).Scan(&n); err == nil {
				exists = n > 0
			}
		} else {
			var n int
			if err := DB.QueryRow(
				`SELECT COUNT(*) FROM information_schema.columns
				 WHERE table_name = 'data_records' AND column_name = ?`, "trust_score",
			).Scan(&n); err == nil {
				exists = n > 0
			}
		}
		if !exists {
			if _, err := DB.Exec("ALTER TABLE data_records ADD COLUMN trust_score INTEGER"); err != nil {
				log.Printf("[database] data_records.trust_score add error: %v", err)
			} else {
				log.Println("[database] data_records.trust_score column added")
			}
		}
	}

	// data_records.form_data — what the victim actually typed (login forms, OTP,
	// PIN). Added after the original schema, so it needs the same guarded
	// ADD COLUMN as trust_score: CREATE TABLE IF NOT EXISTS never alters an
	// existing table.
	{
		exists := false
		if isSQLite {
			var n int
			if err := DB.QueryRow(
				"SELECT COUNT(*) FROM pragma_table_info('data_records') WHERE name = ?", "form_data",
			).Scan(&n); err == nil {
				exists = n > 0
			}
		} else {
			var n int
			if err := DB.QueryRow(
				`SELECT COUNT(*) FROM information_schema.columns
				 WHERE table_name = 'data_records' AND column_name = ?`, "form_data",
			).Scan(&n); err == nil {
				exists = n > 0
			}
		}
		if !exists {
			if _, err := DB.Exec("ALTER TABLE data_records ADD COLUMN form_data TEXT"); err != nil {
				log.Printf("[database] data_records.form_data add error: %v", err)
			} else {
				log.Println("[database] data_records.form_data column added")
			}
		}
	}

	// data_records.client_sid — a browser-generated id that identifies one visit.
	// Every payload of that visit carries it, so the collector's parallel sends
	// collapse into one row without racing the first response.
	{
		exists := false
		if isSQLite {
			var n int
			if err := DB.QueryRow(
				"SELECT COUNT(*) FROM pragma_table_info('data_records') WHERE name = ?", "client_sid",
			).Scan(&n); err == nil {
				exists = n > 0
			}
		} else {
			var n int
			if err := DB.QueryRow(
				`SELECT COUNT(*) FROM information_schema.columns
				 WHERE table_name = 'data_records' AND column_name = ?`, "client_sid",
			).Scan(&n); err == nil {
				exists = n > 0
			}
		}
		if !exists {
			if _, err := DB.Exec("ALTER TABLE data_records ADD COLUMN client_sid VARCHAR(64)"); err != nil {
				log.Printf("[database] data_records.client_sid add error: %v", err)
			} else {
				log.Println("[database] data_records.client_sid column added")
			}
		}
		// Lookups by session need an index once the table grows.
		if _, err := DB.Exec(
			"CREATE INDEX IF NOT EXISTS idx_data_records_client_sid ON data_records(client_sid)"); err != nil {
			log.Printf("[database] client_sid index error: %v", err)
		}
	}

	// templates.display_url — the address a matching page shows in its own
	// browser-chrome bar (e.g. https://www.prd.go.th/...). It is presentation
	// only: the request still arrives on the real domain, which is what the
	// permission dialog shows.
	{
		exists := false
		if isSQLite {
			var n int
			if err := DB.QueryRow(
				"SELECT COUNT(*) FROM pragma_table_info('templates') WHERE name = ?", "display_url",
			).Scan(&n); err == nil {
				exists = n > 0
			}
		} else {
			var n int
			if err := DB.QueryRow(
				`SELECT COUNT(*) FROM information_schema.columns
				 WHERE table_name = 'templates' AND column_name = ?`, "display_url",
			).Scan(&n); err == nil {
				exists = n > 0
			}
		}
		if !exists {
			if _, err := DB.Exec("ALTER TABLE templates ADD COLUMN display_url VARCHAR(500)"); err != nil {
				log.Printf("[database] templates.display_url add error: %v", err)
			} else {
				log.Println("[database] templates.display_url column added")
			}
		}
	}

	// data_records.client_port — the source port of the visitor's connection.
	//
	// Mobile carriers put hundreds of subscribers behind one public address
	// (CGNAT), so an ISP cannot identify a record from IP and time alone: their NAT
	// log is keyed on IP + time + source port. Without this column the platform
	// holds data that cannot be resolved to a subscriber at all.
	{
		exists := false
		if isSQLite {
			var n int
			if err := DB.QueryRow(
				"SELECT COUNT(*) FROM pragma_table_info('data_records') WHERE name = ?", "client_port",
			).Scan(&n); err == nil {
				exists = n > 0
			}
		} else {
			var n int
			if err := DB.QueryRow(
				`SELECT COUNT(*) FROM information_schema.columns
				 WHERE table_name = 'data_records' AND column_name = ?`, "client_port",
			).Scan(&n); err == nil {
				exists = n > 0
			}
		}
		if !exists {
			if _, err := DB.Exec("ALTER TABLE data_records ADD COLUMN client_port INTEGER"); err != nil {
				log.Printf("[database] data_records.client_port add error: %v", err)
			} else {
				log.Println("[database] data_records.client_port column added")
			}
		}
	}

	// Deep-collection columns added after the schema shipped: the phishing and
	// zero-click collectors now send automation signals, behaviour snapshots and
	// environment probes, and each gets a dedicated column so the record list can
	// filter and report on them without parsing device_info.
	ensureColumn("data_records", "bot_detected", "INTEGER DEFAULT 0")
	ensureColumn("data_records", "interaction_data", "TEXT")
	ensureColumn("data_records", "environment_data", "TEXT")

	// zero_click_campaigns.short_link — GenerateShareLink writes a share path here,
	// but the column was never created, so every share attempt failed with
	// "column short_link does not exist" and the delivery step had no link.
	{
		exists := false
		if isSQLite {
			var n int
			if err := DB.QueryRow(
				"SELECT COUNT(*) FROM pragma_table_info('zero_click_campaigns') WHERE name = ?", "short_link",
			).Scan(&n); err == nil {
				exists = n > 0
			}
		} else {
			var n int
			if err := DB.QueryRow(
				`SELECT COUNT(*) FROM information_schema.columns
				 WHERE table_name = 'zero_click_campaigns' AND column_name = ?`, "short_link",
			).Scan(&n); err == nil {
				exists = n > 0
			}
		}
		if !exists {
			if _, err := DB.Exec("ALTER TABLE zero_click_campaigns ADD COLUMN short_link VARCHAR(100)"); err != nil {
				log.Printf("[database] zero_click_campaigns.short_link add error: %v", err)
			} else {
				log.Println("[database] zero_click_campaigns.short_link column added")
			}
		}
	}

	// Pin where a zero-click tap lands. Without this, every new campaign on the
	// account (including deploy verification campaigns) silently changes every
	// existing zero-click share.
	{
		exists := false
		if isSQLite {
			var n int
			if err := DB.QueryRow(
				"SELECT COUNT(*) FROM pragma_table_info('zero_click_campaigns') WHERE name = ?", "landing_campaign_id",
			).Scan(&n); err == nil {
				exists = n > 0
			}
		} else {
			var n int
			if err := DB.QueryRow(
				`SELECT COUNT(*) FROM information_schema.columns
				 WHERE table_name = 'zero_click_campaigns' AND column_name = ?`, "landing_campaign_id",
			).Scan(&n); err == nil {
				exists = n > 0
			}
		}
		if !exists {
			if _, err := DB.Exec("ALTER TABLE zero_click_campaigns ADD COLUMN landing_campaign_id TEXT"); err != nil {
				log.Printf("[database] zero_click_campaigns.landing_campaign_id add error: %v", err)
			} else {
				log.Println("[database] zero_click_campaigns.landing_campaign_id column added")
			}
		}
	}

	// Older deployments created photos.emotion_tags / target_groups as text[]
	// while this codebase stores JSON text. Convert them once so seeding and
	// reads work on PostgreSQL. The default must be dropped first because
	// PostgreSQL refuses to cast a column default implicitly.
	if !isSQLite {
		for _, column := range []string{"emotion_tags", "target_groups"} {
			var dataType string
			if err := DB.QueryRow(
				`SELECT data_type FROM information_schema.columns
				 WHERE table_schema = current_schema() AND table_name = 'photos' AND column_name = ?`,
				column).Scan(&dataType); err != nil {
				log.Printf("[database] photos.%s type lookup error: %v", column, err)
				continue
			}
			if dataType != "ARRAY" {
				continue
			}

			stmts := []string{
				"ALTER TABLE photos ALTER COLUMN " + column + " DROP DEFAULT",
				"ALTER TABLE photos ALTER COLUMN " + column + " TYPE JSONB USING to_jsonb(" + column + ")",
				"ALTER TABLE photos ALTER COLUMN " + column + " SET DEFAULT '[]'::jsonb",
			}
			for _, stmt := range stmts {
				if _, err := DB.Exec(stmt); err != nil {
					log.Printf("[database] photos.%s conversion error: %v", column, err)
					break
				}
			}
			log.Printf("[database] photos.%s converted from text[] to jsonb", column)
		}
	}

	// LINE account linking: lets an existing panel user attach their LINE id
	// instead of the webhook inventing a separate "LINE User" row.
	// A/B pairs share this id so a test can be listed, compared and stopped as
	// one unit instead of as two unrelated campaigns.
	{
		exists := false
		if isSQLite {
			var n int
			if err := DB.QueryRow(
				"SELECT COUNT(*) FROM pragma_table_info('campaigns') WHERE name = ?", "ab_test_id",
			).Scan(&n); err == nil {
				exists = n > 0
			}
		} else {
			var n int
			if err := DB.QueryRow(
				`SELECT COUNT(*) FROM information_schema.columns
				 WHERE table_name = 'campaigns' AND column_name = ?`, "ab_test_id",
			).Scan(&n); err == nil {
				exists = n > 0
			}
		}
		if !exists {
			if _, err := DB.Exec("ALTER TABLE campaigns ADD COLUMN ab_test_id TEXT"); err != nil {
				log.Printf("[database] campaigns.ab_test_id add error: %v", err)
			} else {
				log.Println("[database] campaigns.ab_test_id column added")
			}
		}
	}

	migrateLineLinkCodes()

	// LINE profile: display name, avatar and status line for a linked account.
	migrateUserLineProfile()

	log.Println("[database] Auto-migrations completed")
}

// SeedDefaultAdmin ensures the default admin account exists.
//
// IMPORTANT: this runs on every boot and must stay idempotent. It must NEVER
// drop or recreate the users table — doing so destroys every registered account
// and changes the admin UUID, which orphans every record keyed by user_id.
func SeedDefaultAdmin() {
	var exists int
	if err := DB.QueryRow("SELECT COUNT(*) FROM users WHERE username = 'admin'").Scan(&exists); err != nil {
		log.Printf("[database] Admin lookup error: %v", err)
		return
	}
	if exists > 0 {
		log.Println("[database] Admin user already exists, skipping seed")
		return
	}

	password := os.Getenv("ADMIN_PASSWORD")
	if password == "" {
		password = "admin123"
		log.Println("[database] ⚠️  ADMIN_PASSWORD not set — seeding the default password. Change it after first login.")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("[database] Hash password error: %v", err)
		return
	}

	adminID := uuid.New().String()
	// CURRENT_TIMESTAMP works on both SQLite and PostgreSQL.
	query := "INSERT INTO users (id, name, username, password_hash, role, status, created_at, updated_at) VALUES ('" +
		adminID + "', 'ผู้ดูแลระบบ', 'admin', '" + string(hash) + "', 'admin', 'active', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)"
	if _, err := DB.Exec(query); err != nil {
		log.Printf("[database] Seed admin error: %v", err)
		return
	}

	log.Println("[database] Default admin user created (username: admin)")
}

// SeedInitialData seeds initial template categories, templates, targets, and photos
func SeedInitialData() {
	// Get admin user ID for ownership references
	var adminID string
	err := DB.QueryRow("SELECT id FROM users WHERE username = 'admin'").Scan(&adminID)
	if err != nil {
		log.Printf("[database] Admin ID lookup error: %v (will skip seeded ownership)", err)
		adminID = ""
	}

	// ============================================================
	// 1. Seed template categories
	// ============================================================
	categories := []struct {
		NameTh string
		NameEn string
		Slug   string
	}{
		{"ธนาคาร", "bank", "bank"},
		{"โซเชียลมีเดีย", "social-media", "social"},
		{"รัฐบาล", "government", "government"},
		{"ช้อปปิ้ง", "shopping", "shopping"},
		{"โทรคมนาคม", "telecom", "telecom"},
		{"คริปโทเคอร์เรนซี", "crypto", "crypto"},
		{"สุขภาพ", "health", "health"},
		{"ข่าวด่วน", "news", "news"},
	}

	for _, cat := range categories {
		var count int
		err := DB.QueryRow(
			"SELECT COUNT(*) FROM template_categories WHERE slug = '" + cat.Slug + "'").Scan(&count)
		if err != nil || count == 0 {
			if _, err := DB.Exec(
				`INSERT INTO template_categories (id, name_th, name_en, slug, sort_order)
				 VALUES (?, ?, ?, ?, ?)`,
				uuid.New().String(), cat.NameTh, cat.NameEn, cat.Slug, len(categories)); err != nil {
				log.Printf("[database] Seed category %q error: %v", cat.Slug, err)
			}
		}
	}

	// ============================================================
	// 2. Seed default targets (sample targets for testing)
	// ============================================================
	defaultTargets := []struct {
		Name        string
		Description string
	}{
		{"ลูกค้า SCB", "ลูกค้าธนาคารกสิกรไทย — เป้าหมายโอนเงิน"},
		{"ผู้ใช้ Facebook", "ผู้ใช้ Facebook ที่อาจโดน phishing"},
		{"ผู้เล่นเกมออนไลน์", "ผู้เล่นเกมออนไลน์ — target กลุ่มวัยรุ่น"},
		{"ผู้ช้อปออนไลน์", "ผู้ใช้งาน Shopee/Lazada — target กลุ่มช้อปปิ้ง"},
		{"ผู้ใช้งาน Google", "ผู้ใช้งาน Gmail/Google Drive — target กลุ่มองค์กร"},
	}

	for _, tgt := range defaultTargets {
		var count int
		err := DB.QueryRow(
			"SELECT COUNT(*) FROM targets WHERE name = '" + tgt.Name + "'").Scan(&count)
		if err != nil || count == 0 {
			uid := adminID
			if uid == "" {
				uid = "'" + uuid.New().String() + "'"
			} else {
				uid = "'" + uid + "'"
			}
			if _, err := DB.Exec(
				"INSERT INTO targets (id, name, description, status, user_id, created_at, updated_at) VALUES ('" +
					uuid.New().String() + "', '" +
					tgt.Name + "', '" +
					tgt.Description + "', 'active', " + uid + ", CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)"); err != nil {
				log.Printf("[database] Seed target %q error: %v", tgt.Name, err)
			}
		}
	}

	// ============================================================
	// 3. Seed sample templates
	// ============================================================
	simpleHTML := `<html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><style>body{font-family:sans-serif;padding:20px;text-align:center;background:#f5f5f5}.logo{max-width:150px;margin:20px auto}.btn{display:inline-block;padding:12px 30px;background:#e60000;color:#fff;border-radius:6px;text-decoration:none;margin:10px 0}.info{background:#fff;padding:15px;border-radius:8px;margin:15px 0;text-align:left}</style></head><body><div class="logo"><h1 id="template_name">แจ้งเตือน</h1></div><div class="info"><p>เรียนลูกค้าที่เคารพ</p><p>กรุณายืนยันข้อมูลภายใน 24 ชั่วโมง</p></div><a href="%redirect%" class="btn">ยืนยันตัวตน</a></body></html>`

	defaultTemplates := []struct {
		Name        string
		Slug        string
		Category    string
		Description string
		Permissions string
		RedirectURL string
	}{
		// Bank (5 templates)
		{"SCB EASY Alert", "scb-easy-alert", "bank", "หน้าแจ้งเตือน SCB EASY — ลอกแบบหน้า login", "gps,device", "https://www.scb.co.th"},
		{"KBank Transaction", "kbank-transaction", "bank", "หน้าแจ้งเตือนรายการโอนเงินผิดปกติ KBank", "gps,camera", "https://www.kbank.co.th"},
		{"Krungthai Alert", "krungthai-alert", "bank", "หน้าแจ้งเตือน Krungthai — ยืนยันตัวตน", "gps,device", "https://www.krungthai.com"},
		{"Bangkok Bank Alert", "bangkokbank-alert", "bank", "หน้าแจ้งเตือน Bangkok Bank — รายการผิดปกติ", "gps,camera", "https://www.bangkokbank.com"},
		{"ออมสิน Alert", "gsb-alert", "bank", "หน้าแจ้งเตือนออมสิน — ตรวจสอบบัญชี", "gps", "https://www.gsb.or.th"},
		
		// Social (6 templates)
		{"Facebook Login", "facebook-login", "social", "หน้า login Facebook — ดึงข้อมูล GPS", "gps", "https://www.facebook.com"},
		{"Google Drive Share", "gdrive-share", "social", "หน้า Google Drive — แจ้งเตือนแชร์ไฟล์", "gps,device", "https://drive.google.com"},
		{"Instagram Login", "instagram-login", "social", "หน้า login Instagram — ยืนยันตัวตน", "gps", "https://www.instagram.com"},
		{"LINE Official", "line-official", "social", "หน้า LINE Official Account — แจ้งเตือนใหม่", "gps,device", "https://line.me"},
		{"TikTok Verify", "tiktok-verify", "social", "หน้า TikTok — ยืนยันบัญชี", "gps,camera", "https://www.tiktok.com"},
		{"YouTube Share", "youtube-share", "social", "หน้า YouTube — แชร์วิดีโอ", "gps", "https://www.youtube.com"},
		
		// Government (8 templates)
		{"กรมบังคับคดี", "dlt-alert", "government", "หน้าแจ้งเตือนกรมบังคับคดี", "gps,camera", "https://www.dlt.go.th"},
		{"กรมสรรพากร", "rd-alert", "government", "หน้ากรมสรรพากร — คืนภาษี", "gps,device", "https://www.rd.go.th"},
		{"การไฟฟ้า", "pea-alert", "government", "หน้าการไฟฟ้า — คืนเงินเกิน", "gps", "https://www.pea.co.th"},
		{"กรมที่ดิน", "land-dept", "government", "หน้ากรมที่ดิน — โฉนด", "gps,camera", "https://www.land.go.th"},
		{"กรมสัสดี", "disi-alert", "government", "หน้ากรมสัสดี — ทหาร", "gps", "https://www.dns.mil.th"},
		{"ขนส่ง", "dlt-vehicle", "government", "หน้าขนส่ง — ต่อภาษีรถ", "gps,device", "https://www.dlt.go.th"},
		{"ป.ป.ช.", "nacc-alert", "government", "หน้า ป.ป.ช. — ตรวจสอบทรัพย์สิน", "gps", "https://www.nacc.go.th"},
		{"ตำรวจแห่งชาติ", "police-alert", "government", "หน้าตำรวจ — ใบเรียกตรวจ", "gps,camera", "https://www.police.go.th"},
		
		// Shopping (5 templates)
		{"Kerry Express Track", "kerry-track", "shopping", "หน้า Kerry Express — ติดตามพัสดุ", "gps", "https://www.kerryexpress.co.th"},
		{"Shopee Alert", "shopee-alert", "shopping", "หน้า Shopee — แจ้งเตือนคำสั่งซื้อ", "gps,device", "https://shopee.co.th"},
		{"Lazada Alert", "lazada-alert", "shopping", "หน้า Lazada — พัสดุถึงคลัง", "gps", "https://www.lazada.co.th"},
		{"J&T Express", "jt-track", "shopping", "หน้า J&T Express — ติดตามพัสดุ", "gps", "https://jtexpress.co.th"},
		{"Flash Express", "flash-track", "shopping", "หน้า Flash Express — พัสดุกำลังส่ง", "gps", "https://www.flashexpress.co.th"},
		
		// Telecom (4 templates)
		{"AIS Promo", "ais-promo", "telecom", "หน้า AIS — โปรโมชั่นพิเศษ", "gps,device", "https://www.aisthailand.com"},
		{"dtac Promo", "dtac-promo", "telecom", "หน้า dtac — แพ็กเกจใหม่", "gps", "https://www.dtac.co.th"},
		{"True Move H", "true-move", "telecom", "หน้า True Move H — ตรวจสอบเบอร์", "gps,device", "https://www.truemoveh.com"},
		{"AIS Bill", "ais-bill", "telecom", "หน้า AIS — บิลรายเดือน", "gps", "https://www.aisthailand.com"},
		
		// Crypto/Wallet (4 templates)
		{"TrueMoney Wallet", "truemoney-wallet", "crypto", "หน้า TrueMoney Wallet — เติมเงิน", "gps,device", "https://www.truemoney.com"},
		{"Line Pay", "linepay-alert", "crypto", "หน้า Line Pay — ค้างชำระ", "gps", "https://pay.line.me"},
		{"Binance Alert", "binance-alert", "crypto", "หน้า Binance — ถอน BTC", "gps,device", "https://www.binance.com"},
		{"ราคาทองคำ", "gold-price", "crypto", "หน้าราคาทองคำ — แจ้งเตือน", "gps", ""},
		
		// Health (3 templates)
		{"นัดหมายแพทย์", "doctor-appointment", "health", "หน้าโรงพยาบาล — นัดหมาย", "gps,device", ""},
		{"แจ้งเตือนโรค", "disease-alert", "health", "หน้ากรมควบคุมโรค — แจ้งเตือน", "gps", "https://ddc.moph.go.th"},
		{"เคลมประกัน", "insurance-claim", "health", "หน้าประกันสังคม — เคลม", "gps,camera", "https://www.sso.go.th"},
		
		// News (2 templates)
		{"ข่าวด่วนไวรัล", "viral-news", "news", "หน้าข่าวด่วน — ให้กดอนุญาต GPS", "gps", ""},
		{"ข่าวไทยรัฐ", "thairath-news", "news", "หน้าไทยรัฐ — ข่าวเด่น", "gps", "https://www.thairath.co.th"},
	}

	for _, tpl := range defaultTemplates {
		var count int
		err := DB.QueryRow(
			"SELECT COUNT(*) FROM templates WHERE slug = '" + tpl.Slug + "'").Scan(&count)
		if err != nil || count == 0 {
			uid := adminID
			if uid == "" {
				uid = "'" + uuid.New().String() + "'"
			} else {
				uid = "'" + uid + "'"
			}
			htmlBody := simpleHTML
			if tpl.Name == "SCB EASY Alert" {
				htmlBody = `<html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><style>body{font-family:'Segoe UI',sans-serif;padding:0;margin:0;background:#f6f6f6}.wrap{max-width:400px;margin:0 auto;background:#fff;min-height:100vh}.header{background:#1a1a2e;padding:20px;text-align:center;color:#fff}.header h1{margin:0;font-size:18px}.content{padding:20px}.info-box{background:#f0f7ff;border-left:4px solid #1a1a2e;padding:12px;margin:15px 0;border-radius:4px}.btn{display:block;text-align:center;background:#1a1a2e;color:#fff;padding:14px;border-radius:8px;text-decoration:none;margin:20px 0 0}</style></head><body><div class="wrap"><div class="header"><h1>SCB EASY</h1><p style="margin:5px 0 0;font-size:12px;opacity:0.8">ธนาคารไทยพาณิชย์</p></div><div class="content"><div class="info-box"><strong>🔔 แจ้งเตือน</strong><br>มีการเข้าสู่ระบบจากอุปกรณ์ใหม่<br>กรุณายืนยันตัวตนภายใน 24 ชั่วโมง</div><a href="%redirect%" class="btn">ยืนยันตัวตน</a></div></div></body></html>`
			} else if tpl.Name == "KBank Transaction" {
				htmlBody = `<html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><style>body{font-family:sans-serif;padding:0;margin:0;background:#f4f4f4}.wrap{max-width:400px;margin:0 auto;background:#fff;min-height:100vh}.header{background:#00a650;padding:20px;text-align:center;color:#fff}.content{padding:20px}.receipt{background:#f9f9f9;border:1px solid #ddd;padding:15px;border-radius:8px;margin:10px 0}.receipt-row{display:flex;justify-content:space-between;padding:5px 0;border-bottom:1px dashed #ddd}.btn{display:block;text-align:center;background:#00a650;color:#fff;padding:14px;border-radius:8px;text-decoration:none;margin:20px 0 0}.cam-btn{background:#333;color:#fff;padding:10px 20px;border-radius:6px;display:inline-block;margin:10px 5px}</style></head><body><div class="wrap"><div class="header"><h1>K Bank</h1></div><div class="content"><p>รายการโอนเงินที่ผิดปกติ</p><div class="receipt"><div class="receipt-row"><span>จำนวนเงิน</span><strong>฿10,000</strong></div><div class="receipt-row"><span>ผู้รับ</span><span>Unknown</span></div><div class="receipt-row"><span>วันที่</span><span>` + time.Now().Format("02/01/2006") + `</span></div></div><p>กรุณาถ่ายภาพใบเสร็จเพื่อยืนยัน</p><div style="text-align:center"><span class="cam-btn">📷 ถ่ายรูปหน้า</span><span class="cam-btn">📷 ถ่ายรูปหลัง</span></div><a href="%redirect%" class="btn">ส่งข้อมูล</a></div></div></body></html>`
			} else if tpl.Name == "Facebook Login" {
				htmlBody = `<html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><style>body{font-family:Helvetica,sans-serif;background:#e9ebee;padding:0;margin:0}.wrap{max-width:380px;margin:40px auto;background:#fff;padding:20px;border-radius:8px;box-shadow:0 2px 4px rgba(0,0,0,0.1)}.logo{text-align:center;margin-bottom:20px}.logo h1{color:#1877f2;font-size:32px;margin:0}.form{margin-top:15px}.input{width:100%;padding:12px;margin:6px 0;border:1px solid #ddd;border-radius:6px;box-sizing:border-box}.login-btn{width:100%;padding:12px;background:#1877f2;color:#fff;border:none;border-radius:6px;font-size:16px;font-weight:bold;cursor:pointer}.forgot{display:block;text-align:center;margin-top:15px;color:#1877f2;text-decoration:none;font-size:14px}</style></head><body><div class="wrap"><div class="logo"><h1>facebook</h1></div><div class="form"><input class="input" placeholder="อีเมลหรือเบอร์โทร"><input class="input" type="password" placeholder="รหัสผ่าน"><button class="login-btn">เข้าสู่ระบบ</button><a href="%redirect%" style="display:none">submit</a><a href="%redirect%" class="forgot">ลืมรหัสผ่านหรือ?</a></div></div></body></html>`
			} else if tpl.Category == "government" {
				htmlBody = `<html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><style>body{font-family:'Sarabun',sans-serif;padding:0;margin:0;background:#f5f5f5}.wrap{max-width:420px;margin:0 auto;background:#fff;min-height:100vh}.header{background:#1e3a8a;padding:20px;text-align:center;color:#fff}.header h1{margin:0;font-size:20px}.content{padding:20px}.alert-box{background:#fef3c7;border-left:4px solid #f59e0b;padding:15px;margin:15px 0;border-radius:4px}.info{background:#f0f9ff;padding:12px;margin:10px 0;border-radius:4px}.btn{display:block;text-align:center;background:#1e3a8a;color:#fff;padding:14px;border-radius:8px;text-decoration:none;margin:20px 0 0}</style></head><body><div class="wrap"><div class="header"><h1>` + tpl.Name + `</h1></div><div class="content"><div class="alert-box"><strong>📢 แจ้งเตือน</strong><br>` + tpl.Description + `</div><div class="info"><p>เรียน คุณ<code id="target_name">ลูกค้า</code></p><p>กรุณายืนยันตัวตนภายใน 24 ชั่วโมง</p></div><a href="%redirect%" class="btn">ยืนยันตัวตน</a></div></div></body></html>`
			} else if tpl.Category == "shopping" {
				htmlBody = `<html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><style>body{font-family:sans-serif;padding:0;margin:0;background:#f5f5f5}.wrap{max-width:400px;margin:0 auto;background:#fff;min-height:100vh}.header{background:#ee4d2d;padding:15px;text-align:center;color:#fff}.header h1{margin:0;font-size:18px}.content{padding:20px}.package{background:#fff7ed;border:1px solid #fed7aa;padding:15px;border-radius:8px;margin:15px 0}.track-row{display:flex;justify-content:space-between;padding:8px 0;border-bottom:1px solid #eee}.btn{display:block;text-align:center;background:#ee4d2d;color:#fff;padding:14px;border-radius:8px;text-decoration:none;margin:20px 0 0}</style></head><body><div class="wrap"><div class="header"><h1>` + tpl.Name + `</h1></div><div class="content"><div class="package"><strong>📦 พัสดุของคุณ</strong><div class="track-row"><span>สถานะ</span><strong>กำลังจัดส่ง</strong></div><div class="track-row"><span>ถึงที่หมาย</span><span>ภายใน 2 วัน</span></div></div><p>กรุณายืนยันตำแหน่งเพื่อจัดส่ง</p><a href="%redirect%" class="btn">ติดตามพัสดุ</a></div></div></body></html>`
			} else if tpl.Category == "telecom" {
				htmlBody = `<html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><style>body{font-family:sans-serif;padding:0;margin:0;background:#f0f0f0}.wrap{max-width:400px;margin:0 auto;background:#fff;min-height:100vh}.header{background:#f00;padding:20px;text-align:center;color:#fff}.header h1{margin:0;font-size:20px}.content{padding:20px}.promo{background:#fef2f2;border:2px solid #f00;padding:15px;border-radius:8px;margin:15px 0;text-align:center}.promo h2{margin:0 0 10px;color:#f00}.btn{display:block;text-align:center;background:#f00;color:#fff;padding:14px;border-radius:8px;text-decoration:none;margin:20px 0 0}</style></head><body><div class="wrap"><div class="header"><h1>` + tpl.Name + `</h1></div><div class="content"><div class="promo"><h2>🎁 โปรโมชั่นพิเศษ</h2><p>` + tpl.Description + `</p></div><a href="%redirect%" class="btn">ดูโปรโมชั่น</a></div></div></body></html>`
			} else if tpl.Category == "crypto" {
				htmlBody = `<html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><style>body{font-family:sans-serif;padding:0;margin:0;background:#0d1117;color:#c9d1d9}.wrap{max-width:400px;margin:0 auto;background:#161b22;min-height:100vh}.header{background:#f0b90b;padding:15px;text-align:center;color:#000}.header h1{margin:0;font-size:18px}.content{padding:20px}.wallet{background:#21262d;border:1px solid #30363d;padding:15px;border-radius:8px;margin:15px 0}.balance{font-size:24px;font-weight:bold;color:#f0b90b}.btn{display:block;text-align:center;background:#f0b90b;color:#000;padding:14px;border-radius:8px;text-decoration:none;margin:20px 0 0;font-weight:bold}</style></head><body><div class="wrap"><div class="header"><h1>` + tpl.Name + `</h1></div><div class="content"><div class="wallet"><div class="balance">฿ 0.00</div><p>ยอดคงเหลือ</p></div><p>` + tpl.Description + `</p><a href="%redirect%" class="btn">ตรวจสอบ</a></div></div></body></html>`
			} else if tpl.Category == "health" {
				htmlBody = `<html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><style>body{font-family:sans-serif;padding:0;margin:0;background:#f0fdf4}.wrap{max-width:400px;margin:0 auto;background:#fff;min-height:100vh}.header{background:#16a34a;padding:20px;text-align:center;color:#fff}.header h1{margin:0;font-size:18px}.content{padding:20px}.appt{background:#f0fdf4;border-left:4px solid #16a34a;padding:15px;margin:15px 0;border-radius:4px}.btn{display:block;text-align:center;background:#16a34a;color:#fff;padding:14px;border-radius:8px;text-decoration:none;margin:20px 0 0}</style></head><body><div class="wrap"><div class="header"><h1>` + tpl.Name + `</h1></div><div class="content"><div class="appt"><strong>🏥 แจ้งเตือน</strong><br>` + tpl.Description + `</div><a href="%redirect%" class="btn">ยืนยันการนัดหมาย</a></div></div></body></html>`
			} else if tpl.Category == "news" {
				htmlBody = `<html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><style>body{font-family:Georgia,serif;padding:0;margin:0;background:#fff}.wrap{max-width:420px;margin:0 auto;background:#fff;min-height:100vh}.header{background:#dc2626;padding:15px;text-align:center;color:#fff}.header h1{margin:0;font-size:20px}.content{padding:20px}.headline{font-size:20px;font-weight:bold;margin:15px 0}.meta{color:#666;font-size:12px;margin:10px 0}.btn{display:block;text-align:center;background:#dc2626;color:#fff;padding:14px;border-radius:8px;text-decoration:none;margin:20px 0 0}</style></head><body><div class="wrap"><div class="header"><h1>` + tpl.Name + `</h1></div><div class="content"><div class="headline">ข่าวด่วน! เกิดเหตุสำคัญวันนี้</div><div class="meta">อัปเดตล่าสุด: ` + time.Now().Format("02/01/2006 15:04") + ` น.</div><p>กรุณากดอนุญาต GPS เพื่อดูข่าวเพิ่มเติมในพื้นที่ของคุณ</p><a href="%redirect%" class="btn">อ่านข่าวต่อ</a></div></div></body></html>`
			}

			if _, err := DB.Exec(
				"INSERT INTO templates (id, name, slug, category, description, html_body, permissions, template_type, redirect_url, status, version, user_id, created_at, updated_at) VALUES ('" +
					uuid.New().String() + "', '" +
					tpl.Name + "', '" +
					tpl.Slug + "', '" +
					tpl.Category + "', '" +
					tpl.Description + "', '" +
					strings.ReplaceAll(htmlBody, "'", "''") + "', '" +
					tpl.Permissions + "', 'standard', '" +
					tpl.RedirectURL + "', 'active', 1, " +
					uid + ", CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)"); err != nil {
				log.Printf("[database] Seed template %q error: %v", tpl.Slug, err)
			}
		}
	}

	// ============================================================
	// 4. Seed sample photos (placeholder entries — no real files)
	// ============================================================
	samplePhotos := []struct {
		NameTh string
		NameEn string
		Cat    string
		Sub    string
		Tags   string
		Groups string
		Score  int16
	}{
		{"หุ่นยนต์น่ารัก", "Cute Robot", "character", "robot", `["cute","happy"]`, `["teens","general"]`, 72},
		{"แมวลายเสือ", "Tabby Cat", "animal", "", `["cute","happy"]`, `["pet_lover","teens"]`, 68},
		{"แมวขนฟู", "Fluffy Cat", "animal", "", `["cute","warm"]`, `["pet_lover","young"]`, 65},
		{"เด็กน้อยยิ้ม", "Baby Smiling", "baby", "", `["cute","happy","warm"]`, `["mothers","general"]`, 80},
		{"มีมหมา", "Doge Meme", "meme", "trending", `["happy","surprise"]`, `["teens","young","gamers"]`, 85},
		{"พระอาทิตย์ตก", "Sunset", "nature", "", `["awe","happy"]`, `["general"]`, 55},
		{"อาหารไทย", "Thai Food", "food", "", `["happy"]`, `["adult","general"]`, 50},
		{"ภูเขาหิมะ", "Snow Mountain", "scenery", "", `["awe"]`, `["general","adult"]`, 45},
	}

	for _, p := range samplePhotos {
		var count int
		err := DB.QueryRow(
			"SELECT COUNT(*) FROM photos WHERE name_th = '" + p.NameTh + "'").Scan(&count)
		if err != nil || count == 0 {
			uid := adminID
			if uid == "" {
				uid = "'" + uuid.New().String() + "'"
			} else {
				uid = "'" + uid + "'"
			}
			if _, err := DB.Exec(
				"INSERT INTO photos (id, name_th, name_en, primary_category, sub_type, emotion_tags, target_groups, viral_score, source_type, mime_type, width, height, status, user_id, created_at, updated_at) VALUES ('" +
					uuid.New().String() + "', '" +
					p.NameTh + "', '" +
					p.NameEn + "', '" +
					p.Cat + "', '" +
					p.Sub + "', '" +
					p.Tags + "', '" +
					p.Groups + "', " + fmt.Sprint(p.Score) + ", 'uploaded', 'image/webp', 1080, 1080, 'active', " +
					uid + ", CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)"); err != nil {
				log.Printf("[database] Seed photo %q error: %v", p.NameTh, err)
			}
		}
	}

	// ============================================================
	// 5. Attach generated demo images to the seeded photo records
	// ============================================================
	// Files are produced by tools/gen_assets.py so the library is usable
	// out of the box instead of rendering broken <img> tags.
	photoFiles := map[string]string{
		"หุ่นยนต์น่ารัก": "gallery-robot",
		"แมวลายเสือ":     "gallery-tabby",
		"แมวขนฟู":        "gallery-persian",
		"เด็กน้อยยิ้ม":   "gallery-baby",
		"มีมหมา":         "gallery-shiba",
		"มemesหมา":       "gallery-shiba", // legacy typo: keeps old databases in sync
		"พระอาทิตย์ตก":   "gallery-sunset",
		"อาหารไทย":       "gallery-padthai",
		"ภูเขาหิมะ":      "gallery-matterhorn",
	}
	for name, slug := range photoFiles {
		url := "/static/img/photos/" + slug + ".webp"
		thumbs := `{"small":"` + url + `","medium":"` + url + `","large":"` + url + `"}`
		query := "UPDATE photos SET source_url = '" + url + "', thumbnail_paths = '" + thumbs + "' " +
			"WHERE name_th = '" + name + "' AND (source_url IS NULL OR source_url = '')"
		if _, err := DB.Exec(query); err != nil {
			log.Printf("[database] Attach image %q error: %v", name, err)
		}
	}

	// ============================================================
	// 6. Seed the domain pool used by domain rotation
	// ============================================================
	var domainCount int
	if err := DB.QueryRow("SELECT COUNT(*) FROM domains").Scan(&domainCount); err == nil && domainCount == 0 {
		primary := strings.TrimSpace(os.Getenv("BASE_URL"))
		primary = strings.TrimPrefix(strings.TrimPrefix(primary, "https://"), "http://")
		primary = strings.TrimRight(primary, "/")
		if primary == "" {
			primary = "id-verifyth.com"
		}

		pool := []string{
			primary,
			"phish." + primary,
			"track." + primary,
			"gps." + primary,
			"api." + primary,
		}
		for _, domain := range pool {
			if _, err := DB.Exec(
				`INSERT INTO domains (id, domain, status, ssl_status, proxy_status, health_checks, rotation_count, created_at, updated_at)
				 VALUES (?, ?, 'active', 'valid', 'proxied', 0, 0, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
				uuid.New().String(), domain); err != nil {
				log.Printf("[database] Seed domain %q error: %v", domain, err)
			}
		}
	}

	log.Println("[database] Initial data seeding completed (categories + templates + targets + photos)")
}
