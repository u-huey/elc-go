#!/bin/sh
set -eu

BASE_DIR="${BASE_DIR:-/var/www/elc-go}"
BACKUP_RETENTION_DAYS="${BACKUP_RETENTION_DAYS:-30}"

ENV_FILE="$BASE_DIR/.env"
R2_ACCESS_KEY_ID=$(grep '^R2_PRIVATE_ACCESS_KEY_ID=' "$ENV_FILE" | cut -d= -f2-)
R2_SECRET_ACCESS_KEY=$(grep '^R2_PRIVATE_SECRET_ACCESS_KEY=' "$ENV_FILE" | cut -d= -f2-)
R2_BUCKET_NAME=$(grep '^R2_PRIVATE_BUCKET_NAME=' "$ENV_FILE" | cut -d= -f2-)
PUBLIC_BUCKET_NAME=$(grep '^R2_BUCKET_NAME=' "$ENV_FILE" | cut -d= -f2-)
R2_ACCOUNT_ID=$(grep '^R2_ACCOUNT_ID=' "$ENV_FILE" | cut -d= -f2-)

if [ -z "$R2_BUCKET_NAME" ] || [ "$R2_BUCKET_NAME" = "$PUBLIC_BUCKET_NAME" ]; then
  echo "backup-postgres: FAILED, R2_PRIVATE_BUCKET_NAME is missing or is the public bucket" >&2
  exit 1
fi

R2_ENDPOINT="https://${R2_ACCOUNT_ID}.r2.cloudflarestorage.com"

BACKUP_DIR="$BASE_DIR/backups"
STAMP=$(date +%Y%m%d-%H%M%S)
FILE="postgres-${STAMP}.dump"

mkdir -p "$BACKUP_DIR"

docker exec elc-postgres pg_dump -U elc -d elc --no-owner --no-privileges -Fc \
  -f "/tmp/${FILE}"
docker cp "elc-postgres:/tmp/${FILE}" "${BACKUP_DIR}/${FILE}"

if ! docker exec elc-postgres pg_restore --list "/tmp/${FILE}" > /dev/null 2>&1; then
  docker exec elc-postgres rm -f "/tmp/${FILE}"
  echo "backup-postgres: FAILED integrity check on ${FILE} — not uploading, not pruning anything" >&2
  exit 1
fi
docker exec elc-postgres rm "/tmp/${FILE}"

docker run --rm \
  -e AWS_ACCESS_KEY_ID="$R2_ACCESS_KEY_ID" \
  -e AWS_SECRET_ACCESS_KEY="$R2_SECRET_ACCESS_KEY" \
  -e AWS_DEFAULT_REGION=auto \
  -v "${BACKUP_DIR}:/backups" \
  amazon/aws-cli s3 cp "/backups/${FILE}" "s3://${R2_BUCKET_NAME}/postgres-backups/${FILE}" \
  --endpoint-url "$R2_ENDPOINT"

find "$BACKUP_DIR" -maxdepth 1 -name 'postgres-*.dump' -mtime "+${BACKUP_RETENTION_DAYS}" -delete

CUTOFF=$(date -d "-${BACKUP_RETENTION_DAYS} days" +%Y%m%d 2>/dev/null || date -v-"${BACKUP_RETENTION_DAYS}"d +%Y%m%d)
docker run --rm \
  -e AWS_ACCESS_KEY_ID="$R2_ACCESS_KEY_ID" \
  -e AWS_SECRET_ACCESS_KEY="$R2_SECRET_ACCESS_KEY" \
  -e AWS_DEFAULT_REGION=auto \
  amazon/aws-cli s3 ls "s3://${R2_BUCKET_NAME}/postgres-backups/" \
  --endpoint-url "$R2_ENDPOINT" \
  | awk '{print $4}' \
  | grep -oE '^postgres-[0-9]{8}-[0-9]{6}\.dump$' \
  | while read -r name; do
      fdate=$(echo "$name" | sed -E 's/postgres-([0-9]{8})-.*/\1/')
      if [ "$fdate" -lt "$CUTOFF" ]; then
        docker run --rm \
          -e AWS_ACCESS_KEY_ID="$R2_ACCESS_KEY_ID" \
          -e AWS_SECRET_ACCESS_KEY="$R2_SECRET_ACCESS_KEY" \
          -e AWS_DEFAULT_REGION=auto \
          amazon/aws-cli s3 rm "s3://${R2_BUCKET_NAME}/postgres-backups/${name}" \
          --endpoint-url "$R2_ENDPOINT"
      fi
    done

echo "backup-postgres: uploaded ${FILE} to r2://${R2_BUCKET_NAME}/postgres-backups/ (retention: ${BACKUP_RETENTION_DAYS}d, integrity-checked)"
