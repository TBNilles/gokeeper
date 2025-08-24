# GoKeeper Makefile

.PHONY: help build run test clean docker docker-compose dev fmt lint tidy

# Default target
help:
	@echo "GoKeeper - Authentication Wrapper"
	@echo ""
	@echo "Available targets:"
	@echo "  build          - Build the GoKeeper binary"
	@echo "  run            - Run GoKeeper with mock auth service"
	@echo "  run-keycloak   - Run GoKeeper with Keycloak (requires setup)"
	@echo "  test           - Run all tests"
	@echo "  test-coverage  - Run tests with coverage report"
	@echo "  bench          - Run benchmark tests"
	@echo "  clean          - Clean build artifacts"
	@echo "  docker         - Build Docker image"
	@echo "  docker-compose - Start with Docker Compose"
	@echo "  dev            - Start development environment"
	@echo "  fmt            - Format Go code"
	@echo "  lint           - Run linter"
	@echo "  tidy           - Tidy Go modules"
	@echo "  deps           - Install dependencies"

# Build the binary
build:
	@echo "Building GoKeeper..."
	@go build -o bin/gokeeper ./main.go
	@echo "Build complete: bin/gokeeper"

# Run with mock auth service (development)
run:
	@echo "Starting GoKeeper with mock auth service..."
	@DEBUG=true go run main.go

# Run with Keycloak (production-like)
run-keycloak:
	@echo "Starting GoKeeper with Keycloak..."
	@KEYCLOAK_URL=http://localhost:8080 \
	 KEYCLOAK_REALM=gokeeper \
	 KEYCLOAK_CLIENT_ID=gokeeper-app \
	 KEYCLOAK_CLIENT_SECRET=gokeeper-secret \
	 DEBUG=true \
	 go run main.go

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run benchmark tests
bench:
	@echo "Running benchmarks..."
	@go test -bench=. -benchmem ./...

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@go clean ./...

# Build Docker image
docker:
	@echo "Building Docker image..."
	@docker build -t gokeeper:latest .

# Start with Docker Compose
docker-compose:
	@echo "Starting with Docker Compose..."
	@docker-compose up --build

# Start development environment with Keycloak
dev:
	@echo "Starting development environment..."
	@docker-compose up -d keycloak
	@echo "Waiting for Keycloak to start..."
	@sleep 30
	@echo "Starting GoKeeper..."
	@make run-keycloak

# Format Go code
fmt:
	@echo "Formatting Go code..."
	@go fmt ./...

# Run linter
lint:
	@echo "Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed. Installing..."; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
		golangci-lint run; \
	fi

# Tidy Go modules
tidy:
	@echo "Tidying Go modules..."
	@go mod tidy

# Install dependencies
deps:
	@echo "Installing dependencies..."
	@go mod download

# Development setup
setup-dev: deps
	@echo "Setting up development environment..."
	@if [ ! -f .env ]; then cp .env.example .env; fi
	@echo "Development setup complete!"
	@echo "1. Edit .env file with your configuration"
	@echo "2. Run 'make dev' to start with Keycloak"
	@echo "3. Or run 'make run' for mock authentication"

# Production build
build-prod:
	@echo "Building for production..."
	@CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags '-w -s' -o bin/gokeeper ./main.go

# Install to system (requires sudo on Linux/macOS)
install: build-prod
	@echo "Installing GoKeeper to /usr/local/bin..."
	@sudo cp bin/gokeeper /usr/local/bin/
	@echo "GoKeeper installed successfully"

# Uninstall from system
uninstall:
	@echo "Removing GoKeeper from /usr/local/bin..."
	@sudo rm -f /usr/local/bin/gokeeper
	@echo "GoKeeper uninstalled successfully"

# Generate API documentation
docs:
	@echo "Generating API documentation..."
	@if command -v swag >/dev/null 2>&1; then \
		swag init -g main.go; \
	else \
		echo "swag not installed. Install with: go install github.com/swaggo/swag/cmd/swag@latest"; \
	fi

# Run security scan
security:
	@echo "Running security scan..."
	@if command -v gosec >/dev/null 2>&1; then \
		gosec ./...; \
	else \
		echo "gosec not installed. Installing..."; \
		go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest; \
		gosec ./...; \
	fi

# Performance profiling
profile:
	@echo "Starting GoKeeper with profiling..."
	@DEBUG=true ENABLE_PPROF=true go run main.go

# Database setup for production (PostgreSQL)
setup-db:
	@echo "Setting up PostgreSQL database..."
	@docker run --name gokeeper-postgres -e POSTGRES_PASSWORD=password -e POSTGRES_DB=keycloak -e POSTGRES_USER=keycloak -p 5432:5432 -d postgres:15

# Stop database
stop-db:
	@echo "Stopping PostgreSQL database..."
	@docker stop gokeeper-postgres || true
	@docker rm gokeeper-postgres || true

# Full development reset
reset-dev: stop-db clean
	@echo "Resetting development environment..."
	@docker-compose down -v
	@docker system prune -f

# Show logs from Docker Compose
logs:
	@docker-compose logs -f

# Show system info
info:
	@echo "GoKeeper System Information:"
	@echo "Go version: $$(go version)"
	@echo "Docker version: $$(docker --version 2>/dev/null || echo 'Docker not installed')"
	@echo "Docker Compose version: $$(docker-compose --version 2>/dev/null || echo 'Docker Compose not installed')"
	@echo "Current directory: $$(pwd)"
	@echo "Available memory: $$(free -h 2>/dev/null | grep '^Mem:' | awk '{print $$2}' || echo 'Unknown')"

# Backup configuration
backup-config:
	@echo "Backing up configuration..."
	@mkdir -p backups
	@cp .env backups/env-$$(date +%Y%m%d-%H%M%S) 2>/dev/null || echo "No .env file to backup"
	@echo "Configuration backed up to backups/"

# Load testing (requires hey tool)
load-test:
	@echo "Running load test..."
	@if command -v hey >/dev/null 2>&1; then \
		echo "Testing health endpoint..."; \
		hey -n 1000 -c 10 http://localhost:8081/health; \
	else \
		echo "hey not installed. Install with: go install github.com/rakyll/hey@latest"; \
	fi

# Update dependencies
update-deps:
	@echo "Updating dependencies..."
	@go get -u ./...
	@go mod tidy

# Check for vulnerabilities
vuln-check:
	@echo "Checking for vulnerabilities..."
	@if command -v govulncheck >/dev/null 2>&1; then \
		govulncheck ./...; \
	else \
		echo "govulncheck not installed. Installing..."; \
		go install golang.org/x/vuln/cmd/govulncheck@latest; \
		govulncheck ./...; \
	fi
