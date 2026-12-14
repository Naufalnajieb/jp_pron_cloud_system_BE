FROM golang:1.27.5-alpine3.25 AS builder

WORKDIR /src

RUN apk add --no-cache ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG APP_PATH

RUN test -n "${APP_PATH}" && \
    CGO_ENABLED=0 GOOS=linux \
    go build -trimpath -ldflags="-s -w" \
    -o /out/app "${APP_PATH}"

FROM alpine:3.25

RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -S app && \
    adduser -S -G app app && \
    mkdir -p /app/db && \
    chown -R app:app /app

WORKDIR /app

COPY --from=builder /out/app /usr/local/bin/app

# Image hanya membutuhkan migration dan SQL seed.
# Dataset serta file review tidak dibawa ke runtime.
COPY --from=builder --chown=app:app /src/db/migrations /app/db/migrations
COPY --from=builder --chown=app:app /src/db/seeds /app/db/seeds

ENV TZ=Asia/Jakarta

USER app

ENTRYPOINT ["/usr/local/bin/app"]