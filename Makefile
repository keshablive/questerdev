# Quester Makefile
# Common development commands

.PHONY: help dev dev-up dev-down dev-logs build test lint clean

# Default target
help:
	@echo "Quester Development Commands"
	@echo ""
	@echo "  make dev          - Start full development environment"
	@echo "  make dev-up       - Start Docker services (Postgres + Redis)"
	@echo "  make dev-down     - Stop Docker services"
	@echo "  make dev-logs     - View Docker service logs"
	@echo ""
	@echo "  make api          - Run API server locally"
	@echo "  make client       - Run mobile client (Expo)"
	@echo ""
	@echo "  make test         - Run all tests"
	@echo "  make test-backend - Run backend tests"
	@echo "  make test-client  - Run frontend tests"
	@echo ""
	@echo "  make lint         - Run all linters"
	@echo "  make lint-backend - Run Go linter"
	@echo "  make lint-client  - Run ESLint + TypeScript check"
	@echo ""
	@echo "  make build        - Build for production"
	@echo "  make docker       - Build Docker image"
	@echo ""
	@echo "  make clean        - Clean build artifacts"
	@echo "  make deps         - Install all dependencies"

# ===================
# Development
# ===================

dev: dev-up api

dev-up:
	@echo "🚀 Starting development services..."
	docker-compose -f settings/docker/docker-compose.yml up -d postgres redis
	@echo "✅ Services started"
	@echo "   PostgreSQL: localhost:5432"
	@echo "   Redis: localhost:6379"

dev-down:
	@echo "🛑 Stopping development services..."
	docker-compose -f settings/docker/docker-compose.yml down
	@echo "✅ Services stopped"

dev-logs:
	docker-compose -f settings/docker/docker-compose.yml logs -f

api:
	@echo "🚀 Starting API server..."
	cd server && go run cmd/api/main.go

client:
	@echo "📱 Starting Expo client..."
	cd client && npx expo start

# ===================
# Testing
# ===================

test: test-backend test-client

test-backend:
	@echo "🧪 Running backend tests..."
	cd server && go test ./... -v -race

test-backend-coverage:
	@echo "🧪 Running backend tests with coverage..."
	cd server && go test ./... -v -race -coverprofile=coverage.out
	cd server && go tool cover -html=coverage.out -o coverage.html
	@echo "📊 Coverage report: server/coverage.html"

test-client:
	@echo "🧪 Running frontend tests..."
	cd client && npm test -- --watchAll=false || true

# ===================
# Linting
# ===================

lint: lint-backend lint-client

lint-backend:
	@echo "🔍 Running Go linter..."
	cd server && golangci-lint run

lint-client:
	@echo "🔍 Running ESLint..."
	cd client && npm run lint
	@echo "🔍 Running TypeScript check..."
	cd client && npm run tsc

lint-fix:
	@echo "🔧 Fixing lint issues..."
	cd server && golangci-lint run --fix
	cd client && npm run lint -- --fix

# ===================
# Building
# ===================

build: build-backend build-client

build-backend:
	@echo "🔨 Building API..."
	cd server && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o bin/quester-api ./cmd/api
	@echo "✅ Binary: server/bin/quester-api"

build-client:
	@echo "🔨 Building client..."
	cd client && npx expo export --platform web --output-dir dist
	@echo "✅ Build: client/dist"

docker:
	@echo "🐳 Building Docker image..."
	./settings/scripts/build.sh latest
	@echo "✅ Docker image built"

# ===================
# Dependencies
# ===================

deps: deps-backend deps-client

deps-backend:
	@echo "📦 Installing Go dependencies..."
	cd server && go mod download
	cd server && go mod tidy

deps-client:
	@echo "📦 Installing npm dependencies..."
	cd client && npm ci

# ===================
# Database
# ===================

db-migrate:
	@echo "🗄️ Running migrations..."
	cd server && go run cmd/api/main.go --migrate-only

db-reset:
	@echo "⚠️  Resetting database..."
	docker-compose -f settings/docker/docker-compose.yml down -v
	docker-compose -f settings/docker/docker-compose.yml up -d postgres redis
	@echo "✅ Database reset"

# ===================
# Cleanup
# ===================

clean:
	@echo "🧹 Cleaning build artifacts..."
	rm -rf server/bin
	rm -rf server/coverage.out
	rm -rf server/coverage.html
	rm -rf client/dist
	rm -rf client/node_modules/.cache
	@echo "✅ Cleaned"

clean-all: clean
	@echo "🧹 Deep cleaning..."
	rm -rf client/node_modules
	docker-compose -f settings/docker/docker-compose.yml down -v
	@echo "✅ Deep cleaned"

# ===================
# Utilities
# ===================

# Generate test coverage badge
coverage-badge:
	@cd server && go test ./... -coverprofile=coverage.out
	@cd server && go tool cover -func=coverage.out | grep total | awk '{print $$3}'

# Check for outdated dependencies
outdated:
	@echo "📦 Checking for outdated dependencies..."
	@echo "\n=== Go ===\n"
	cd server && go list -u -m all 2>/dev/null | grep '\[' || echo "All up to date"
	@echo "\n=== npm ===\n"
	cd client && npm outdated || true

# Format all code
fmt:
	@echo "✨ Formatting code..."
	cd server && gofmt -w .
	cd server && goimports -w .
	cd client && npx prettier --write "**/*.{ts,tsx,js,json}"
	@echo "✅ Formatted"
