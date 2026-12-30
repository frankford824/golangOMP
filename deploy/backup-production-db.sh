#!/usr/bin/env bash
# Create a consistent, compressed pre-deploy MySQL backup on the production
# host. Intended for deploy-on-host.sh and the self-hosted release workflow.
set -euo pipefail

BASE_DIR="/root/ecommerce_ai"
VERSION=""
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
. "$SCRIPT_DIR/retention-lock.sh"

while [ $# -gt 0 ]; do
  case "$1" in
    --base-dir) BASE_DIR="$2"; shift 2 ;;
    --version) VERSION="$2"; shift 2 ;;
    --keep) [[ "$2" == 3 ]] || { echo "Backup retention is fixed at 3" >&2; exit 1; }; shift 2 ;;
    *) echo "Unknown argument: $1" >&2; exit 1 ;;
  esac
done

[ -n "$VERSION" ] || { echo "--version is required" >&2; exit 1; }
[[ "$VERSION" =~ ^v[0-9]+\.[0-9]+$ ]] || { echo "invalid version: $VERSION" >&2; exit 1; }
retention_lock "$BASE_DIR" "$SCRIPT_DIR"
python3 -B "$RETENTION_POLICY" --base-dir "$BASE_DIR" --scope preflight --apply

ENV_FILE="$BASE_DIR/shared/main.env"
[ -f "$ENV_FILE" ] || { echo "missing env: $ENV_FILE" >&2; exit 1; }
command -v mysqldump >/dev/null 2>&1 || { echo "mysqldump is required" >&2; exit 1; }
command -v gzip >/dev/null 2>&1 || { echo "gzip is required" >&2; exit 1; }

set -a
# shellcheck source=/dev/null
. "$ENV_FILE"
set +a

: "${DB_HOST:?DB_HOST is required}"
: "${DB_USER:?DB_USER is required}"
: "${DB_NAME:?DB_NAME is required}"
DB_PORT="${DB_PORT:-3306}"
[[ "$DB_NAME" =~ ^[A-Za-z0-9_-]+$ ]] || { echo "Invalid database name" >&2; exit 1; }

umask 077
timestamp="$(date -u +%Y%m%dT%H%M%SZ)"
backup_root="$BASE_DIR/backups/production-release"
final_path="$backup_root/${timestamp}_${VERSION}_${DB_NAME}.sql.gz"
tmp_path="${final_path}.partial"
[[ "$(realpath -m "$backup_root")" == "$backup_root" ]] || exit 1
mkdir -p "$backup_root"
for path in "$tmp_path" "$final_path" "$final_path.sha256"; do
  [[ ! -e "$path" && ! -L "$path" ]] || { echo "Backup already exists" >&2; exit 1; }
done

cleanup() {
  if [ -f "$tmp_path" ]; then
    rm -f -- "$tmp_path"
  fi
}
trap cleanup EXIT
trap 'exit 1' INT TERM
set -o noclobber

export MYSQL_PWD="${DB_PASS:-}"
mysqldump \
  --single-transaction \
  --quick \
  --hex-blob \
  --triggers \
  --set-gtid-purged=OFF \
  --no-tablespaces \
  --default-character-set=utf8mb4 \
  -h"$DB_HOST" \
  -P"$DB_PORT" \
  -u"$DB_USER" \
  "$DB_NAME" | gzip -1 >"$tmp_path"
unset MYSQL_PWD

[ -s "$tmp_path" ] || { echo "backup is empty" >&2; exit 1; }
python3 -B "$RETENTION_POLICY" --base-dir "$BASE_DIR" --scope backups --apply --seal "$(basename "$final_path")"

printf 'BACKUP_PATH=%s\n' "$final_path"
printf 'BACKUP_SHA256=%s\n' "$(awk '{print $1}' "${final_path}.sha256")"
printf 'BACKUP_BYTES=%s\n' "$(stat -c '%s' "$final_path")"
