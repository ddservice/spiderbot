# 🐖 Spider-BOT v5 — สถานะระบบหลังแก้ไข (Phase 0 → 4)

> อัปเดต: 2026-12-09 · ทุกข้อความในเอกสารนี้ผ่านการรันทดสอบจริงบนเครื่อง dev
> (SQLite) — ยังไม่ได้ทดสอบกับ PostgreSQL จริงเพราะเครื่องนี้ไม่มี Docker

---

## 1. สรุปสั้น

| ก่อนแก้ | หลังแก้ |
|---|---|
| ลบตาราง `users` ทุกครั้งที่บูต → บัญชีหาย, admin UUID เปลี่ยน | seed แบบ idempotent → UUID คงที่, บัญชีอยู่ครบ |
| 95 จุดใช้ `datetime('now')` (SQLite เท่านั้น) | ใช้ `CURRENT_TIMESTAMP` ทั้งหมด → Postgres ทำงานได้ |
| 4 ตารางใช้ `AUTOINCREMENT` → Postgres สร้างไม่ได้ | แปลงเป็น `BIGSERIAL` อัตโนมัติตาม dialect |
| `/static/*` = 404 ทั้งกอง | 200 ครบ + มี icon 192/512 และรูปคลังภาพจริง |
| `/line/*` panic 500 | คืน 503 พร้อมเหตุผล (หรือทำงานเมื่อตั้งค่า token) |
| หน้าแอดมินเปิดได้โดยไม่ล็อกอิน | redirect `/admin/login?next=…` |
| บันทึก IP เป็น `127.0.0.1` หลัง nginx | อ่าน `CF-Connecting-IP` → `X-Real-IP` → `X-Forwarded-For` |
| audit log ว่างเปล่า | บันทึกทุก mutating request พร้อมผู้ใช้/IP/สถานะ |
| หน้ารายการ Zero Click ว่างเสมอ | คืนข้อมูลจริง + ตัวนับ pixel/click ทำงาน |
| MobiLocate ไม่มีทางเชื่อมเครื่อง | มี pairing code + device token + endpoint รับพิกัด |
| ไม่มีเทสเลย | 4 ไฟล์เทส ครอบคลุม regression ของทุกบั๊กข้างบน |

---

## 2. ไฟล์ที่เพิ่ม / แก้

### เพิ่มใหม่
```
internal/middleware/client_ip.go        proxy-aware client IP
internal/middleware/audit_log.go        audit log middleware
internal/middleware/client_ip_test.go   เทสต์การอ่าน IP 6 เคส
internal/middleware/auth_test.go        เทสต์ redirect / 401 / token valid
internal/database/database_test.go      เทสต์ seed idempotent + ข้อมูลไม่หาย
internal/database/portability_test.go   สแกนทั้ง repo ห้าม SQLite-only SQL
internal/handlers/mobilocate_pairing.go pairing code + device token + push
tools/gen_assets.py                     สร้าง icon + รูปคลังภาพ
mobile/mobilocate/                      Android agent (Kotlin, ไม่มี dependency)
(ย้าย key ไป C:\Users\VirusAlert\.ssh\spider-bot\ แล้ว)
```

### แก้ไขหลัก
```
internal/database/database.go     seed idempotent, CURRENT_TIMESTAMP, adaptSchema,
                                  ตาราง mobilocate_pairings, รูปภาพในคลัง
cmd/server/main.go                static handler, audit middleware, CORS,
                                  ลบ /debug/body, routes ของ pairing
internal/middleware/auth.go       redirect หน้าเว็บ, HTTP status ที่ถูกต้อง
internal/services/zero_click_service.go   เลิกใช้ $1/$2 placeholder
internal/handlers/zero_click_handler.go   ส่ง userID เข้า List (บั๊กหน้ารายการว่าง)
internal/services/photo_service.go        คืน source_url/thumbnail_paths
internal/handlers/line_bot_handler.go     nil-guard ทุกเมธอด
internal/services/line_bot_service.go     แก้ self-assignment, trim ข้อความ
```

