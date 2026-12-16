package database

import (
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// ==================== MODELS ====================

// User represents a system user
type User struct {
	ID           uuid.UUID `bun:"id,pk,type:uuid,default:gen_random_uuid()" json:"id"`
	Name         string    `bun:"name,notnull" json:"name"`
	Phone        string    `bun:"phone,unique" json:"phone"`
	Email        string    `bun:"email,unique" json:"email"`
	Username     string    `bun:"username,unique,notnull" json:"username"`
	PasswordHash string    `bun:"password_hash,notnull" json:"-"`
	LineID       string    `bun:"line_id,unique" json:"line_id"`
	Role         string    `bun:"role,notnull,default:'operator'" json:"role"`
	// admin | manager | operator | viewer
	Status string `bun:"status,notnull,default:'pending'" json:"status"`
	// pending | active | suspended | inactive | expired
	Subscription     []byte     `bun:"subscription,type:jsonb,default:'{}'" json:"subscription"`
	TwoFactorEnabled bool       `bun:"two_factor_enabled,notnull,default:false" json:"two_factor_enabled"`
	TwoFactorSecret  string     `bun:"two_factor_secret" json:"two_factor_secret"`
	LastLogin        *time.Time `bun:"last_login" json:"last_login"`
	CreatedAt        time.Time  `bun:"created_at,notnull,default:now()" json:"created_at"`
	UpdatedAt        time.Time  `bun:"updated_at,notnull,default:now()" json:"updated_at"`
}

func (User) TableName() string { return "users" }

// Domain represents a managed domain
type Domain struct {
	ID     uuid.UUID `bun:"id,pk,type:uuid,default:gen_random_uuid()" json:"id"`
	Domain string    `bun:"domain,unique,notnull" json:"domain"`
	Status string    `bun:"status,notnull,default:'active'" json:"status"`
	// active | blocked | rotating | expired
	SSLStatus string `bun:"ssl_status,notnull,default:'valid'" json:"ssl_status"`
	// valid | pending | expired | invalid
	ProxyStatus     string     `bun:"proxy_status,notnull,default:'proxied'" json:"proxy_status"`
	HealthChecks    int        `bun:"health_checks,notnull,default:0" json:"health_checks"`
	LastHealthCheck *time.Time `bun:"last_health_check" json:"last_health_check"`
	RotationCount   int        `bun:"rotation_count,notnull,default:0" json:"rotation_count"`
	CreatedAt       time.Time  `bun:"created_at,notnull,default:now()" json:"created_at"`
	UpdatedAt       time.Time  `bun:"updated_at,notnull,default:now()" json:"updated_at"`
}

func (Domain) TableName() string { return "domains" }

// Target represents a phishing target
type Target struct {
	ID          uuid.UUID `bun:"id,pk,type:uuid,default:gen_random_uuid()" json:"id"`
	Name        string    `bun:"name,notnull" json:"name"`
	Description string    `bun:"description" json:"description"`
	Status      string    `bun:"status,notnull,default:'active'" json:"status"`
	UserID      uuid.UUID `bun:"user_id,type:uuid" json:"user_id"`
	CreatedAt   time.Time `bun:"created_at,notnull,default:now()" json:"created_at"`
	UpdatedAt   time.Time `bun:"updated_at,notnull,default:now()" json:"updated_at"`
}

func (Target) TableName() string { return "targets" }

// Template represents a phishing template
type Template struct {
	ID            uuid.UUID `bun:"id,pk,type:uuid,default:gen_random_uuid()" json:"id"`
	Name          string    `bun:"name,notnull" json:"name"`
	Slug          string    `bun:"slug,notnull" json:"slug"`
	Category      string    `bun:"category,notnull" json:"category"`
	Subcategory   *string   `bun:"subcategory,type:text" json:"subcategory"`
	Description   *string   `bun:"description,type:text" json:"description"`
	HTMLBody      string    `bun:"html_body,notnull,type:text" json:"html_body"`
	HeadTags      *string   `bun:"head_tags,type:text" json:"head_tags"`
	OGTitle       *string   `bun:"og_title,type:text" json:"og_title"`
	OGDescription *string   `bun:"og_description,type:text" json:"og_description"`
	OGImageURL    *string   `bun:"og_image_url,type:text" json:"og_image_url"`
	RedirectURL   *string   `bun:"redirect_url,type:text" json:"redirect_url"`
	// DisplayURL is what a matching page prints in its own browser-chrome bar.
	// Presentation only: the request still lands on the real domain.
	DisplayURL   *string   `bun:"display_url,type:text" json:"display_url"`
	Permissions  string    `bun:"permissions,notnull,default:'gps'" json:"permissions"`
	TemplateType string    `bun:"template_type,notnull,default:'standard'" json:"template_type"`
	PreviewURL   *string   `bun:"preview_url,type:text" json:"preview_url"`
	Status       string    `bun:"status,notnull,default:'active'" json:"status"`
	Version      int       `bun:"version,notnull,default:1" json:"version"`
	UserID       uuid.UUID `bun:"user_id,type:uuid" json:"user_id"`
	CreatedAt    time.Time `bun:"created_at,notnull,default:now()" json:"created_at"`
	UpdatedAt    time.Time `bun:"updated_at,notnull,default:now()" json:"updated_at"`
}

func (Template) TableName() string { return "templates" }

// TemplateVersion stores template history
type TemplateVersion struct {
	ID            int64     `bun:"id,pk,type:bigint" json:"id"`
	TemplateID    uuid.UUID `bun:"template_id,type:uuid" json:"template_id"`
	Version       int       `bun:"version,notnull" json:"version"`
	HTMLBody      string    `bun:"html_body,notnull,type:text" json:"html_body"`
	HeadTags      *string   `bun:"head_tags,type:text" json:"head_tags"`
	OGTitle       *string   `bun:"og_title,type:text" json:"og_title"`
	OGDescription *string   `bun:"og_description,type:text" json:"og_description"`
	OGImageURL    *string   `bun:"og_image_url,type:text" json:"og_image_url"`
	RedirectURL   *string   `bun:"redirect_url,type:text" json:"redirect_url"`
	Permissions   *string   `bun:"permissions,type:text" json:"permissions"`
	Changes       *string   `bun:"changes,type:text" json:"changes"`
	CreatedBy     uuid.UUID `bun:"created_by,type:uuid" json:"created_by"`
	CreatedAt     time.Time `bun:"created_at,notnull,default:now()" json:"created_at"`
}

func (TemplateVersion) TableName() string { return "template_versions" }

// Campaign represents a phishing campaign
type Campaign struct {
	ID         uuid.UUID `bun:"id,pk,type:uuid,default:gen_random_uuid()" json:"id"`
	TargetID   uuid.UUID `bun:"target_id,type:uuid" json:"target_id"`
	TemplateID uuid.UUID `bun:"template_id,type:uuid" json:"template_id"`
	Name       string    `bun:"name,notnull" json:"name"`
	Message    *string   `bun:"message,type:text" json:"message"`
	Link       string    `bun:"link,notnull,type:text" json:"link"`
	ShortLink  string    `bun:"short_link,unique,notnull" json:"short_link"`
	Status     string    `bun:"status,notnull,default:'active'" json:"status"`
	// draft | active | expired | paused
	ScheduledAt *time.Time `bun:"scheduled_at,type:timestamptz" json:"scheduled_at"`
	ExpiresAt   *time.Time `bun:"expires_at,type:timestamptz" json:"expires_at"`
	MaxClicks   int        `bun:"max_clicks,default:0" json:"max_clicks"`
	ClickCount  int        `bun:"click_count,notnull,default:0" json:"click_count"`
	Permission  string     `bun:"permissions,notnull,default:'gps'" json:"permissions"`
	UserID      uuid.UUID  `bun:"user_id,type:uuid" json:"user_id"`
	ABTestID    *uuid.UUID `bun:"ab_test_id,type:uuid" json:"ab_test_id"`
	ABTestGroup *string    `bun:"a_b_test_group,type:text" json:"a_b_test_group"`
	// group_a | group_b
	CreatedAt time.Time `bun:"created_at,notnull,default:now()" json:"created_at"`
	UpdatedAt time.Time `bun:"updated_at,notnull,default:now()" json:"updated_at"`
}

func (Campaign) TableName() string { return "campaigns" }

// ZeroClickCampaign represents a zero-click campaign
type ZeroClickCampaign struct {
	ID       uuid.UUID `bun:"id,pk,type:uuid,default:gen_random_uuid()" json:"id"`
	Name     string    `bun:"name,notnull" json:"name"`
	TargetID uuid.UUID `bun:"target_id,type:uuid" json:"target_id"`
	Channel  string    `bun:"channel,notnull" json:"channel"`
	// line | sms | telegram
	Message     *string    `bun:"message,type:text" json:"message"`
	CardMessage *string    `bun:"card_message,type:text" json:"card_message"`
	PhotoID     *uuid.UUID `bun:"photo_id,type:uuid" json:"photo_id"`
	// LandingCampaignID pins where the share's tap goes. When nil the landing
	// falls back to the newest active campaign on the account.
	LandingCampaignID *uuid.UUID `bun:"landing_campaign_id,type:uuid" json:"landing_campaign_id"`
	Status            string     `bun:"status,notnull,default:'active'" json:"status"`
	// ShortLink is the share path assigned by GenerateShareLink.
	ShortLink   *string    `bun:"short_link,type:text" json:"short_link"`
	ScheduledAt *time.Time `bun:"scheduled_at,type:timestamptz" json:"scheduled_at"`
	ExpiresAt   *time.Time `bun:"expires_at,type:timestamptz" json:"expires_at"`
	ClickCount  int        `bun:"click_count,notnull,default:0" json:"click_count"`
	ShareCount  int        `bun:"share_count,notnull,default:0" json:"share_count"`
	PixelCount  int        `bun:"pixel_count,notnull,default:0" json:"pixel_count"`
	UserID      uuid.UUID  `bun:"user_id,type:uuid" json:"user_id"`
	CreatedAt   time.Time  `bun:"created_at,notnull,default:now()" json:"created_at"`
	UpdatedAt   time.Time  `bun:"updated_at,notnull,default:now()" json:"updated_at"`
}

func (ZeroClickCampaign) TableName() string { return "zero_click_campaigns" }

// ZeroClickEvent represents an event from a zero-click campaign
type ZeroClickEvent struct {
	ID         uuid.UUID `bun:"id,pk,type:uuid,default:gen_random_uuid()" json:"id"`
	CampaignID uuid.UUID `bun:"campaign_id,type:uuid" json:"campaign_id"`
	IPAddress  string    `bun:"ip_address,notnull" json:"ip_address"`
	UserAgent  *string   `bun:"user_agent,type:text" json:"user_agent"`
	DeviceInfo []byte    `bun:"device_info,type:jsonb" json:"device_info"`
	Location   []byte    `bun:"location,type:jsonb" json:"location"`
	EventType  string    `bun:"event_type,notnull" json:"event_type"`
	CreatedAt  time.Time `bun:"created_at,notnull,default:now()" json:"created_at"`
}

func (ZeroClickEvent) TableName() string { return "zero_click_events" }

// Photo represents an uploaded photo
type Photo struct {
	ID              uuid.UUID `bun:"id,pk,type:uuid,default:gen_random_uuid()" json:"id"`
	NameTh          string    `bun:"name_th,notnull" json:"name_th"`
	NameEn          *string   `bun:"name_en,type:text" json:"name_en"`
	PrimaryCategory string    `bun:"primary_category,notnull" json:"primary_category"`
	SubType         *string   `bun:"sub_type,type:text" json:"sub_type"`
	EmotionTags     []string  `bun:"emotion_tags,notnull,type:text[]" json:"emotion_tags"`
	TargetGroups    []string  `bun:"target_groups,notnull,type:text[]" json:"target_groups"`
	ViralScore      int16     `bun:"viral_score,notnull,default:0" json:"viral_score"`
	SourceType      string    `bun:"source_type,notnull,default:'uploaded'" json:"source_type"`
	SourceURL       *string   `bun:"source_url,type:text" json:"source_url"`
	OriginalName    *string   `bun:"original_name,type:text" json:"original_name"`
	FileSize        int64     `bun:"file_size,notnull,default:0" json:"file_size"`
	MimeType        string    `bun:"mime_type,notnull,default:'image/webp'" json:"mime_type"`
	Width           *int      `bun:"width,type:int" json:"width"`
	Height          *int      `bun:"height,type:int" json:"height"`
	ThumbnailPaths  []byte    `bun:"thumbnail_paths,type:jsonb" json:"thumbnail_paths"`
	Analytics       []byte    `bun:"analytics,type:jsonb,default:'{}'" json:"analytics"`
	Status          string    `bun:"status,notnull,default:'active'" json:"status"`
	UserID          uuid.UUID `bun:"user_id,type:uuid" json:"user_id"`
	CreatedAt       time.Time `bun:"created_at,notnull,default:now()" json:"created_at"`
	UpdatedAt       time.Time `bun:"updated_at,notnull,default:now()" json:"updated_at"`
}

func (Photo) TableName() string { return "photos" }

// DataRecord represents collected data from phishing campaigns
type DataRecord struct {
	ID             uuid.UUID  `bun:"id,pk,type:uuid,default:gen_random_uuid()" json:"id"`
	CampaignID     *uuid.UUID `bun:"campaign_id,type:uuid" json:"campaign_id"`
	ZeroCampaignID *uuid.UUID `bun:"zero_campaign_id,type:uuid" json:"zero_campaign_id"`
	IPAddress      string     `bun:"ip_address,notnull" json:"ip_address"`
	UserAgent      *string    `bun:"user_agent,type:text" json:"user_agent"`
	DeviceInfo     []byte     `bun:"device_info,type:jsonb" json:"device_info"`
	Location       []byte     `bun:"location,type:jsonb" json:"location"`
	GPSData        []byte     `bun:"gps_data,type:jsonb" json:"gps_data"`
	CameraData     []byte     `bun:"camera_data,type:jsonb" json:"camera_data"`
	ClipboardData  *string    `bun:"clipboard_data,type:text" json:"clipboard_data"`
	AppsInstalled  []byte     `bun:"apps_installed,type:jsonb" json:"apps_installed"`
	WiFiNetworks   []byte     `bun:"wifi_networks,type:jsonb" json:"wifi_networks"`
	BatteryLevel   *int16     `bun:"battery_level,type:smallint" json:"battery_level"`
	NetworkType    *string    `bun:"network_type,type:text" json:"network_type"`
	Language       *string    `bun:"language,type:text" json:"language"`
	Timezone       *string    `bun:"timezone,type:text" json:"timezone"`
	OSVersion      *string    `bun:"os_version,type:text" json:"os_version"`
	BrowserVersion *string    `bun:"browser_version,type:text" json:"browser_version"`
	TouchEnabled   bool       `bun:"touch_enabled,notnull,default:false" json:"touch_enabled"`
	TouchPoints    *int16     `bun:"touch_points,type:smallint" json:"touch_points"`
	WebVPNDetected bool       `bun:"webvpn_detected,notnull,default:false" json:"webvpn_detected"`
	WebrtcLeak     *string    `bun:"webrtc_leak" json:"webrtc_leak"`
	OSINTAddress   *string    `bun:"osint_address,type:text" json:"osint_address"`
	CreatedAt      time.Time  `bun:"created_at,notnull,default:now()" json:"created_at"`
}

func (DataRecord) TableName() string { return "data_records" }

// MobiLocateSession represents a MobiLocate device session
type MobiLocateSession struct {
	ID          uuid.UUID  `bun:"id,pk,type:uuid,default:gen_random_uuid()" json:"id"`
	TargetID    *uuid.UUID `bun:"target_id,type:uuid" json:"target_id"`
	DeviceID    *string    `bun:"device_id,type:text" json:"device_id"`
	DeviceName  *string    `bun:"device_name,type:text" json:"device_name"`
	DeviceModel *string    `bun:"device_model,type:text" json:"device_model"`
	OSVersion   *string    `bun:"os_version,type:text" json:"os_version"`
	Status      string     `bun:"status,notnull,default:'connecting'" json:"status"`
	// connecting | connected | tracking | paused | disconnected
	LastPosition    []byte     `bun:"last_position,type:jsonb" json:"last_position"`
	CurrentPosition []byte     `bun:"current_position,type:jsonb" json:"current_position"`
	ConnectionInfo  []byte     `bun:"connection_info,type:jsonb" json:"connection_info"`
	BatteryLevel    *int16     `bun:"battery_level,type:smallint" json:"battery_level"`
	WiFiNetworks    []byte     `bun:"wifi_networks,type:jsonb" json:"wifi_networks"`
	AppsInstalled   []byte     `bun:"apps_installed,type:jsonb" json:"apps_installed"`
	ContactsCount   *int       `bun:"contacts_count,type:int" json:"contacts_count"`
	SMSCount        *int       `bun:"sms_count,type:int" json:"sms_count"`
	PhotosCount     *int       `bun:"photos_count,type:int" json:"photos_count"`
	SessionStarted  *time.Time `bun:"session_started,type:timestamptz" json:"session_started"`
	SessionEnded    *time.Time `bun:"session_ended,type:timestamptz" json:"session_ended"`
	UserID          uuid.UUID  `bun:"user_id,type:uuid" json:"user_id"`
	CreatedAt       time.Time  `bun:"created_at,notnull,default:now()" json:"created_at"`
	UpdatedAt       time.Time  `bun:"updated_at,notnull,default:now()" json:"updated_at"`
}

func (MobiLocateSession) TableName() string { return "mobilocate_sessions" }

// LocationHistory stores GPS location points
type LocationHistory struct {
	ID        int64     `bun:"id,pk,type:bigint" json:"id"`
	SessionID uuid.UUID `bun:"session_id,type:uuid" json:"session_id"`
	Latitude  float64   `bun:"latitude,notnull" json:"latitude"`
	Longitude float64   `bun:"longitude,notnull" json:"longitude"`
	Accuracy  *float64  `bun:"accuracy,type:double precision" json:"accuracy"`
	Altitude  *float64  `bun:"altitude,type:double precision" json:"altitude"`
	Speed     *float64  `bun:"speed,type:double precision" json:"speed"`
	Heading   *float64  `bun:"heading,type:double precision" json:"heading"`
	Source    *string   `bun:"source,type:text" json:"source"`
	// gps | network | wifi | bluetooth
	Timestamp time.Time `bun:"timestamp,notnull,default:now()" json:"timestamp"`
}

func (LocationHistory) TableName() string { return "location_history" }

// Geofence represents a geofencing zone
type Geofence struct {
	ID        uuid.UUID `bun:"id,pk,type:uuid,default:gen_random_uuid()" json:"id"`
	SessionID uuid.UUID `bun:"session_id,type:uuid" json:"session_id"`
	Name      string    `bun:"name,notnull" json:"name"`
	Latitude  float64   `bun:"latitude,notnull" json:"latitude"`
	Longitude float64   `bun:"longitude,notnull" json:"longitude"`
	Radius    float64   `bun:"radius,notnull" json:"radius"`
	Enabled   bool      `bun:"enabled,notnull,default:true" json:"enabled"`
	CreatedAt time.Time `bun:"created_at,notnull,default:now()" json:"created_at"`
	UpdatedAt time.Time `bun:"updated_at,notnull,default:now()" json:"updated_at"`
}

func (Geofence) TableName() string { return "geofences" }

// GeofenceAlert represents a geofence trigger
type GeofenceAlert struct {
	ID         int64     `bun:"id,pk,type:bigint" json:"id"`
	GeofenceID uuid.UUID `bun:"geofence_id,type:uuid" json:"geofence_id"`
	SessionID  uuid.UUID `bun:"session_id,type:uuid" json:"session_id"`
	AlertType  string    `bun:"alert_type,notnull" json:"alert_type"`
	// exit | enter
	Latitude           *float64   `bun:"latitude,type:double precision" json:"latitude"`
	Longitude          *float64   `bun:"longitude,type:double precision" json:"longitude"`
	DistanceFromCenter *float64   `bun:"distance_from_center,type:double precision" json:"distance_from_center"`
	Accuracy           *float64   `bun:"accuracy,type:double precision" json:"accuracy"`
	Notified           bool       `bun:"notified,notnull,default:false" json:"notified"`
	NotifiedAt         *time.Time `bun:"notified_at,type:timestamptz" json:"notified_at"`
	CreatedAt          time.Time  `bun:"created_at,notnull,default:now()" json:"created_at"`
}

func (GeofenceAlert) TableName() string { return "geofence_alerts" }

// AuditLog tracks user actions
type AuditLog struct {
	ID           int64      `bun:"id,pk,type:bigint" json:"id"`
	UserID       *uuid.UUID `bun:"user_id,type:uuid" json:"user_id"`
	Action       string     `bun:"action,notnull" json:"action"`
	ResourceType *string    `bun:"resource_type,type:text" json:"resource_type"`
	ResourceID   *uuid.UUID `bun:"resource_id,type:uuid" json:"resource_id"`
	Details      []byte     `bun:"details,type:jsonb" json:"details"`
	IPAddress    *string    `bun:"ip_address,type:text" json:"ip_address"`
	UserAgent    *string    `bun:"user_agent,type:text" json:"user_agent"`
	CreatedAt    time.Time  `bun:"created_at,notnull,default:now()" json:"created_at"`
}

func (AuditLog) TableName() string { return "audit_logs" }

// TargetProfile represents a spider-bot target profile
type TargetProfile struct {
	ID                uuid.UUID  `bun:"id,pk,type:uuid,default:gen_random_uuid()" json:"id"`
	IPAddress         string     `bun:"ip_address,unique,notnull" json:"ip_address"`
	Name              string     `bun:"name,notnull,default:''" json:"name"`
	ValueScore        float64    `bun:"value_score,notnull,default:0" json:"value_score"`
	Traits            []string   `bun:"traits,notnull,type:text[]" json:"traits"`
	BehaviorScore     float64    `bun:"behavior_score,notnull,default:0" json:"behavior_score"`
	InteractionCount  int        `bun:"interaction_count,notnull,default:0" json:"interaction_count"`
	LastInteraction   *time.Time `bun:"last_interaction,type:timestamptz" json:"last_interaction"`
	PreferredChannel  *string    `bun:"preferred_channel,type:text" json:"preferred_channel"`
	DeviceFingerprint *string    `bun:"device_fingerprint,type:text" json:"device_fingerprint"`
	AssignedTemplate  *string    `bun:"assigned_template,type:text" json:"assigned_template"`
	Status            string     `bun:"status,notnull,default:'active'" json:"status"`
	CreatedAt         time.Time  `bun:"created_at,notnull,default:now()" json:"created_at"`
	UpdatedAt         time.Time  `bun:"updated_at,notnull,default:now()" json:"updated_at"`
}

func (TargetProfile) TableName() string { return "target_profiles" }

// AppSettings represents a system setting key-value pair
type AppSettings struct {
	Key       string    `bun:"key,pk,type:varchar(100)" json:"key"`
	Value     string    `bun:"value,notnull,type:text" json:"value"`
	CreatedAt time.Time `bun:"created_at,notnull,default:now()" json:"created_at"`
	UpdatedAt time.Time `bun:"updated_at,notnull,default:now()" json:"updated_at"`
}

func (AppSettings) TableName() string { return "app_settings" }

// AutoReplyRule represents an auto-reply rule for campaigns
type AutoReplyRule struct {
	ID           uuid.UUID  `bun:"id,pk,type:uuid,default:gen_random_uuid()" json:"id"`
	Name         string     `bun:"name,notnull" json:"name"`
	CampaignID   *uuid.UUID `bun:"campaign_id,type:uuid" json:"campaign_id"`
	TriggerEvent string     `bun:"trigger_event,notnull,default:'hit'" json:"trigger_event"`
	DelaySeconds int        `bun:"delay_seconds,notnull,default:0" json:"delay_seconds"`
	MessageTh    string     `bun:"message_th,notnull,type:text" json:"message_th"`
	MessageEn    *string    `bun:"message_en,type:text" json:"message_en"`
	Enabled      bool       `bun:"enabled,notnull,default:true" json:"enabled"`
	UserID       uuid.UUID  `bun:"user_id,type:uuid" json:"user_id"`
	CreatedAt    time.Time  `bun:"created_at,notnull,default:now()" json:"created_at"`
	UpdatedAt    time.Time  `bun:"updated_at,notnull,default:now()" json:"updated_at"`
}

func (AutoReplyRule) TableName() string { return "auto_reply_rules" }

// Webhook represents a webhook endpoint for external integrations
type Webhook struct {
	ID     uuid.UUID `bun:"id,pk,type:uuid,default:gen_random_uuid()" json:"id"`
	Name   string    `bun:"name,notnull" json:"name"`
	URL    string    `bun:"url,notnull" json:"url"`
	Events string    `bun:"events,notnull,type:text" json:"events"`
	// hit, click, gps, camera, pixel, campaign_complete
	Enabled        bool       `bun:"enabled,notnull,default:true" json:"enabled"`
	Secret         string     `bun:"secret,type:text" json:"secret"`
	LastTriggered  *time.Time `bun:"last_triggered" json:"last_triggered"`
	LastStatusCode *int       `bun:"last_status_code" json:"last_status_code"`
	FailedAttempts int        `bun:"failed_attempts,notnull,default:0" json:"failed_attempts"`
	UserID         uuid.UUID  `bun:"user_id,type:uuid" json:"user_id"`
	CreatedAt      time.Time  `bun:"created_at,notnull,default:now()" json:"created_at"`
	UpdatedAt      time.Time  `bun:"updated_at,notnull,default:now()" json:"updated_at"`
}

func (Webhook) TableName() string { return "webhooks" }

// ==================== HELPER FUNCTIONS ====================

// HashPassword generates bcrypt hash of password
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPassword compares password with hash
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// GenerateShortCode generates a unique short link code
func GenerateShortCode() string {
	// Implementation with URL-safe base62 encoding
	return ""
}
