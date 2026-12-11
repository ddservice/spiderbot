---
version: 1
slug: "templates-pages-dashboard-index-html"
primary_target: "templates/pages/dashboard/index.html"
related_targets: ["templates/pages/auth/login.html"]
---

# Surface brief — Admin auth + dashboard (SPIDER-BOT v5)

## Scope and mode

Operate surface: the admin panel's login page (templates/pages/auth/login.html) and dashboard (templates/pages/dashboard/index.html). The visitor completes tasks: sign in, read campaign/hit status at a glance, act (create campaign, copy links).

## Audience, job, constraints

- Audience: Thai-speaking operators (DDService team) running tracking campaigns; they live in LINE daily — it is the product's delivery channel.
- Job: sign in fast; see campaign status + latest hits within seconds; act with minimal steps.
- Confirmed scene: mixed desktop + mobile — the panel must be fully responsive.
- Constraints (user-stated, binding): professional ("ดูมืออาชีพ"), not AI-designed ("ไม่เหมือน ai ออกแบบ"), fast and convenient ("สะดวกรวดเร็ว"), simple to use ("ไม่ซับซ้อน"). Thai-first labels. Existing server-rendered Go/HTMX stack; production PostgreSQL types uuid/inet columns (SQL guards enforced by tests).
- Proof/content: real production data only (campaign names, IPs, GPS, trust scores as captured); no fabricated testimonials or benchmarks.

## Chosen direction and memorable moment

LINE OA culture (the IMPECCABLE'S PICK card, selected by the user from the decision hand). The panel speaks LINE's own visual language: chat-row rhythm, read receipts, unread-style badges, one committed green. Memorable moment: a hit row carries a green double-check — "เหยื่อเปิดแล้ว" — exactly like a LINE message you know was read.

## Unresolved decisions

- LINE OA tokens (LINE_CHANNEL_ID/SECRET/ACCESS_TOKEN) still unset on production — notification-dependent states show "LINE ยังไม่ได้ตั้งค่า".
- Rollout of the new style to the remaining admin pages (campaigns, templates, photos, …) is deferred; only login + dashboard are in scope this round.
- VPS SSH access pending (password rotated overnight); deploy via user-run console commands or a reset key; GitHub Actions auto-deploy offered.

## Direction contract

THESIS: The admin panel speaks LINE's own visual language — the channel this product already delivers through — and refuses the category-default arrangement of dark sidebar plus colorful stat cards with emoji icons.

OWN-WORLD: LINE green #06C755 as the single committed accent, reserved strictly for live, active, and actionable elements; neutral gray ground #f7f8fa with white cards; chat-row rhythm with right-aligned timestamps; read-receipt marks (green double-check = opened, gray single check = sent, hollow circle = waiting); unread-style pill badge counts on nav items. Type: clean Thai sans (Noto Sans Thai). Recognizable with all content removed: green accents, chat rows, receipt marks.

STORY: The operator opens the panel and recognizes the rhythm of the app they use every day. Events read like chat rows with read receipts; nav carries unread badges; green marks every live action. They believe what they see because it matches the LINE reports they already receive, and they act quickly because the UI is familiar.

FIRST VIEWPORT: Left white sidebar (fixed, ~240px) with green active state and badge counts; main area: compact header with the primary green action button; a row of four white stat cards with large green numbers; campaign table with status pills; latest-hits feed as chat rows with read-receipt marks; amber alert row "LINE ยังไม่ได้ตั้งค่า". The primary action sits in the header, right side.

FORM: Chat-row event rhythm as the panel's spine; the card was the IMPECCABLE'S PICK at position 1 of 7 grounded candidates, selected by the user; seed:18607f216bb84e93.

FINISH: unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance.