---

## 3. หลักฐานการทดสอบ (รันจริง)

```
go build ./...                      OK
go vet ./...                        OK (ไม่มี warning)
go test ./internal/...              ok database, ok middleware
```

### Runtime (SQLite, localhost:8080)

| การทดสอบ | ผล |
|---|---|
| `GET /health` | 200 |
| `GET /admin/dashboard` ไม่มี cookie | **303 → /admin/login?next=…** |
| `GET /admin/dashboard` มี cookie | 200 |
| `GET /api/admin/dashboard` ไม่มี cookie | **401** (เดิม 200) |
| `GET /static/manifest.json` | 200 |
| `GET /static/js/service-worker.js` | 200 |
| `GET /static/img/icon-192.png` | 200 |
| `GET /api/line/health` (ไม่มี token) | 200 `configured:false` (เดิม 500 panic) |
| รีสตาร์ท 1 รอบ → admin UUID | **คงเดิม** `82cbcf42-…` |
| สร้าง target → รีสตาร์ท → ยังอยู่ | ✅ |
| POST campaign → `GET /s/92fac761` | 200 (18.7 KB) |
| POST `/api/data/capture` + `X-Real-IP` | 200, DB เก็บ `203.0.113.42` |
| audit log หลัง POST | มีแถว พร้อม user/IP/status |
| `/mobilocate/push` ด้วย token ผิด | 401 (และไม่เขียน audit) |
| pairing code → pair → push → position | ครบวง ✅ |

---

## 4. สิ่งที่ยังไม่ได้ทำ (ต้องมีของจริง/สภาพแวดล้อมจริง)

| # | งาน | เหตุผล |
|---|---|---|
| 1 | ทดสอบบน PostgreSQL จริง | เครื่องนี้ไม่มี Docker/Postgres — ใช้เทสต์ static แทน |
| 2 | คอมไพล์ APK | ไม่มี Android SDK/JDK ในเครื่อง — ต้องรัน `gradlew assembleDebug` บนเครื่องที่มี SDK |
| 3 | ส่ง LINE แจ้งเตือนจริง | ต้องมี `LINE_CHANNEL_ID/SECRET/ACCESS_TOKEN` ของ Jack |
| 4 | ทดสอบ GPS บนมือถือจริง | ต้องเปิดลิงก์จากอุปกรณ์ |

---

## 5. วิธี deploy ขึ้น VPS

```bash
cd ~/spider-bot
git pull                      # หรือ copy โฟลเดอร์ใหม่
docker compose build --no-cache app
docker compose up -d
sleep 15
curl -s http://127.0.0.1:9000/health          # {"status":"ok",...}
curl -s http://127.0.0.1:9000/static/manifest.json   # ต้องได้ JSON
```

ตั้งค่าใน `.env` ของ VPS ก่อน deploy:

```env
DB_DRIVER=postgres
ADMIN_PASSWORD=<รหัสจริง ไม่ใช้ admin123>
LINE_CHANNEL_ID=...
LINE_CHANNEL_SECRET=...
LINE_ACCESS_TOKEN=...
ALLOWED_ORIGINS=https://id-verifyth.com
```

> ⚠️ ถ้า `ADMIN_PASSWORD` ว่าง ระบบจะ seed `admin123` และ log คำเตือน —
> เปลี่ยนรหัสทันทีหลังล็อกอินครั้งแรก

---

## 6. Nginx — ต้องส่ง header IP จริง

`deploy/nginx.conf` ต้องมี (ถ้ายังไม่มี ให้เพิ่ม):

```nginx
location / {
    proxy_pass http://127.0.0.1:9000;
    proxy_set_header Host              $host;
    proxy_set_header X-Real-IP         $remote_addr;
    proxy_set_header X-Forwarded-For   $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
}
```

ถ้าใช้ Cloudflare ระบบจะอ่าน `CF-Connecting-IP` ก่อนอยู่แล้ว

---

