# ============================================
# Spider-BOT v5 — Dockerfile (Production)
# ============================================
# Three stages:
#   1. web    builds the SPA (React/Vite) into internal/webui/dist
#   2. builder compiles the Go binary, which embeds that dist via go:embed
#   3. runtime is a tiny Alpine image with a single Go binary — no Node at runtime
# ============================================

# ---- Stage 1: SPA build ----
FROM node:22-alpine AS web

WORKDIR /web

# Dependencies first for layer caching; `npm ci` requires the lockfile.
COPY web/package.json web/package-lock.json ./
RUN npm ci

# Vite writes straight into internal/webui/dist (see web/vite.config.ts), so the
# source tree is laid out the same way here.
COPY web/ ./
RUN npm run build

# ---- Stage 2: Go build ----
FROM golang:1.26-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /app

# Dependencies first for layer caching. The module cache is populated from
# go.sum; the build itself stays read-only so go.mod cannot drift by accident.
COPY go.mod go.sum ./
RUN go mod download

# Copy the whole source tree first (it contains the committed placeholder
# index.html that keeps `go build` working), THEN overlay the real SPA build so
# the placeholder is replaced.
COPY . .

COPY --from=web /internal/webui/dist ./internal/webui/dist

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -mod=readonly -trimpath -ldflags="-s -w" -o /app/spider-bot ./cmd/server/

# ---- Stage 3: Runtime ----
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata curl

ENV TZ=Asia/Bangkok

# Create non-root user
RUN addgroup -g 1001 -S spider-bot && \
    adduser -u 1001 -S spider-bot -G spider-bot

WORKDIR /app

# Copy binary
COPY --from=builder --chown=spider-bot:spider-bot /app/spider-bot .

# Copy templates & static assets (the SPA is inside the binary)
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
