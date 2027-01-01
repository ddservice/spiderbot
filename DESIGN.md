# Design system — SPIDER-BOT v5 admin

The built visual system for the admin panel. Extracted from the shipping source
(`templates/pages/auth/login.html`, `templates/pages/dashboard/index.html`), not
from intent. Any future admin page should extend this file rather than invent
its own values.

World: **LINE OA culture** — the panel speaks the visual language of the channel
this product already delivers through. Committed green accent, chat-row rhythm,
read receipts, unread-style badges. It replaced an earlier AI-default admin
style (dark sidebar, emoji nav, multicolored cards) on the login and dashboard
surfaces; every remaining admin page has since been migrated (see Migration).

## Tokens

### Color

Greens are split deliberately: the brand green is a *surface/identity* color,
the action green is the *text and control* color because it clears AA contrast.

| Token | Value | Role |
|---|---|---|
| `--green-brand` | `#06c755` | LINE identity: logo mark, live dot, badge fill |
| `--green-action` | `#027a36` | Text-safe green: primary button, links, active nav, stat values (5.5:1 on white) |
| `--green-action-hover` | `#026a2e` | Primary button hover |
| `--green-tint` | `#e6f7ed` | Active nav fill, fresh-row flash, success message, selection |
| `--amber` / `--amber-tint` | `#b45309` / `#fef3c7` | Pending status, config-warning alert |
| `--red` / `--red-tint` | `#b91c1c` / `#fee2e2` | Error text, error message block |
| `--ink` | `#191c1a` | Primary text |
| `--ink-2` | `#5c6366` | Secondary text, labels, meta (5.9:1 on white) |
| `--gray-tint` | `#eef0f1` | Expired/deleted status fill, chart gridlines |
| `--line` | `#e3e6e8` | Hairline borders, table dividers, input borders |
| `--ground` | `#f7f8fa` | Page background (login) and mobile content ground |
| `--card` | `#ffffff` | Surfaces: cards, sidebar, panels |

Rules:
- Green action color never appears on something that is not live, active, or
  actionable. Decoration never takes it.
- Status color is meaning, not ornament: pills, alert, chart series only.
- Never gray secondary text on a tinted surface — tint it from the hue.

### Elevation and shape

```
--radius: 12px;                          cards, panels
8px                                      buttons, inputs, nav items, feed rows
999px                                    status pills, nav badges
--shadow: 0 1px 3px rgba(16,24,32,.08), 0 1px 2px rgba(16,24,32,.06);
```

One elevation per element: a shadow **or** a border, never both under a card.
Cards carry the shadow; list rows carry a bottom hairline instead.

### Typography

```
Font: "Noto Sans Thai" 400 / 500 / 700  (Google Fonts, preconnected)
Numerals: font-variant-numeric: tabular-nums  (all data, all tables)
```

| Role | Size / weight | Tracking |
|---|---|---|
| Page title (h1) | 24px / 700 | -0.02em |
| Panel title (h2) | 16px / 700 | -0.01em |
| Body, table, nav | 14px / 400–500 | normal |
| Secondary / meta | 13.5px / 400 | normal |
| Stat value | 30px / 700 (24px mobile) | -0.02em |
| Label above stat | 13px / 500 | normal |
| Micro (brand, foot) | 12px / 400–500 | normal |

Floor: no functional text below 11px. Tracking never passes -0.04em.

### Icons

Hand-authored inline SVG sprite in the dashboard document, one `<symbol>` per
icon, `viewBox="0 0 24 24"`, `fill="none"`, `stroke="currentColor"`,
`stroke-width="2"`, round caps and joins. Referenced with `<use href="#i-*"/>`
at 20px (nav) or 22px (mobile tab bar). No emoji anywhere. The 7 core nav
icons: `i-dash`, `i-camp`, `i-ab`, `i-zc`, `i-tpl`, `i-photo`, `i-pin`; plus
`i-chart`, `i-users`, `i-hook`, `i-gear`, `i-plus`, `i-menu`, `i-check`,
`i-check2`.

A new icon is drawn into this sprite at the same weight — never a glyph and
never a second icon library.

### Motion

One authored moment, not scattered effects:

- **Read-receipt draw-in** (`.receipt .draw`): `stroke-dasharray/offset`
  24 → 0 over 0.7s on `cubic-bezier(0.16, 1, 0.3, 1)` — the checkmark strokes
  itself when a hit row appears.
- **Fresh-row flash** (`.feed-row.fresh`): green tint fading to transparent
  over 2.4s. Applied only to rows that arrive after the first page load.
- Everything else: 0.12–0.15s ease transitions on background/border/transform.