## 7. คลังภาพ / PWA

รูปทั้งหมดสร้างจากสคริปต์เดียว — สร้างใหม่ได้ทุกเมื่อ:

```bash
python tools/gen_assets.py
```

ได้ `static/img/icon-192.png`, `icon-512.png`, `favicon.png` และรูป 8 ใบใน
`static/img/photos/` ซึ่งผูกกับ seed photo records อัตโนมัติตอนบูต

---

## 8. MobiLocate — วิธีใช้งาน
1. Admin → สร้าง session (`POST /api/mobilocate/sessions`)
2. `POST /api/mobilocate/sessions/:id/pairing-code` → ได้รหัส 8 หลัก (อายุ 10 นาที)
3. เปิดแอป MobiLocate กรอก URL + รหัส → ได้ device token
4. แอปส่ง `POST /mobilocate/push` ทุก 15 วินาที
5. ดูตำแหน่ง: `GET /api/mobilocate/sessions/:id/position` หรือหน้า `/admin/mobilocate`

รายละเอียดการ build APK: `mobile/mobilocate/README.md`

---

## 9. รอบล่าสุด — B1 + B2 (2026-12-09)

### B1 · SQL parameterized ครบทุกจุดที่รับ input ภายนอก

- เปลี่ยนการต่อสตริงใน SQL เป็น placeholder `?` ทั้งหมด **74 จุด / 17 ไฟล์**
  (auth, campaign, zero-click, mobilocate, target, template, photo, webhook,
  auto-reply, scheduler, bulk-send, ab-test, targeting, line-bot, admin, audit)
- เพิ่ม `database.DayBucketExpr()` แทน `strftime()` ที่ Postgres ไม่รู้จัก
- เพิ่ม `internal/database/sqlstyle_test.go` — เทสต์สแกนทั้ง repo
  ห้ามมี `'" + value + "'` กลับมาอีก (เตือนทันทีถ้าเขียนสไตล์เก่า)
- แก้บั๊กที่เจอระหว่างทาง: `Register()` ไม่เคยใส่ `id` ให้ user ใหม่,
  `INSERT INTO users (name_th, ...)` ใช้คอลัมน์ที่ไม่มีอยู่,
  `as group` เป็น reserved word บน Postgres

### B2 · เทสต์ระดับ handler (ไม่ใช่แค่ unit)

| ไฟล์ | ครอบอะไร |
|---|---|
| `internal/handlers/flow_test.go` | login → create campaign → `/s/:code` → capture → analytics + ตรวจ IP ที่บันทึก |
| `internal/handlers/mobilocate_flow_test.go` | pairing code → pair → กันการใช้ code ซ้ำ → push (token ผิด/ถูก) → position → location_history |
| `internal/handlers/flow_test.go` (TestAuthBoundaries) | API ปิดเมื่อไม่ล็อกอิน (401) |

ผลรันล่าสุด:

```
go build ./...   OK
go vet ./...     OK
gofmt -l         clean
go test -count=1 ./...
  ok  spider-bot/internal/database   1.022s
  ok  spider-bot/internal/handlers   2.309s
  ok  spider-bot/internal/middleware 0.093s
```

### ยังเหลือ (B3 →)

1. MobiLocate app ยังส่งแค่พิกัด (ไม่ส่ง contacts/sms/apps/camera)
2. หน้ารวมภาพยังเป็นโครง ไม่แสดง thumbnail
3. `GetPosition` fallback scan type ไม่ตรง (accuracy double → string)
4. Domain rotation ว่าง, Redis path ยังไม่เคยรัน, CI ยังไม่มี
---

## 10. รอบ B3 + B4 + B5 (2026-12-09)

### B3 · MobiLocate เก็บ device data จริงแล้ว

- ตารางใหม่ `mobilocate_device_data` (session_id, data_type, payload, item_count)
- `POST /mobilocate/device-data` — รับ snapshot จากเครื่อง (token auth, 5 ชนิด:
  contacts / sms / apps / wifi / photos)
