# ============================================
# Spider-BOT v5 — Dockerfile (Production)
# ============================================

# ---- Build Stage ----
FROM golang:1.26-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /app

# Dependencies first for layer caching. The module cache is populated from
# go.sum; the build itself stays read-only so go.mod cannot drift by accident.
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build with CGO disabled, stripped binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -mod=readonly -trimpath -ldflags="-s -w" -o /app/spider-bot ./cmd/server/

# ---- Runtime Stage ----
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata curl

ENV TZ=Asia/Bangkok

# Create non-root user
RUN addgroup -g 1001 -S spider-bot && \
    adduser -u 1001 -S spider-bot -G spider-bot

WORKDIR /app

# Copy binary
COPY --from=builder --chown=spider-bot:spider-bot /app/spider-bot .

# Copy templates & static assets
COPY --from=builder --chown=spider-bot:spider-bot /app/templates ./templates
COPY --from=builder --chown=spider-bot:spider-bot /app/static ./static

# Writable runtime directories (uploads + camera captures live here)
RUN mkdir -p /app/data/uploads /app/data/photos && \
    chown -R spider-bot:spider-bot /app/data

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=15s --retries=3 \
    CMD curl -fsS http://localhost:8080/health || exit 1

EXPOSE 8080

USER spider-bot

CMD ["./spider-bot"]
