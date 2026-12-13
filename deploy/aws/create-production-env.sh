#!/usr/bin/env bash

set -Eeuo pipefail

AWS_REGION="${AWS_REGION:-ap-southeast-1}"
APP_DIR="/opt/jp-pron"
ENV_FILE="${APP_DIR}/.env.production"

get_parameter() {
    local parameter_name="$1"
    local decrypt="${2:-false}"

    if [[ "${decrypt}" == "true" ]]; then
        aws ssm get-parameter \
            --name "${parameter_name}" \
            --with-decryption \
            --query "Parameter.Value" \
            --output text \
            --region "${AWS_REGION}"
    else
        aws ssm get-parameter \
            --name "${parameter_name}" \
            --query "Parameter.Value" \
            --output text \
            --region "${AWS_REGION}"
    fi
}

# Mengambil identitas akun AWS dari IAM role EC2.
AWS_ACCOUNT_ID="$(aws sts get-caller-identity --query Account --output text)"

# Membaca konfigurasi sensitif dari Parameter Store.
POSTGRES_PASSWORD="$(get_parameter "/jp-pron/prod/postgres-password" true)"
COGNITO_USER_POOL_ID="$(get_parameter "/jp-pron/prod/cognito-user-pool-id")"
COGNITO_APP_CLIENT_ID="$(get_parameter "/jp-pron/prod/cognito-app-client-id")"

# Membaca konfigurasi layanan.
AUDIO_STORAGE_S3_BUCKET="$(get_parameter "/jp-pron/prod/audio-bucket")"
API_DOMAIN="$(get_parameter "/jp-pron/prod/api-domain")"
FRONTEND_ORIGIN="$(get_parameter "/jp-pron/prod/frontend-origin")"
ACME_EMAIL="$(get_parameter "/jp-pron/prod/acme-email")"

# Memastikan parameter wajib tersedia.
if [[ -z "${POSTGRES_PASSWORD}" ||
      -z "${COGNITO_USER_POOL_ID}" ||
      -z "${COGNITO_APP_CLIENT_ID}" ||
      -z "${AUDIO_STORAGE_S3_BUCKET}" ||
      -z "${API_DOMAIN}" ||
      -z "${FRONTEND_ORIGIN}" ||
      -z "${ACME_EMAIL}" ]]; then
    echo "One or more production parameters are empty."
    exit 1
fi

mkdir -p "${APP_DIR}"

# Membuat environment file khusus server production.
cat > "${ENV_FILE}" <<EOF
AWS_REGION=${AWS_REGION}
AWS_ACCOUNT_ID=${AWS_ACCOUNT_ID}
ECR_REGISTRY=${AWS_ACCOUNT_ID}.dkr.ecr.${AWS_REGION}.amazonaws.com
IMAGE_TAG=1.0.0

API_DOMAIN=${API_DOMAIN}
FRONTEND_ORIGIN=${FRONTEND_ORIGIN}
ACME_EMAIL=${ACME_EMAIL}

POSTGRES_DB=jp_pron_prod
POSTGRES_USER=jp_app
POSTGRES_PASSWORD=${POSTGRES_PASSWORD}
DATABASE_URL=postgres://jp_app:${POSTGRES_PASSWORD}@postgres:5432/jp_pron_prod?sslmode=disable

COGNITO_USER_POOL_ID=${COGNITO_USER_POOL_ID}
COGNITO_APP_CLIENT_ID=${COGNITO_APP_CLIENT_ID}

AUDIO_STORAGE_S3_BUCKET=${AUDIO_STORAGE_S3_BUCKET}
EOF

chmod 600 "${ENV_FILE}"

echo "Production environment file created."