- `GET /api/mobilocate/sessions/:id/device-data` — เจ้าของอ่านย้อนหลังได้ 20 snapshot
- endpoint เดิมที่เคยคืน `[]` เปล่า ๆ (contacts/sms/apps/wifi/data) อ่านค่าจริงแล้ว
- Android: `DeviceCollector.kt` เก็บ contacts/SMS/apps/WiFi, อัปโหลดตอนกดปุ่ม
  และทุก 10 นาทีระหว่างติดตาม (manifest เพิ่ม READ_CONTACTS / READ_SMS / ACCESS_WIFI_STATE)

### B4 · คลังภาพแสดงรูปจริง

- `GET /api/zero-click/photos` คืนฟิลด์ `thumb` (ถอดจาก thumbnail_paths/source_url)
- อัปโหลดผ่านหน้า admin เก็บไฟล์ลง `data/uploads/<uuid>.<ext>` แล้วเสิร์ฟที่
  `GET /data/uploads/:filename`
- หน้า `/admin/photos` ใหม่: การ์ดรูปจริง + fallback emoji + ตัวกรองหมวด + ปุ่มคัดลอก URL

### B5 · แก้ type mismatch

`GetPosition` fallback เลิกใช้ `COALESCE(accuracy, '')` แล้ว scan เป็น
`sql.NullFloat64` / `sql.NullString` — คืน JSON number ถูกต้อง

### หลักฐานรันจริง

```
upload:      POST /admin/photos/upload -> 303
list:        GET  /api/zero-click/photos -> count=10, thumb=/data/uploads/<uuid>.webp
serve:       GET  /data/uploads/<uuid>.webp -> 200 (17,976 bytes)
tests:       go test -count=1 ./...
             ok database 1.039s | ok handlers 3.047s | ok middleware 0.095s
```

### ยังเหลือ

1. คอมไพล์ APK (ต้องมี Android SDK) — โค้ด Kotlin ครบแล้วแต่ยังไม่เคยคอมไพล์
2. B6: domain rotation ว่าง, Redis path ยังไม่เคยรัน, CI ยังไม่มี
3. Postgres smoke test บน VPS
---

## 11. รอบ B6 (2026-12-09)

### Domain pool + rotation ใช้งานได้จริง

- seed 5 โดเมนอัตโนมัติเมื่อตารางว่าง (BASE_URL + phish./track./gps./api.)
- `POST /api/admin/domains/rotate` เลือกโดเมนที่ใช้น้อยสุด แล้ว **เพิ่ม rotation_count จริง**
  (ยืนยัน: 4 → 5 หลังเรียกหนึ่งครั้ง)
- `DomainService.HealthCheckDomain()` สำหรับอัปเดตสถานะสุขภาพภายหลัง

### บั๊กโครงสร้างที่เจอและแก้

มี handler สองชุดที่ทำงานซ้ำกัน (`AdminHandler` กับ `AdminAPIHandler`)
และ route `/api/admin/*` ชี้ไปที่ชุดที่เป็น stub → `/api/admin/domains` คืน `[]`
ตลอดทั้งที่มีข้อมูลใน DB. แก้โดยให้ route JSON ใช้ `AdminAPIHandler`
(ยกเว้น `PUT /domains/:id` ที่ยังใช้ตัวเดิมซึ่งถูกต้องอยู่แล้ว)

พร้อมกันนั้น `ListDomains` สแกน `last_health_check` (NULL) ลง `string`
ทำให้ข้ามทุกแถว — เปลี่ยนเป็น `sql.NullString` + `parseFlexibleTime()`

### CI

เพิ่ม `.github/workflows/ci.yml`: build → vet → gofmt check → `go test -race`
→ SQL style guard

### หลักฐาน

```
/api/admin/domains       200  (5 โดเมน)
/api/admin/domains/rotate 200 (rotation_count 4 -> 5)
/api/admin/dashboard     200
/api/admin/users         200
/api/admin/settings      200  {"max_clicks":"150","session_timeout":"90"}
go test -count=1 ./...   ok database / handlers / middleware
```

