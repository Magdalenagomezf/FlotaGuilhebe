# Password to enter the app in local development only.
APP_PASSWORD ?= flota
TEST_DATABASE_URL ?= postgres://flota:flota@localhost:5433/postgres?sslmode=disable

.PHONY: help db db-down migrate migrate-down migrate-status sqlc lint dev-back dev-front test build docker

help: ## List the available commands
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "  %-10s %s\n", $$1, $$2}'

db: ## Start the local PostgreSQL in the background
	docker compose up -d db

db-down: ## Stop the local PostgreSQL
	docker compose down

migrate: ## Apply pending database migrations
	cd backend && go run ./cmd/migrate up

migrate-down: ## Roll back the last database migration
	cd backend && go run ./cmd/migrate down

migrate-status: ## Show which migrations are applied
	cd backend && go run ./cmd/migrate status

sqlc: ## Regenerate Go code from backend/db/queries (runs sqlc in Docker)
	docker run --rm -v "$(CURDIR)/backend:/src" -w /src sqlc/sqlc:1.31.1 generate

lint: ## Lint the Go code (runs golangci-lint in Docker)
	docker run --rm -v "$(CURDIR)/backend:/app" -w /app golangci/golangci-lint:v2.16.0 golangci-lint run ./...

dev-back: ## Run the Go API on :8080
	cd backend && APP_PASSWORD="$(APP_PASSWORD)" go run ./cmd/server

dev-front: ## Run Vite with hot reload on :5173 (proxies /api to :8080)
	cd frontend && npm run dev

test: ## Run backend (including database integration) and frontend tests
	cd backend && TEST_DATABASE_URL="$(TEST_DATABASE_URL)" go test ./...
	cd frontend && npm test

build: ## Build the frontend, embed it and build the Go binary
	cd frontend && npm ci && npm run build
	find backend/web/dist -mindepth 1 ! -name .gitkeep -delete
	cp -r frontend/dist/. backend/web/dist/
	cd backend && go build -o bin/server ./cmd/server

docker: ## Build the production Docker image
	docker build -t flota-guilhebe .
