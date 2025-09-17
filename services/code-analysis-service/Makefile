# Code Analysis Service Makefile

.PHONY: help build run test clean migrate

SERVICE_NAME := code-analysis-service
BINARY_NAME := code-analysis-service
BUILD_DIR := build
MIGRATIONS_DIR := migrations

help:
	@echo "Code Analysis Service commands:"
	@echo "  build     - Build the service binary"
	@echo "  run       - Run the service locally"
	@echo "  test      - Run tests"
	@echo "  clean     - Clean build artifacts"
	@echo "  migrate   - Run database migrations"
	@echo "  docker    - Build Docker image"
	@echo "  deps      - Install dependencies"

build:
	@echo "Building $(SERVICE_NAME)..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/$(SERVICE_NAME)
	@echo "Build complete: $(BUILD_DIR)/$(BINARY_NAME)"

run:
	@echo "Running $(SERVICE_NAME)..."
	@if [ ! -f .env ]; then \
		echo "Creating .env file from example..."; \
		cp ../../env.example .env; \
	fi
	go run ./cmd/$(SERVICE_NAME)

test:
	@echo "Running tests for $(SERVICE_NAME)..."
	go test -v ./...

test-coverage:
	@echo "Running tests with coverage for $(SERVICE_NAME)..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

clean:
	@echo "Cleaning $(SERVICE_NAME)..."
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html
	go clean ./...

migrate:
	@echo "Running migrations for $(SERVICE_NAME)..."
	@if [ ! -d $(MIGRATIONS_DIR) ]; then \
		echo "No migrations directory found"; \
		exit 1; \
	fi
	@echo "Migrations would be run here (implementation needed)"

docker:
	@echo "Building Docker image for $(SERVICE_NAME)..."
	docker build -t ai-code-review-$(SERVICE_NAME):latest .

deps:
	@echo "Installing dependencies for $(SERVICE_NAME)..."
	go mod download
	go mod tidy

lint:
	@echo "Running linter for $(SERVICE_NAME)..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not found, skipping linting"; \
	fi

fmt:
	@echo "Formatting code for $(SERVICE_NAME)..."
	go fmt ./...

vet:
	@echo "Running go vet for $(SERVICE_NAME)..."
	go vet ./...

dev:
	@echo "Starting $(SERVICE_NAME) in development mode..."
	@if [ ! -f .env ]; then \
		echo "Creating .env file from example..."; \
		cp ../../env.example .env; \
	fi
	air

install-tools:
	@echo "Installing development tools..."
	go install github.com/cosmtrek/air@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
