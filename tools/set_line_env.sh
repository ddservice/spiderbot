#!/usr/bin/env bash
# ============================================================================
# set_line_env.sh — write LINE credentials into the app's .env, safely.
#
# Run on the VPS from the repo directory:
#     cd ~/spider-bot && bash tools/set_line_env.sh
#
# Two ways to supply the values:
#   1. export them first (they never enter a command line, so they stay out of
#      shell history and `ps`):
#        export LINE_CHANNEL_ID=... LINE_CHANNEL_SECRET=... LINE_ACCESS_TOKEN=...
#        bash tools/set_line_env.sh
#   2. run it with no environment set and it prompts, input hidden (no echo).
#
# What it does: backs up .env, replaces or appends each key exactly once, shows a
# masked summary, restarts the container, then asks the server whether it now sees
# the channel. It never prints a secret in full.
# ============================================================================
set -Eeuo pipefail

ENV_FILE="${ENV_FILE:-.env}"
SERVICE="${SERVICE:-app}"
COMPOSE_FILE="${COMPOSE_FILE:-docker-compose.prod.yml}"
CONTAINER="${CONTAINER:-spider-bot}"
APP_PORT="${APP_PORT:-8081}"
BASE_URL="${BASE_URL:-https://id-verifyth.com}"

# DRY_RUN=1 writes to a copy and skips the restart, so the values and the resulting
# file can be checked before production is touched.
DRY_RUN="${DRY_RUN:-0}"
if [ "$DRY_RUN" = "1" ]; then
  ENV_FILE="${ENV_FILE}.dryrun"
  cp "${ENV_FILE%.dryrun}" "$ENV_FILE"
fi

say() { printf '\n\033[1;36m==> %s\033[0m\n' "$*"; }
ok()  { printf '\033[1;32m  ok\033[0m  %s\n' "$*"; }
warn(){ printf '\033[1;33m  !! \033[0m %s\n' "$*"; }
die() { printf '\033[1;31m FAIL \033[0m %s\n' "$*" >&2; exit 1; }

[ -f "$ENV_FILE" ] || die ".env not found in $(pwd)"

# ── collect the values ──────────────────────────────────────────────────────
ask() {
  # ask <var-name> <prompt> <required:1|0>
  local var="$1" prompt="$2" required="$3" value=""
  value="$(printenv "$var" 2>/dev/null || true)"

  if [ -z "$value" ]; then
    if [ ! -t 0 ]; then
      # Non-interactive (piped, or run from a tool): never block waiting for a
      # terminal that is not there. Optional values become empty; required ones
      # fail with an instruction instead of hanging.
      if [ "$required" = "1" ]; then
        die "$var is not set and there is no terminal to prompt on. Export it first:
       export $var=..."
      fi
      printf '%s' ""
      return 0
    fi

    printf '%s: ' "$prompt"
    if [ "$required" = "1" ]; then
      read -rs value || true
    else
      read -r value || true
    fi
    printf '\n'
  fi

  if [ "$required" = "1" ] && [ -z "$value" ]; then
    die "$var is required"
  fi
  printf '%s' "$value"
}

say "reading LINE credentials"
CHANNEL_ID="$(ask LINE_CHANNEL_ID '  Channel ID' 1)"
CHANNEL_SECRET="$(ask LINE_CHANNEL_SECRET '  Channel secret (hidden)' 1)"
ACCESS_TOKEN="$(ask LINE_ACCESS_TOKEN '  Channel access token (hidden)' 1)"
LIFF_ID="$(ask LIFF_ID '  LIFF ID (member app, Enter to skip)' 0)"
LIFF_ADMIN_ID="$(ask LIFF_ADMIN_ID '  LIFF ID (admin app, Enter to skip)' 0)"

# ── sanity checks before touching anything ─────────────────────────────────
case "$CHANNEL_ID" in
  *[!0-9]*) die "Channel ID must be digits only (got: ${CHANNEL_ID:0:4}...)" ;;
esac
if [ "${#CHANNEL_SECRET}" -lt 20 ]; then
  die "Channel secret looks too short (${#CHANNEL_SECRET} chars, expected 32)"
fi
if [ "${#ACCESS_TOKEN}" -lt 80 ]; then
  die "Access token looks too short (${#ACCESS_TOKEN} chars, expected ~170)"
fi
case "$ACCESS_TOKEN" in
  *" "*|*$'\n'*) die "Access token contains whitespace — check for a stray copy/paste" ;;
esac

# ── write .env ─────────────────────────────────────────────────────────────
say "updating $ENV_FILE"
cp "$ENV_FILE" "$ENV_FILE.bak-$(date +%Y%m%d-%H%M%S)"
ok "backup written"

