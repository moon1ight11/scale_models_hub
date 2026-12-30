# syntax=docker/dockerfile:1

FROM golang:1.25-alpine AS builder

WORKDIR /src

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -trimpath \
    -o /out/api ./cmd

FROM alpine:3.20 AS runtime

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app \
    && adduser -S -G app app

WORKDIR /app

COPY --from=builder /out/api /app/api
COPY --from=builder /src/internal/repos/db/migrations /app/migrations

RUN mkdir -p /app/uploads /app/logs \
    && chown -R app:app /app

USER app

EXPOSE 8080

ENV ENV=production \
    BACKEND_PORT=8080 \
    LOG_FILE=/app/logs/app.log \
    UPLOAD_DIR=/app/uploads \
    MIGRATIONS_DIR=/app/migrations

HEALTHCHECK --interval=15s --timeout=5s --start-period=15s --retries=5 \
    CMD wget -qO- http://127.0.0.1:8080/health || exit 1

ENTRYPOINT ["/app/api"]
