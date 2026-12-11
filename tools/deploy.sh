#!/usr/bin/env bash
# ============================================================================
# deploy.sh — production deploy with backup, verification and rollback.
#
# Run on the VPS, from the repo directory (default ~/spider-bot):
#     cd ~/spider-bot && bash tools/deploy.sh
#
# What it does, in order:
#   1. refuse to run with uncommitted local changes (they would be lost)
#   2. back up the database (pg_dump) and tag the current image for rollback
#   3. pull the new code
#   4. build the image (node stage builds the SPA, Go embeds it)
#   5. restart the container and wait for /health
#   6. verify the victim-facing flow through the real domain
#   7. on any failure, put the previous image back
#
# The previous image stays tagged until you delete it, so a rollback is always
# possible even after this script exits.
# ============================================================================
set -Eeuo pipefail

REPO_DIR="${REPO_DIR:-$HOME/spider-bot}"
COMPOSE_FILE="${COMPOSE_FILE:-docker-compose.prod.yml}"
SERVICE="${SERVICE:-app}"
CONTAINER="${CONTAINER:-spider-bot}"
BASE_URL="${BASE_URL:-https://id-verifyth.com}"
APP_PORT="${APP_PORT:-8081}"
BACKUP_DIR="${BACKUP_DIR:-$HOME/backups}"
STAMP="$(date +%Y%m%d-%H%M%S)"

# The image is referenced by a fixed tag in compose, so it must be rebuilt even
# when the tag name does not change.
export COMPOSE_BAKE="${COMPOSE_BAKE:-true}"

say()  { printf '\n\033[1;36m==> %s\033[0m\n' "$*"; }
ok()   { printf '\033[1;32m  ok\033[0m  %s\n' "$*"; }
warn() { printf '\033[1;33m  !! \033[0m %s\n' "$*"; }
die()  { printf '\033[1;31m FAIL \033[0m %s\n' "$*" >&2; exit 1; }

cd "$REPO_DIR" || die "repo not found: $REPO_DIR"
[ -f "$COMPOSE_FILE" ] || die "compose file not found: $COMPOSE_FILE"

# ── 1. clean tree ───────────────────────────────────────────────────────────
say "checking the working tree"
# Untracked files are expected here: docker-compose.prod.yml and .env are
# deployment-local and deliberately absent from the repo.
if [ -n "$(git status --porcelain --untracked-files=no)" ]; then
  git status --short --untracked-files=no
  die "tracked changes present — commit or stash them before deploying"
fi
ok "working tree clean ($(git rev-parse --short HEAD))"

# ── 2. backup + rollback tag ────────────────────────────────────────────────
say "backing up the database"
mkdir -p "$BACKUP_DIR"

# This deployment keeps PostgreSQL on the host, not in a container, so the
# credentials come from the app's .env rather than from compose.
if [ -f .env ]; then
  # shellcheck disable=SC1091
  set -a; . ./.env; set +a
fi
DB_USER="${DB_USER:-spider_bot}"
DB_NAME="${DB_NAME:-spider_bot}"
DB_HOST="${DB_HOST:-127.0.0.1}"
DB_PORT="${DB_PORT:-5432}"

out="$BACKUP_DIR/db-$STAMP.sql.gz"
if command -v pg_dump >/dev/null 2>&1; then
  if PGPASSWORD="${DB_PASSWORD:-}" pg_dump -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" "$DB_NAME" \
       | gzip > "$out" && [ -s "$out" ]; then
    ok "database backed up: $out ($(du -h "$out" | cut -f1))"
  else
    rm -f "$out"
    die "pg_dump failed — stopping before anything changes"
  fi
else
  warn "pg_dump not available on the host; skipping the database backup"
fi

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER}$"; then
  PREV_IMAGE="$(docker inspect -f '{{.Config.Image}}' "$CONTAINER")"
  docker tag "$PREV_IMAGE" "spider-bot-rollback:$STAMP"
  ok "current image tagged spider-bot-rollback:$STAMP ($PREV_IMAGE)"
else
  PREV_IMAGE=""
  warn "container $CONTAINER not running; no rollback tag"
fi

# ── 3. pull ─────────────────────────────────────────────────────────────────
say "pulling the new code"
git fetch --all --prune
BEFORE="$(git rev-parse --short HEAD)"
git pull --ff-only
AFTER="$(git rev-parse --short HEAD)"
ok "$BEFORE -> $AFTER"

if [ "$BEFORE" = "$AFTER" ]; then
  warn "no new commits; rebuilding anyway (harmless)"
fi

# ── 4. build ────────────────────────────────────────────────────────────────
say "building the image (this includes the SPA build stage)"
if ! docker compose -f "$COMPOSE_FILE" build "$SERVICE"; then
  die "image build failed — the old container is still running untouched"
fi
ok "image built"

# ── 5. restart + health ─────────────────────────────────────────────────────
say "restarting the container"
docker compose -f "$COMPOSE_FILE" up -d "$SERVICE"

printf '  waiting for health'
healthy=0
for _ in $(seq 1 40); do
  sleep 2
  if curl -fsS --max-time 3 "http://127.0.0.1:${APP_PORT}/health" >/dev/null 2>&1; then
    healthy=1
    break
  fi
  printf '.'
done
printf '\n'
if [ "$healthy" -ne 1 ]; then
  docker logs --tail 40 "$CONTAINER" 2>&1 || true
  die "container did not become healthy"
fi
ok "health is green"

# ── 6. verify the victim-facing flow ────────────────────────────────────────
say "verifying the public site"
if [ -f tools/prod_verify.py ]; then
  if python3 tools/prod_verify.py "$BASE_URL"; then
    ok "prod_verify passed"
  else
    warn "prod_verify reported failures (see above)"
    VERIFY_FAILED=1
  fi
else
  warn "tools/prod_verify.py not found; skipping"
  VERIFY_FAILED=0
fi

# The embedded SPA is only served when the build stage actually ran.
if curl -fsS --max-time 10 "$BASE_URL/app/" | grep -qi 'id="root"'; then
  ok "/app serves the built SPA"
else
  warn "/app does not look like a built SPA"
  VERIFY_FAILED=1
fi

if curl -fsS --max-time 10 -o /dev/null -w '%{http_code}' "$BASE_URL/admin/dashboard" | grep -qE '30[12378]'; then
  ok "/admin redirects into the SPA"
else
  warn "/admin did not redirect"
  VERIFY_FAILED=1
fi

# ── 7. rollback on failure ──────────────────────────────────────────────────
if [ "${VERIFY_FAILED:-0}" -ne 0 ] && [ -n "$PREV_IMAGE" ]; then
  say "verification failed — rolling back to $PREV_IMAGE"
  docker tag "spider-bot-rollback:$STAMP" "$PREV_IMAGE"
  docker compose -f "$COMPOSE_FILE" up -d "$SERVICE"
  sleep 5
  curl -fsS --max-time 5 "http://127.0.0.1:${APP_PORT}/health" >/dev/null && ok "rolled back, health is green"
  die "deployed image failed verification and was rolled back"
fi

say "done"
cat <<EOF

  commit:   $AFTER
  rollback: docker tag spider-bot-rollback:$STAMP <image> && docker compose -f $COMPOSE_FILE up -d $SERVICE

  Next: check IP + location with a real request
    1. log in at $BASE_URL/app/
    2. open  $BASE_URL/api/debug/whoami
       -> resolved_ip must be YOUR ip, not the VPS / 127.0.0.1
       -> geo.country/city must match where you are
    3. open a campaign link on your phone, allow location, then re-read the report

EOF