# set_kv replaces the key if present (including commented-out) or appends it.
set_kv() {
  local key="$1" value="$2" file="$3"
  [ -n "$value" ] || return 0

  if grep -qE "^[#[:space:]]*${key}=" "$file"; then
    # Use a temp file so a failure cannot leave .env half written.
    awk -v k="$key" -v v="$value" '
      BEGIN { done = 0 }
      {
        if ($0 ~ "^[#[:space:]]*" k "=") {
          if (!done) { print k "=" v; done = 1 }
          next
        }
        print
      }
      END { if (!done) print k "=" v }
    ' "$file" > "$file.tmp"
    mv "$file.tmp" "$file"
  else
    printf '\n%s=%s\n' "$key" "$value" >> "$file"
  fi
}

set_kv LINE_CHANNEL_ID "$CHANNEL_ID" "$ENV_FILE"
set_kv LINE_CHANNEL_SECRET "$CHANNEL_SECRET" "$ENV_FILE"
set_kv LINE_ACCESS_TOKEN "$ACCESS_TOKEN" "$ENV_FILE"
if [ -n "$LIFF_ID" ]; then set_kv LIFF_ID "$LIFF_ID" "$ENV_FILE"; fi
if [ -n "$LIFF_ADMIN_ID" ]; then set_kv LIFF_ADMIN_ID "$LIFF_ADMIN_ID" "$ENV_FILE"; fi
chmod 600 "$ENV_FILE"
ok "written, permissions 600"

# ── masked summary so the operator can spot a paste error ──────────────────
mask() {
  local v="$1" n="${2:-4}"
  if [ "${#v}" -le $((n * 2)) ]; then printf '***'; return; fi
  printf '%s…%s (%d chars)' "${v:0:$n}" "${v: -$n}" "${#v}"
}
printf '\n  LINE_CHANNEL_ID     = %s\n' "$CHANNEL_ID"
printf '  LINE_CHANNEL_SECRET = %s\n' "$(mask "$CHANNEL_SECRET")"
printf '  LINE_ACCESS_TOKEN   = %s\n' "$(mask "$ACCESS_TOKEN" 8)"
[ -n "$LIFF_ID" ] && printf '  LIFF_ID             = %s\n' "$LIFF_ID"
[ -n "$LIFF_ADMIN_ID" ] && printf '  LIFF_ADMIN_ID       = %s\n' "$LIFF_ADMIN_ID"

# ── restart and confirm the server picked it up ────────────────────────────
if [ "$DRY_RUN" = "1" ]; then
  say "dry run: skipping restart"
  echo "  preview written to: $ENV_FILE"
  echo "  masked keys now in the copy:"
  grep -E '^(LINE_CHANNEL_ID|LINE_CHANNEL_SECRET|LINE_ACCESS_TOKEN|LIFF_ID|LIFF_ADMIN_ID)=' "$ENV_FILE" |
    sed -E 's/=(.{0,4}).*/=\1…/'
  echo
  echo "  Re-run without DRY_RUN=1 to apply."
  exit 0
fi

say "restarting $CONTAINER"
docker compose -f "$COMPOSE_FILE" up -d "$SERVICE" >/dev/null

printf '  waiting for health'
for _ in $(seq 1 30); do
  sleep 2
  if curl -fsS --max-time 3 "http://127.0.0.1:${APP_PORT}/health" >/dev/null 2>&1; then
    printf '\n'; ok "health is green"; break
  fi
  printf '.'
done

say "checking what the server reports"
HEALTH="$(curl -fsS --max-time 10 "$BASE_URL/api/line/health" 2>/dev/null || true)"
if [ -z "$HEALTH" ]; then
  # /api/line/health sits behind auth; fall back to the local port with no auth
  HEALTH="$(curl -fsS --max-time 5 "http://127.0.0.1:${APP_PORT}/api/line/health" 2>/dev/null || true)"
fi
printf '  %s\n' "${HEALTH:-<no response>}"

if printf '%s' "$HEALTH" | grep -q '"line_configured":true'; then
  ok "server sees the LINE channel"
else
  warn "server still reports not configured — inspect: docker logs --tail 40 $CONTAINER"
fi

cat <<EOF

  Next, in LINE Developers Console → Messaging API → Webhook settings:
    URL:    $BASE_URL/line/webhook
    Verify: press it (expect success; the endpoint always answers 200)
    Use webhook: ON

  Then add the OA as a friend and send it one message, so the system learns your
  LINE user id (needed before any report can be pushed).

  Rollback the env only:  mv $ENV_FILE.bak-* $ENV_FILE && docker compose -f $COMPOSE_FILE up -d $SERVICE

EOF
