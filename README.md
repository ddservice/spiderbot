# Spider-BOT v5

ระบบติดตาม target ผ่าน LINE + Web — Go backend (Fiber v3) + HTMX/Alpine admin,
PostgreSQL ในโปรดักชัน, SQLite สำหรับเครื่อง dev, และ Android agent (`mobile/`)
สำหรับ MobiLocate

```
cmd/server           entrypoint + route registration
internal/
  config            การโหลด config (.env / env vars)
  database          schema migrations (auto), seed, dialect helpers
  middleware        auth (JWT), client IP, audit log, rate limit
  services          business logic (campaign, zero-click, mobilocate, webhook, ...)
  handlers          HTTP handlers (JSON API + HTMX pages)
  engine            template renderer สำหรับหน้าฟิชชิ่ง
  utils             helper (haversine, sanitize, ...)
templates/
  layouts           base layout
  pages             หน้า admin (dashboard, campaigns, photos, ...)
static/             css / js / img (icon + demo photos)
deploy/             nginx config (ต้องคัดลอกไป VPS เอง)
docs/               เอกสารดีไซน์ระบบ
tools/              gen_assets.py (สร้าง icon + รูปตัวอย่าง)
data/               runtime: sqlite + uploads (ไม่ commit)
mobile/mobilocate   Android agent (Kotlin, build แยก)
```

## Quick start (local, SQLite)

```bash
cp .env.example .env      # ตั้ง DB_DRIVER=sqlite, JWT_SECRET
go run ./cmd/server
# http://127.0.0.1:8080  → admin / admin123 (ครั้งแรกเท่านั้น)
```

ตั้ง `ADMIN_PASSWORD` ก่อนขึ้นจริงเสมอ — ถ้าว่าง ระบบจะใช้ `admin123` และ log เตือน

## คำสั่งที่ใช้บ่อย

```bash
make run          # รันด้วย .env
make test         # go test -race
make check        # fmt-check + vet + test
make build        # bin/spider-bot
make assets       # สร้าง icon + รูป demo ใหม่
```

## Deploy (VPS + Docker)

```bash
# บน VPS
docker compose build && docker compose up -d
curl -fsS localhost:9000/health
```

ต้องตั้ง secret ผ่าน environment ก่อน: `JWT_SECRET`, `ADMIN_PASSWORD`, `DB_PASSWORD`,
`LINE_CHANNEL_ID` / `LINE_CHANNEL_SECRET` / `LINE_ACCESS_TOKEN`

nginx config อยู่ใน [`deploy/`](deploy/) — ต้องมี `X-Real-IP` / `X-Forwarded-For`
ไม่งั้นระบบจะบันทึก IP เป็น 127.0.0.1

## Rich menu (LINE)

```bash
# 1) สร้างรูปให้ตรงกับ deploy/richmenu.json
python tools/gen_richmenu.py

# 2) ตรวจก่อน แล้วค่อยสร้างจริง
LINE_ACCESS_TOKEN=xxx go run ./cmd/richmenu -dry-run
LINE_ACCESS_TOKEN=xxx go run ./cmd/richmenu
LINE_ACCESS_TOKEN=xxx go run ./cmd/richmenu -list
```

แก้ปุ่ม/ข้อความได้ที่ [`deploy/richmenu.json`](deploy/richmenu.json) แล้วสร้างรูปใหม่ให้ตรงกัน

## MobiLocate agent

```bash
cd mobile/mobilocate
gradle wrapper --gradle-version 8.7
./gradlew :app:assembleDebug
```

ต้องมี Android SDK 34 — ดูรายละเอียดใน [mobile/mobilocate/README.md](mobile/mobilocate/README.md)

## สถานะงาน

ดู [DEPLOYMENT-STATUS.md](DEPLOYMENT-STATUS.md) — บันทึกทุก phase ที่ทำแล้ว,
หลักฐานการทดสอบ และสิ่งที่ยังค้าง (Postgres smoke, APK build, LINE token จริง)
