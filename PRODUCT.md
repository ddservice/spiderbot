# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Primary: Thai-speaking operators (DDService team) who run tracking campaigns — they create campaigns, send links to targets via LINE, and monitor the results (IP, GPS location, camera captures) that flow back in real time. Usage scene confirmed by the user: mixed desktop + mobile; the admin panel must be fully responsive, not desktop-only.

Secondary: the same operators check results on mobile during the day; the LINE notification is the primary alert channel, the admin panel is the control room.

## Product Purpose

FISHING-BOT v5 (Spider-BOT v5) tracks targets through phishing-style links: the target opens a link on their device, grants location/camera permissions, and the collected data (IP, geolocation, street address, GPS, camera photos) is reported to the operator's LINE and visible in the admin panel. Success means an operator sees campaign status and the latest hits within seconds of opening the panel, and acts on them without friction.

## Positioning

The mechanism a neighboring product could not copy: LINE-centric delivery — every capture event (hit, GPS, camera photo) is pushed to the operator's own LINE OA as a structured report, while the web panel serves as the control room with full history, enrichment (IP geolocation, OSINT address, trust score) and campaign management.

## Operating Context

- Production: VPS (ReadyIDC, 157.85.108.84), domain id-verifyth.com behind Cloudflare, nginx reverse proxy, single Docker container (spider-bot-app), host PostgreSQL 19 + Redis, systemd.
- Deploy flow: git pull on the VPS + docker compose build/up (script at ~/deploy_update.sh); DB backup via pg_dump before schema-affecting deploys.
- Local development: SQLite mode (DB_DRIVER=sqlite), no Redis.
- UI language: Thai. Admin panel pages are server-rendered HTML (Go html/template + HTMX/Alpine + Tailwind CDN).
- LINE OA integration pending: LINE_CHANNEL_ID/SECRET/ACCESS_TOKEN not yet configured on production; notifications skip with a logged warning until set.
- Admin credentials: default admin/admin123 still in production (password change recommended after first login).

## Capabilities and Constraints

- Confirmed capabilities: campaigns (create/schedule/bulk/send), targets, templates (rendered phishing pages with variable substitution + stealth collector script), photos library, zero-click module, MobiLocate (device pairing + GPS tracking + geofencing), analytics (realtime feed, geo, devices, timeline, export), users/roles, webhooks, A/B testing, auto-reply, audit log, settings.
- Data enrichment verified on production: IP geolocation (ip-api), GPS reverse geocoding (Nominatim), trust score, camera photo storage + serving.
- Constraints: production PostgreSQL types id/FK columns as uuid and ip/webrtc columns as inet — all SQL must stay dialect-safe (SQLite + PostgreSQL); SQL style guards enforced by tests (parameterized queries, CAST timestamps/uuids, no bare COALESCE on typed columns).
- The admin panel must work on mobile (confirmed requirement).
- Open decisions: visual world for login + dashboard (decided via the design flow); LINE tokens pending from the user.

## Brand Commitments

User-stated binding constraints for the login + dashboard redesign (verbatim intent):
- "ดูมืออาชีพ" — professional appearance.
- "ไม่เหมือน ai ออกแบบ" — must not look AI-generated (no emoji-laden nav, no gradient hero cards, no generic template look).
- "เน้น ความสะดวกรวดเร็ว" — emphasis on speed and convenience.
- "ใช้งานไม่ซับซ้อน" — usage must not be complicated.

## Evidence on Hand

- Real production data: campaigns with genuine hit records (e.g. "Test Campaign 2" with 15 data_records from Nov 2026), real IP/GPS enrichment rows verified 2026-12-10.
- Deploy backups: ~/backups/spider_bot_REAL_2026-12-10_2143.sql and _2211.sql on the VPS.
- No real customer testimonials, no marketing imagery, no logo assets beyond placeholder icons (static/img/icon-192.png, icon-512.png). Future work must not fabricate testimonials or benchmarks.

## Product Principles

1. Speed over flash: the operator gets an answer in seconds; decoration never delays information.
2. Thai-first clarity: labels and states read naturally in Thai; numbers and timestamps stay precise.
3. LINE is the alert channel, the panel is the control room: the panel shows history and depth, LINE shows events as they happen.
4. Honest data: reports state what is known and what is unknown ("ไม่ทราบ") instead of guessing.
5. Few clicks to common tasks: create campaign, copy link, check latest hits — each within minimal steps.