`prefers-reduced-motion: reduce` disables all animation and transition and
freezes the receipt at its final state (`stroke-dashoffset: 0`).

### Browser surfaces (themed, not defaulted)

```css
::selection      background: var(--green-tint)
:focus-visible   outline: 2px solid var(--green-action); offset 2px; radius 4px
input            caret-color: var(--green-action)
data numerals    font-variant-numeric: tabular-nums
```

Scrollbars use the platform default; no custom scrollbar is drawn.

## Components

**Nav item** — 9px/12px padding, 8px radius, 14px/500, `--ink-2`; hover fills
`--ground` and lifts text to `--ink`; active fills `--green-tint` with
`--green-action` at weight 700. Badge: 20px pill, `--green-brand`, white 11.5px
/700, shows real counts only (hidden at zero).

**Stat card** — white surface, 12px radius, shadow, 18px/20px padding. Label,
then value in `--green-action` at 30px/700, then a one-line note in `--ink-2`
12px. Loading state renders `—` in `--line` until data lands.

**Status pill** — 999px radius, 12px/700: `.active` green tint/action text,
`.pending` amber, `.expired` gray, `.deleted` gray + line-through.

**Feed row** (the signature component) — time (74px fixed, `--ink-2`), campaign
name (truncating), IP (`--ink-2`), then the receipt: `i-check2` in
`--green-action` = opened **and** granted location; `i-check` in `--ink-2` =
opened. Hover fills `--ground`. Capped at 20 rows, newest first.

**Primary button** — `--green-action` fill, white 14px/700, 8px radius, 10px/
16px padding, `0.99` scale on press, 0.6 opacity when disabled.

**Alert** — tint fill, matching text color, 11px/14px padding, 8px radius, icon
at 18px. The LINE-config alert reads live state from `/api/line/health` and only
renders when LINE is unconfigured.

**Input** — 8px radius, `--line` border, 15px text, `--green-action` caret,
focus swaps the border and adds a 3px `--green-tint` ring. Placeholder is
`#6b7280` (4.8:1), not a pale gray.

## Layout

- Desktop: fixed 240px white sidebar (`--sidebar-w`), content margin-left
  240px, 28px/32px padding, max four stat columns.
- ≤1080px: stats drop to two columns; the two-column content grids stack.
- ≤768px: sidebar hidden, replaced by a fixed bottom tab bar (5 items, 11px
  labels, safe-area padding) plus a nav sheet for the rest; content padding
  20px/16px/96px.
- Vertical rhythm: 20–24px between blocks, 16px between cards, more space
  above a heading than below it.

## Content and copy rules

- Thai first. Product terms stay English (Zero Click, Analytics, MobiLocate,
  Webhooks, A/B Testing).
- States are named, not implied: ใช้งาน / รอตรวจ / หมดอายุ.
- Unknown data is `—` or "ไม่ทราบ" — never a fabricated value.
- Errors name the problem and the recovery ("โหลดไม่สำเร็จ" + "ลองใหม่").
- No em-dashes in UI copy; use a space or a comma instead.

## Migration path for the remaining admin pages

Migration is complete. Every admin page now ships the shared shell
(`static/js/shell.js` + `static/css/app.css`): `campaigns`, `templates`,
`photos`, `zero-click`, `mobilocate`, `analytics`, `users`, `webhooks`,
`settings`, `ab-test`, plus `auth/register` and the public `mobilocate/tracking`
page. The React SPA (`web/`, served at `/app/*`) is the production admin UI;
the legacy HTML pages remain as a fallback and for direct POSTs.

To bring any future page over:

1. Add the shared head block (theme-color, viewport-fit=cover, manifest,
   Noto Sans Thai, `/static/css/app.css`) and `<script src="/static/js/shell.js">`
   + `SB.renderShell('<key>')` at the top of `<body>`.
2. Wrap content in `<main class="main">` with `.page-head` / `.page-sub` /
   `.page-actions`.
3. Use `.panel`, `.table`, `.pill`, `.btn`, `.form-grid` classes; keep
   `--green-action` for text and `--green-brand` for fills only.
4. Keep each page's existing JS contracts (cookie auth via `SB.api()`,
   same-origin fetch); only markup and classes change.
5. Re-run `impeccable detect` and the first-viewport check before shipping.

## Verification hooks

- `impeccable detect` on the two shipped files: **0 findings**.
- `impeccable first-viewport` (1440×900 and 390×844): thesis visible, primary
  action inside the fold and answering a click, no dead empty stretches.
- Inline JS passes `node --check`.
- Deployed pages verified over the real domain (`https://id-verifyth.com`).
