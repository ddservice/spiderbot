# Spider-BOT v5 — Makefile
# ============================================
# Targets that actually exist in this repo. Schema changes are applied by the
# application itself (database.AutoMigrate) — there is no separate migrations
# directory and no seed script.

APP_NAME = spider-bot
APP_VERSION = 5.0.0
GO = go
GOFMT = gofmt
BINARY = bin/$(APP_NAME)

LDFLAGS = -ldflags "-s -w -X main.Version=$(APP_VERSION)"

.PHONY: all
all: build

## Build ------------------------------------------------------------------

.PHONY: build
build:
	@echo "==> Building $(APP_NAME) v$(APP_VERSION)..."
	@mkdir -p bin
	$(GO) build $(LDFLAGS) -o $(BINARY) ./cmd/server/
	@echo "==> Build complete: $(BINARY)"

.PHONY: build-race
build-race:
	@mkdir -p bin
	$(GO) build -race -o $(BINARY) ./cmd/server/

.PHONY: run
run:
	@echo "==> Running $(APP_NAME) (reads .env)..."
	$(GO) run ./cmd/server/

## Quality ----------------------------------------------------------------

.PHONY: test
test:
	$(GO) test -count=1 -race ./...

.PHONY: test-cover
test-cover:
	$(GO) test -count=1 -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "==> coverage.html"

.PHONY: vet
vet:
	$(GO) vet ./...

.PHONY: fmt
fmt:
	$(GOFMT) -s -w ./cmd ./internal

.PHONY: fmt-check
fmt-check:
	@files="$$(gofmt -l ./cmd ./internal)"; \
	if [ -n "$$files" ]; then echo "needs gofmt:"; echo "$$files"; exit 1; fi

.PHONY: check
check: fmt-check vet test
	@echo "==> all checks passed"

.PHONY: tidy
tidy:
	$(GO) mod tidy

## Assets -----------------------------------------------------------------

.PHONY: assets
assets:
	python tools/gen_assets.py

## Runtime helpers --------------------------------------------------------

.PHONY: health
health:
	@curl -fsS http://localhost:8080/health

.PHONY: clean
clean:
	@echo "==> Cleaning..."
	rm -rf bin coverage.out coverage.html $(APP_NAME) server.exe
	$(GO) clean

## Docker -----------------------------------------------------------------

.PHONY: docker-build
docker-build:
	docker compose build

.PHONY: docker-up
docker-up:
	docker compose up -d

.PHONY: docker-down
docker-down:
	docker compose down

.PHONY: docker-logs
docker-logs:
	docker compose logs -f app

## Help -------------------------------------------------------------------

.PHONY: help
help:
	@echo "Spider-BOT v$(APP_VERSION) — make targets"
	@echo ""
	@echo "  build / build-race / run"
	@echo "  test / test-cover / vet / fmt / fmt-check / check / tidy"
	@echo "  assets          regenerate PWA icons + demo photos"
	@echo "  health          curl the local health endpoint"
	@echo "  clean           remove build artifacts"
	@echo "  docker-build / docker-up / docker-down / docker-logs"
