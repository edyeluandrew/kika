.PHONY: help setup web-install web-dev web-build web-lint web-typecheck web-test \
	api-deps api-run api-test api-lint api-build worker-run \
	db-up db-down db-migrate db-migrate-down sqlc \
	compose-up compose-down docker-api-build health ci

ROOT_DIR := $(abspath .)
API_DIR := $(ROOT_DIR)/services/api
WEB_DIR := $(ROOT_DIR)/apps/web
COMPOSE_FILE := $(ROOT_DIR)/infrastructure/compose.yaml

export DATABASE_URL ?= postgres://kika:kika@localhost:5433/kika?sslmode=disable

help:
	@echo "Kika development commands"
	@echo ""
	@echo "  make setup             Copy env examples and install web deps"
	@echo "  make web-install       Install frontend dependencies"
	@echo "  make web-dev           Start Next.js development server"
	@echo "  make web-build         Build frontend for production"
	@echo "  make web-lint          Lint frontend"
	@echo "  make web-typecheck     Typecheck frontend"
	@echo "  make web-test          Run frontend tests"
	@echo "  make api-deps          Download Go module dependencies"
	@echo "  make api-run           Run Go API locally"
	@echo "  make api-test          Run Go tests"
	@echo "  make api-lint          Lint Go code with go vet"
	@echo "  make api-build         Build API binary"
	@echo "  make worker-run        Run worker bootstrap entrypoint"
	@echo "  make db-up             Start local PostgreSQL via Docker Compose"
	@echo "  make db-down           Stop local PostgreSQL"
	@echo "  make db-migrate        Apply SQL migrations"
	@echo "  make db-migrate-down   Rollback last migration"
	@echo "  make sqlc              Generate sqlc code"
	@echo "  make compose-up        Start full local compose stack"
	@echo "  make compose-down      Stop compose stack"
	@echo "  make health            Check /health and /ready"
	@echo "  make docker-api-build  Build API Docker image"
	@echo "  make ci                Run CI checks locally"

setup:
	@test -f "$(API_DIR)/.env" || cp "$(API_DIR)/.env.example" "$(API_DIR)/.env"
	@test -f "$(WEB_DIR)/.env.local" || cp "$(WEB_DIR)/.env.example" "$(WEB_DIR)/.env.local"
	@$(MAKE) web-install

web-install:
	cd "$(WEB_DIR)" && npm install

web-dev:
	cd "$(WEB_DIR)" && npm run dev

web-build:
	cd "$(WEB_DIR)" && npm run build

web-lint:
	cd "$(WEB_DIR)" && npm run lint

web-typecheck:
	cd "$(WEB_DIR)" && npx tsc --noEmit

web-test:
	cd "$(WEB_DIR)" && npm run test

api-deps:
	cd "$(API_DIR)" && go mod tidy

api-run:
	cd "$(API_DIR)" && go run ./cmd/api

api-test:
	cd "$(API_DIR)" && go test ./...

api-lint:
	cd "$(API_DIR)" && go vet ./...

api-build:
	mkdir -p "$(ROOT_DIR)/bin"
	cd "$(API_DIR)" && go build -o "$(ROOT_DIR)/bin/kika-api" ./cmd/api

worker-run:
	cd "$(API_DIR)" && go run ./cmd/worker

db-up:
	docker compose -f "$(COMPOSE_FILE)" up -d postgres

db-down:
	docker compose -f "$(COMPOSE_FILE)" stop postgres

db-migrate:
	@command -v migrate >/dev/null 2>&1 || { echo "Install golang-migrate: https://github.com/golang-migrate/migrate"; exit 1; }
	migrate -path "$(API_DIR)/db/migrations" -database "$(DATABASE_URL)" up

db-migrate-down:
	@command -v migrate >/dev/null 2>&1 || { echo "Install golang-migrate: https://github.com/golang-migrate/migrate"; exit 1; }
	migrate -path "$(API_DIR)/db/migrations" -database "$(DATABASE_URL)" down 1

sqlc:
	@command -v sqlc >/dev/null 2>&1 || { echo "Install sqlc: https://docs.sqlc.dev/"; exit 1; }
	cd "$(API_DIR)/db" && sqlc generate

compose-up:
	docker compose -f "$(COMPOSE_FILE)" up -d --build

compose-down:
	docker compose -f "$(COMPOSE_FILE)" down

docker-api-build:
	docker build -f "$(ROOT_DIR)/infrastructure/docker/api.Dockerfile" -t kika-api:local "$(API_DIR)"

health:
	curl -s http://localhost:8080/health
	@echo
	curl -s http://localhost:8080/ready
	@echo

ci: api-deps api-lint api-test web-install web-lint web-typecheck web-test web-build
