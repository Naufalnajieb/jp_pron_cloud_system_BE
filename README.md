# Japanese Pronunciation Cloud System

Sistem analisis dan koreksi pelafalan bahasa Jepang untuk pembelajar Indonesia.
Backend menggunakan Go microservices, PostgreSQL, dan Pronunciada sebagai
pronunciation assessment engine.

## Services

| Service | Port | Responsibility |
|---|---:|---|
| Learning Content | 8081 | Japanese learning exercises |
| Practice Session | 8082 | Practice session lifecycle |
| Speech Assessment | 8083 | Audio upload and assessment status |
| Progress | 8084 | User learning progress |
| Speech Worker | - | Asynchronous audio processing |
| Pronunciada | 8765 | Japanese pronunciation scoring |
| PostgreSQL | 5433 (host) | Shared local database |

## Local development

Requirements:

- Go 1.27.5
- Docker Desktop with Docker Compose
- Python 3.14 or compatible runtime for standalone Pronunciada development

Prepare environment:

    copy .env.example .env

Start the complete local stack:

    docker compose --env-file .env -f deploy/local/docker-compose.yml up -d --build

Inspect running containers:

    docker ps

View worker logs:

    docker compose --env-file .env -f deploy/local/docker-compose.yml logs -f speech-worker

View Pronunciada logs:

    docker compose --env-file .env -f deploy/local/docker-compose.yml logs -f pronunciada

Stop the stack without deleting PostgreSQL data:

    docker compose --env-file .env -f deploy/local/docker-compose.yml down

Do not use `down -v` unless the local database volume is intentionally being deleted.

## API endpoints

### Learning Content

- GET /api/v1/exercises
- GET /api/v1/exercises/random
- GET /api/v1/exercises/{id}

### Practice Session

- POST /api/v1/sessions
- GET /api/v1/sessions/{id}
- POST /api/v1/sessions/{id}/complete

### Speech Assessment

- POST /api/v1/assessments
- POST /api/v1/assessments/upload
- GET /api/v1/assessments/{id}

### Progress

- GET /api/v1/progress/{user_id}/summary
- GET /api/v1/progress/{user_id}/history

## Audio storage

Local development:

    AUDIO_STORAGE_DRIVER=local
    AUDIO_STORAGE_LOCAL_DIR=var

AWS deployment:

    AUDIO_STORAGE_DRIVER=s3
    AUDIO_STORAGE_S3_BUCKET=<bucket-name>
    AUDIO_STORAGE_S3_PREFIX=audio
    AWS_REGION=ap-southeast-1

Use IAM roles for AWS credentials in deployed environments.
Do not commit `.env`, audio recordings, or AWS credentials.

## Database migrations

Database migrations and seeds are executed by:

    go run ./cmd/migrate

The Docker Compose stack runs this command before starting application services.

## Testing

Run all Go unit tests:

    go test ./...

Run static analysis:

    go vet ./...