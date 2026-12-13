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
    mkdir -p /app/var && \
    chown -R app:app /app

WORKDIR /app

COPY --from=builder /out/app /usr/local/bin/app
COPY --chown=app:app db /app/db

ENV TZ=Asia/Jakarta

USER app

ENTRYPOINT ["/usr/local/bin/app"]