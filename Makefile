.PHONY: help db db-down dev-back dev-front test build

help: ## List the available commands
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "  %-10s %s\n", $$1, $$2}'

db: ## Start the local PostgreSQL in the background
	docker compose up -d db

db-down: ## Stop the local PostgreSQL
	docker compose down

dev-back: ## Run the Go API on :8080
	cd backend && go run ./cmd/server

dev-front: ## Run Vite with hot reload on :5173 (proxies /api to :8080)
	cd frontend && npm run dev

test: ## Run the backend tests
	cd backend && go test ./...

build: ## Build the frontend and the Go binary
	cd frontend && npm ci && npm run build
	cd backend && go build -o bin/server ./cmd/server