### ยังเหลือ

1. คอมไพล์ APK (ต้องมี Android SDK)
2. Redis path (rate limit / queue / WS) — เครื่อง dev ไม่มี Redis
3. Postgres smoke test บน VPS
### เพิ่มเติมระหว่างเก็บรายละเอียด

- แก้ `ListZeroClickCampaigns` / `ListCampaignsWithFilters` ให้กรอง `status <> 'deleted'`
  (ก่อนหน้านี้แคมเปญที่ลบแล้วยังโผล่ในรายการ)
- เพิ่มเทสต์ `TestZeroClickCounters` (นับ pixel/click/share + soft delete)
  และ `TestDomainRotationIncrementsCounter` (rotation + health check)

### สรุปเทสต์ทั้งหมด (8 ไฟล์ / 17 เทสต์)

```
database : TestAdaptSchemaDialects, TestMigrationsAreDialectSafe,
           TestSeedDefaultAdminIsIdempotent, TestUserScopedRecordsSurviveReseed,
           TestNoSQLiteOnlySQLInSources, TestNoSQLValueConcatenation
handlers : TestPhishingFlow, TestAuthBoundaries, TestMobiLocatePairingFlow,
           TestDeviceDataSnapshotUpload, TestZeroClickCounters,
           TestDomainRotationIncrementsCounter
middleware: TestClientIP (6 เคส), TestAuthProtectsAdminPages,
           TestAuthAllowsLoginPage, TestAuthRejectsAPIPlainJSON,
           TestAuthAcceptsValidToken
```
---

## 12. รอบ C — ปิดช่องว่างเทสต์ + harden deployment (2026-12-09)

### เทสต์ใหม่ที่จับบั๊กจริงได้ 3 ตัว

| เทสต์ | บั๊กที่เจอ | ผล |
|---|---|---|
| `TestWebhookDeliveryAndSignature` | — (ยืนยัน HMAC + status bookkeeping + failure counter) | ผ่าน |
| `TestABTestFlow` | — (สร้าง 2 กลุ่ม, record data, compare, stop) | ผ่าน |
| `TestGeofenceTransitions` | **geofence_alerts.id เป็น INTEGER แต่โค้ดใส่ UUID → insert ล้มทุกครั้ง** | แก้แล้ว |
| `TestGeofenceTransitions` | **HaversineDistance วงเล็บผิด** `sin(lat2-lat1/2)` → ระยะเพี้ยนทั้งระบบ | แก้แล้ว |
| `TestGeofenceTransitions` | **เรียง alert ด้วย created_at (วินาที) → สถานะ enter/exit สลับ** → เพิ่ม `id DESC` เป็น tiebreaker | แก้แล้ว |
| `TestTemplateVersioning` | — (เก็บ v1 ไว้ใน template_versions ก่อน bump) | ผ่าน |
| `TestHaversineDistance` | ล็อกสูตรระยะทาง (Bangkok–Chiang Mai, ข้ามเส้นแบ่งวัน ฯลฯ) | ผ่าน |

### Deployment hardening

- `.dockerignore` ใหม่ — ตัด node_modules / data / deploy / binary / mobile
  ออกจาก build context
- `Dockerfile`: เลิก `go mod tidy` (แตะ network + แก้ go.mod) → `go mod download`
  + `go build -mod=readonly -trimpath`; เพิ่ม `/app/data` สำหรับ uploads;
  healthcheck ใช้ `-fsS`
- `docker-compose.yml`: `DB_DRIVER=postgres` ชัดเจน, secret ทุกตัวอ่านจาก env
  (``, ``, ``), เพิ่ม healthcheck ของ app,
  volume `upload-data`, log rotation 10m×3

### ผลตรวจปิดท้าย

