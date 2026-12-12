#!/usr/bin/env bash
#
# Back up everything the platform cannot regenerate: the database and the captured photos.
#
# The photos live in the named volume spider-bot_upload-data, so a database dump alone would
# restore a system whose records point at images that no longer exist. Both are taken, in
# one script, so they are always from the same moment.
#
# Usage:
#   bash tools/backup.sh              # take a backup now
#   bash tools/backup.sh --list       # show what exists
#
# Scheduled with cron; see the header of backup-cron.sh.

set -euo pipefail

cd "$(dirname "$0")/.."

BACKUP_DIR="${BACKUP_DIR:-$HOME/backups}"
KEEP_DAYS="${KEEP_DAYS:-14}"
VOLUME="spider-bot_upload-data"
STAMP="$(date +%Y%m%d-%H%M%S)"

if [ "${1:-}" = "--list" ]; then
  echo "Backups in $BACKUP_DIR:"
  ls -lh "$BACKUP_DIR" 2>/dev/null | grep -E 'db-|photos-' || echo "  none"
  exit 0
fi

mkdir -p "$BACKUP_DIR"

echo "== 1/3 database =="
set -a
# shellcheck disable=SC1091
. ./.env 2>/dev/null || true
set +a

DB_FILE="$BACKUP_DIR/db-$STAMP.sql.gz"
if PGPASSWORD="${DB_PASSWORD:-}" pg_dump \
      -h 127.0.0.1 -U "${DB_USER:-spider}" -d "${DB_NAME:-spiderbot}" \
      --no-owner --no-acl 2>/dev/null | gzip > "$DB_FILE"; then
  echo "   $(du -h "$DB_FILE" | cut -f1)  $DB_FILE"
else
  # A failed dump must not leave a truncated file that looks like a backup.
  rm -f "$DB_FILE"
  echo "   FAILED — database credentials in .env may be wrong" >&2
  exit 1
fi

echo "== 2/3 photos =="
PHOTO_FILE="$BACKUP_DIR/photos-$STAMP.tar.gz"
if docker run --rm -v "$VOLUME":/data:ro -v "$BACKUP_DIR":/out alpine \
     sh -c "cd /data && tar czf /out/photos-$STAMP.tar.gz ." 2>/dev/null; then
  COUNT=$(docker run --rm -v "$VOLUME":/data:ro alpine \
            sh -c 'find /data/photos -type f 2>/dev/null | wc -l')
  echo "   $(du -h "$PHOTO_FILE" | cut -f1)  $PHOTO_FILE  ($COUNT files)"
else
  echo "   FAILED — volume $VOLUME not readable" >&2
  exit 1
fi

echo "== 3/3 retention =="
# Keep two weeks by default: long enough to notice a problem, short enough that a small
# disk is not filled by evidence nobody will look at.
REMOVED=$(find "$BACKUP_DIR" -maxdepth 1 \( -name 'db-*.sql.gz' -o -name 'photos-*.tar.gz' \) \
            -mtime "+$KEEP_DAYS" -print -delete | wc -l)
echo "   removed $REMOVED file(s) older than $KEEP_DAYS days"

echo
echo "done: db=$(basename "$DB_FILE") photos=$(basename "$PHOTO_FILE")"
