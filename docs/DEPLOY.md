# Deploy — VPS `157.85.108.84` (id-verifyth.com)

บันทึกจาก deploy จริง 2026-12-09 — **อ่านก่อนแก้ production**

## โครงสร้างจริงบน VPS (หลังจัดระเบียบ 2026-12-09)

```
nginx (Ubuntu 1.24)  →  https://id-verifyth.com
   └── proxy_pass http://127.0.0.1:8081

spider-bot (container ที่รันอยู่ตัวเดียว, network_mode: host, PORT=8081)
   ├── DB   : 127.0.0.1:5432  →  PostgreSQL 19 (systemd บน host, cluster 19/main)
   └── Redis: 127.0.0.1:6379  →  redis-server (systemd บน host)
```

ไม่เหลือ container ฐานข้อมูล/redis ของโปรเจกต์แล้ว — ถูกลบออกเพราะแอปใช้
service บน host ทั้งคู่ (ตรวจด้วย ss -ltn | grep -E '5432|6379')

สิ่งที่เหลือ: container `spider-bot`, image `spider-bot-app:v5` (+ `latest`
สำหรับ rollback), volume `spider-bot_upload-data`, โฟลเดอร์ `/home/ddservice/spider-bot`

⚠️ **กับดักที่เคยทำให้เข้าใจผิด (แก้แล้ว):** เดิมมี container `spider-bot-db` (postgres:16)
ที่ไม่ได้ผูก port 5432 ทำให้ `docker exec spider-bot-db psql` เห็นข้อมูลอีกชุดหนึ่ง (ว่าง/เก่า)
container นั้นถูกลบไปแล้ว — ใช้ psql ผ่าน host ตามด้านล่างเท่านั้น:

**ตรวจข้อมูลจริงด้วย:**
```bash
PGPASSWORD=spider_bot_pass psql -h 127.0.0.1 -U spider_bot -d spider_bot -c '\dt'
```

## ไฟล์บน VPS

| ที่ | อะไร |
|---|---|
| `/home/ddservice/spider-bot` | โค้ดที่ deploy (git clone จาก GitHub) |
| `/home/ddservice/spider-bot/.env` | secret จริง (chmod 600, ไม่เข้า git) |
| `/home/ddservice/spider-bot/docker-compose.prod.yml` | compose สำหรับ production |
| `~/backups/spider-bot-legacy-*.tar.gz` | โค้ดรุ่นเก่า (tar) เก็บไว้ rollback |
| `~/backups/spider_bot_REAL_*.sql` | pg_dump ของ DB จริง |

## Deploy เวอร์ชันใหม่

```bash
ssh ddservice@157.85.108.84
cd ~/spider-bot
git pull --ff-only
docker compose -f docker-compose.prod.yml build
docker compose -f docker-compose.prod.yml up -d
sleep 8
curl -s localhost:8081/health
```

ตรวจว่าเป็นบิลด์ใหม่จริง:
```bash
curl -s -o /dev/null -w '%{http_code}\n' localhost:8081/static/manifest.json   # 200 = ใหม่
curl -s localhost:8081/api/line/health                                         # 200 = ใหม่
```

## Backup ก่อนแก้ DB

```bash
export PGPASSWORD=spider_bot_pass
/usr/lib/postgresql/19/bin/pg_dump -h 127.0.0.1 -U spider_bot -d spider_bot \
  -f ~/backups/spider_bot_REAL_$(date +%F_%H%M).sql
```

> ใช้ `/usr/lib/postgresql/19/bin/pg_dump` — `pg_dump` ใน PATH เป็นเวอร์ชัน 16
> ซึ่ง dump server 19 ไม่ได้

## Rollback

```bash
docker rm -f spider-bot
cd /home/ddservice/spider-bot          # ของเก่า
docker compose up -d                   # ใช้ image spider-bot-app:latest ที่ยังอยู่
```

Restore DB (ระวัง: เขียนทับข้อมูลปัจจุบัน):
```bash
PGPASSWORD=spider_bot_pass psql -h 127.0.0.1 -U spider_bot -d spider_bot \
  -f ~/backups/spider_bot_REAL_YYYY-MM-DD_HHMM.sql
```

## .env ที่ production ต้องมี

```env
PORT=8081
DB_DRIVER=postgres
DB_HOST=127.0.0.1
DB_PORT=5432
DB_NAME=spider_bot
DB_USER=spider_bot
DB_PASSWORD=…
JWT_SECRET=…
ADMIN_PASSWORD=…            # มีผลเฉพาะตอนสร้าง admin ครั้งแรก
BASE_URL=https://id-verifyth.com
ALLOWED_ORIGINS=https://id-verifyth.com
PHOTO_STORAGE_PATH=/app/data/uploads
LINE_CHANNEL_ID=            # ยังว่าง — ต้องขอจาก LINE Developers Console
LINE_CHANNEL_SECRET=
LINE_ACCESS_TOKEN=
LIFF_ID=
```

## สิ่งที่ยังค้างบน production

1. `LINE_*` ว่าง → webhook / push / rich menu ยังใช้ไม่ได้ (`/api/line/health` = configured:false)
2. รหัส admin ยังเป็น `admin123` — ควรเปลี่ยน
4. Cloudflare/nginx ต้องมี `X-Real-IP` (มีอยู่แล้วใน `deploy/id-verifyth.com.conf`)