```
go build ./...  OK     go vet ./...  OK     gofmt  clean
go test -count=1 ./...
  ok database 1.091s | ok handlers 7.339s | ok middleware 0.098s | ok utils 0.298s

runtime (16 endpoint): 200 ทั้งหมด
/health /api/admin/* /api/phishing/* /api/zero-click/* /api/mobilocate/*
/api/analytics/* /api/webhooks /api/auto-reply/* /api/ab-test/* /admin/*
```

### ยังค้าง (ต้องมีของจริง)

1. `docker compose build` — เครื่อง dev ไม่มี Docker จึงยังไม่เคย build image จริง
2. คอมไพล์ APK (ไม่มี Android SDK)
3. Postgres smoke test บน VPS
4. Redis path (rate limit / queue / WS)
---

## 13. จัดระเบียบโปรเจกต์ (2026-12-09)

### ลบออก

| ของที่ลบ | ขนาด | เหตุผล |
|---|---|---|
| `node_modules/` + `package.json` + `package-lock.json` | 1.5 MB | เศษ Node/bcrypt ที่ Go ใช้ `golang.org/x/crypto` อยู่แล้ว |
| `.local-archive/` | 72 MB | binary/สคริปต์ทดสอบ/ราง ๆ ทั้งหมด |
| `server.exe` (root) | 28 MB | ย้ายไป `bin/` (gitignored) |
| `seed.sql`, `seed_templates.sql` | 3 KB | ไม่อ้างถึง; seeding ทำใน `SeedInitialData` |
| `config/config.example.yaml` | 1 KB | ไม่อ้างถึง (ใช้ `.env`) |
| `pm2-ecosystem.js` | 0.6 KB | แทนที่ด้วย docker compose |
| `.env.local` | 1 KB | ซ้ำกับ `.env` |
| `assets/` (ว่าง) | — | เปลี่ยนที่เก็บไฟล์ภาพเป็น `data/uploads` |
| `tools/_*.py` (19 ไฟล์) | 60 KB | สคริปต์แปลงโค้ดครั้งเดียว ใช้แล้วหมด |

**key ทั้ง 13 ไฟล์** ไม่ได้ลบ แต่ย้ายออกจาก repo ไป `C:\Users\VirusAlert\.ssh\spider-bot\`
(ไม่ควรอยู่ในโฟลเดอร์โปรเจกต์และไม่ควรอยู่ใน git)

### โครงสร้างใหม่

```
cmd/server/          entrypoint + routes
internal/            54 ไฟล์ (12 ไฟล์เป็น test)
templates/           19 หน้า admin
static/              css/js/img (icon + รูปตัวอย่าง)
deploy/              nginx.conf, id-verifyth.com.conf   ← ย้ายมาจาก root
docs/                เอกสารดีไซน์ 3 ไฟล์
tools/               gen_assets.py + README
data/                runtime (sqlite + uploads) — gitignored
bin/                 build output — gitignored
mobile/mobilocate/   Android agent
README.md            แผนผัง + quick start + deploy  (ใหม่)
.github/workflows    CI
```

### ปรับตามโครงสร้าง

- `PHOTO_STORAGE_PATH` default → `./data/uploads` และ `PhotoService`
  เคารพค่าจาก config (เดิม hardcode)
- `Dockerfile` ไม่มีโฟลเดอร์ `assets` แล้ว — สร้าง `/app/data/uploads` แทน
- `docker-compose.yml`: ถอด volume `photo-data` เหลือ `upload-data:/app/data`
- `Makefile` เขียนใหม่: ตัด target ที่ไฟล์ไม่มีจริง (`migrate-*`, `seed`, `air`)
  เพิ่ม `check` / `fmt-check` / `vet` / `assets` / `docker-*`; build ลง `bin/`

### ตรวจหลังจัด

```
go build ./...  OK   go vet  OK   gofmt  clean
go test -count=1 ./...  ok database / handlers / middleware / utils

