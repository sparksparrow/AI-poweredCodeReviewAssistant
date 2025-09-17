# Root Makefile for AI Code Review Assistant

.PHONY: help build-all run-all test-all clean-all migrate-all generate

# Default target
help:
	@echo "AI Code Review Assistant - Available commands:"
	@echo ""
	@echo "Infrastructure:"
	@echo "  docker-up          - Start all infrastructure services"
	@echo "  docker-down        - Stop all infrastructure services"
	@echo "  docker-logs        - Show logs from all services"
	@echo ""
	@echo "Development:"
	@echo "  build-all          - Build all services"
	@echo "  run-all            - Run all services locally"
	@echo "  test-all           - Run tests for all services"
	@echo "  clean-all          - Clean build artifacts"
	@echo "  generate           - Generate protobuf files and API clients"
	@echo "  migrate-all        - Run database migrations for all services"
	@echo ""
	@echo "Frontend:"
	@echo "  frontend-install   - Install frontend dependencies"
	@echo "  frontend-build     - Build frontend application"
	@echo "  frontend-serve     - Serve frontend application"
	@echo ""
	@echo "Individual Services:"
	@echo "  api-gateway        - API Gateway commands"
	@echo "  user-service       - User Service commands"
	@echo "  code-analysis      - Code Analysis Service commands"
	@echo "  notification       - Notification Service commands"

# Infrastructure commands
docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f

# Development commands
build-all:
	@echo "Building all services..."
	@make -C services/api-gateway build
	@make -C services/user-service build
	@make -C services/code-analysis-service build
	@make -C services/notification-service build

run-all:
	@echo "Starting all services..."
	@make -C services/api-gateway run &
	@make -C services/user-service run &
	@make -C services/code-analysis-service run &
	@make -C services/notification-service run &
	@make frontend-serve

test-all:
	@echo "Running tests for all services..."
	@make -C services/api-gateway test
	@make -C services/user-service test
	@make -C services/code-analysis-service test
	@make -C services/notification-service test

clean-all:
	@echo "Cleaning all services..."
	@make -C services/api-gateway clean
	@make -C services/user-service clean
	@make -C services/code-analysis-service clean
	@make -C services/notification-service clean

generate:
	@echo "Generating protobuf files and API clients..."
	@make -C pkg generate

migrate-all:
	@echo "Running migrations for all services..."
	@make -C services/api-gateway migrate
	@make -C services/user-service migrate
	@make -C services/code-analysis-service migrate
	@make -C services/notification-service migrate

# Frontend commands
frontend-install:
	@echo "Installing frontend dependencies..."
	cd frontend && npm install

frontend-build:
	@echo "Building frontend application..."
	cd frontend && npm run build

frontend-serve:
	@echo "Serving frontend application..."
	cd frontend && npm start

# Individual service commands
api-gateway:
	@make -C services/api-gateway

user-service:
	@make -C services/user-service

code-analysis:
	@make -C services/code-analysis-service

notification:
	@make -C services/notification-service

# Setup commands
setup:
	@echo "Setting up development environment..."
	@cp env.example .env
	@make docker-up
	@sleep 10
	@make migrate-all
	@make frontend-install
	@echo "Setup complete! Run 'make run-all' to start all services."
