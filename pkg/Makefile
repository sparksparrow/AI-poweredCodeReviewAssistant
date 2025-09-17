# Shared packages Makefile

.PHONY: help build test clean generate

help:
	@echo "Shared packages commands:"
	@echo "  build     - Build all packages"
	@echo "  test      - Run tests for all packages"
	@echo "  clean     - Clean build artifacts"
	@echo "  generate  - Generate protobuf files and API clients"

build:
	@echo "Building shared packages..."
	go build ./...

test:
	@echo "Running tests for shared packages..."
	go test -v ./...

clean:
	@echo "Cleaning shared packages..."
	go clean ./...

generate:
	@echo "Generating protobuf files and API clients..."
	@if command -v protoc >/dev/null 2>&1; then \
		echo "Generating protobuf files..."; \
		protoc --go_out=. --go_opt=paths=source_relative \
			--go-grpc_out=. --go-grpc_opt=paths=source_relative \
			proto/*.proto; \
	else \
		echo "protoc not found, skipping protobuf generation"; \
	fi

deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

lint:
	@echo "Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not found, skipping linting"; \
	fi

fmt:
	@echo "Formatting code..."
	go fmt ./...

vet:
	@echo "Running go vet..."
	go vet ./...