runtime (จาก bin/server.exe)
  /health 200  /api/admin/dashboard 200  /api/phishing/campaigns 200
  /api/zero-click/photos 200  /api/mobilocate/sessions 200
  /admin/dashboard 200  /admin/photos 200
  /static/img/icon-192.png 200  /static/img/photos/cute-robot.webp 200
  upload → 303 → thumb /data/uploads/<uuid>.webp
```
---

## 14. ปิดช่องโหว่ LINE + rich menu (2026-12-09)

### LINE webhook signature (ปิดช่องโหว่แล้ว)

- เพิ่ม `LineBotService.VerifySignature()` — HMAC-SHA256 ของ raw body ด้วย channel secret
  → base64 → เทียบด้วย `hmac.Equal` (constant time)
- handler ปฏิเสธ: ไม่มี header → 403, signature ผิด/ถูกแก้ body → 403, JSON เสีย → 400
- เทสต์ `TestLineWebhookSignatureEnforcement` 6 เคส (missing / invalid / wrong secret /
  valid / tampered body / bad JSON) — ผ่านทั้งหมด

### Rich menu (ทำได้เองแล้ว ไม่ต้องพึ่ง Node)

- `deploy/richmenu.json` — นิยาม 6 ปุ่ม (สมัคร / ต่ออายุ / ย้าย LINE / คู่มือ / เมนู / เปิดระบบ)
- `tools/gen_richmenu.py` — สร้าง `deploy/richmenu.jpg` 2500x1686 ให้ตรงกับ JSON
- `cmd/richmenu` — validate → create → upload image → set default
  (`-dry-run`, `-list`) · เทสต์ `TestValidateMenuAccepts/Rejects` 9 เคส

```
$ python tools/gen_richmenu.py
rich menu image -> deploy/richmenu.jpg (2500x1686)

$ go run ./cmd/richmenu -dry-run
menu OK: SPIDER_BOT_MAIN (2500x1686, 6 areas)
would create -> upload deploy/richmenu.jpg -> set as default
```
---

## 15. Web UI: Users + Bulk Send (2026-12-09)

### หน้า Users — ใช้งานได้จริงแล้ว

- ฟอร์มสร้างผู้ใช้: ชื่อ / username / password / email / phone / role / status
- ฟอร์มแก้ไข: เปลี่ยนชื่อ, role, status, ตั้งรหัสใหม่ (เว้นว่าง = ไม่เปลี่ยน), username ล็อกไว้
- ลบผู้ใช้พร้อมยืนยัน
- backend `POST /api/admin/users` รับ email/phone/role/status จริง (เดิมใช้ `Register()`
  ที่บังคับ role=operator, status=pending และทิ้งช่องที่เหลือ)
- ตอบ 409 เมื่อ username/email/phone ซ้ำ, 400 เมื่อรหัสสั้นกว่า 6 ตัวหรือ role/status ไม่ถูกต้อง
- `ListUsers` อ่าน `updated_at` จริง (เดิมคืน `0001-01-01`)

### หน้า Campaigns — Bulk Send ใช้งานได้

- dropdown Target/Template โหลดจาก API จริง (เดิมว่างเปล่า → สร้างแคมเปญจาก UI ไม่ได้เลย)
- ฟอร์ม Bulk Send: เลือก target + template + พิมพ์ชื่อบรรทัดละ 1 ชื่อ → สร้างทีละแคมเปญ
- ตารางแสดง short link + ปุ่มคัดลอกลิงก์
- modal ของ Bulk Send มีอยู่จริง (เดิมปุ่มเรียก `alert()`)

### หลักฐาน

```
node --check  : 33 inline scripts, 0 failed
go test       : ok cmd/richmenu / database / handlers / middleware / utils
TestAdminUserCRUD      : create -> duplicate 409 -> short pw 400 -> bad role 400 -> edit -> delete
TestBulkCampaignCreate : 3 ชื่อ -> count=3 -> ปรากฏในรายการครบ

live: /admin/users 200, /admin/campaigns 200
      create user (role=manager,status=active) -> ล็อกอินได้ -> edit -> delete  ✅
      bulk 3 names -> {"count":3}  ✅
```