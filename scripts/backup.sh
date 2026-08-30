#!/bin/sh
set -eu

umask 077

BACKUP_DIR="${BACKUP_DIR:-/var/backups/otk}"
TIMESTAMP="$(date -u +%Y%m%dT%H%M%SZ)"
TARGET="${BACKUP_DIR}/otk-${TIMESTAMP}.dump"
TEMP="${TARGET}.tmp"

mkdir -p "${BACKUP_DIR}"
trap 'rm -f "${TEMP}"' EXIT HUP INT TERM

if [ -z "${DATABASE_URL:-}" ]; then
  echo "DATABASE_URL is required" >&2
  exit 1
fi

pg_dump \
  --dbname="${DATABASE_URL}" \
  --format=custom \
  --compress=9 \
  --no-owner \
  --no-acl \
  --file="${TEMP}"

pg_restore --list "${TEMP}" >/dev/null
mv "${TEMP}" "${TARGET}"
sha256sum "${TARGET}" >"${TARGET}.sha256"

echo "Backup created: ${TARGET}"
