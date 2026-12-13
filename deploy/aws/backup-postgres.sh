#!/usr/bin/env bash

set -Eeuo pipefail

APP_DIR="/opt/jp-pron"
ENV_FILE="${APP_DIR}/.env.production"
COMPOSE_FILE="${APP_DIR}/deploy/aws/docker-compose.production.yml"

# Memastikan environment production tersedia.
if [[ ! -f "${ENV_FILE}" ]]; then
    echo "Production environment file not found."
    exit 1
fi

# Memuat konfigurasi production.
set -a
source "${ENV_FILE}"
set +a

# Memastikan konfigurasi backup tersedia.
if [[ -z "${POSTGRES_USER:-}" ]]; then
    echo "POSTGRES_USER is not configured."
    exit 1
fi

if [[ -z "${POSTGRES_DB:-}" ]]; then
    echo "POSTGRES_DB is not configured."
    exit 1
fi

if [[ -z "${AUDIO_STORAGE_S3_BUCKET:-}" ]]; then
    echo "AUDIO_STORAGE_S3_BUCKET is not configured."
    exit 1
fi

if [[ -z "${AWS_REGION:-}" ]]; then
    echo "AWS_REGION is not configured."
    exit 1
fi

# Membuat nama backup berdasarkan waktu UTC.
BACKUP_NAME="jp-pron-postgres-$(date -u +%Y%m%dT%H%M%SZ).dump"
BACKUP_KEY="backups/postgres/${BACKUP_NAME}"

echo "Starting PostgreSQL backup."

# Mengambil dump database dan mengirimkannya langsung ke S3.
docker compose \
    --env-file "${ENV_FILE}" \
    -f "${COMPOSE_FILE}" \
    exec -T postgres \
    sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc' \
    | aws s3 cp - \
        "s3://${AUDIO_STORAGE_S3_BUCKET}/${BACKUP_KEY}" \
        --region "${AWS_REGION}" \
        --sse AES256 \
        --only-show-errors

echo "PostgreSQL backup completed."
echo "S3 object: s3://${AUDIO_STORAGE_S3_BUCKET}/${BACKUP_KEY}"