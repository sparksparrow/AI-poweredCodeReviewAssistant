# AI-Powered Code Review Assistant

A comprehensive microservices-based AI code review platform that provides intelligent code analysis, automated reviews, and collaborative feedback tools.

## Architecture

The system consists of 5 microservices:

- **API Gateway**: Authentication, routing, rate limiting
- **Code Analysis Service**: LLM integration, code analysis
- **User Service**: User management, roles
- **Notification Service**: Kafka consumer, notifications
- **Frontend**: Angular application

## Infrastructure

- **PostgreSQL**: Primary database
- **Redis**: Caching and session storage
- **Kafka**: Message streaming
- **OpenSearch**: Search and analytics
- **Ollama**: Local LLM inference

## Prerequisites

- Docker and Docker Compose
- Go 1.21+
- Node.js 18+
- Angular CLI

## Quick Start

1. Clone the repository:
```bash
git clone <repository-url>
cd ai-code-review-assistant
```

2. Start the infrastructure:
```bash
docker-compose up -d
```

3. Set up environment variables:
```bash
cp .env.example .env
# Edit .env with your configuration
```

4. Build and run all services:
```bash
make build-all
make run-all
```

5. Access the application:
- Frontend: http://localhost:4200
- API Gateway: http://localhost:8080
- API Documentation: http://localhost:8080/docs

## Development

### Individual Service Setup

Each service has its own Makefile with common commands:

```bash
# Build service
make -C services/api-gateway build

# Run service
make -C services/api-gateway run

# Test service
make -C services/api-gateway test

# Generate API documentation
make -C services/api-gateway docs
```

### Database Migrations

Run migrations for all services:
```bash
make migrate-all
```

Or for individual services:
```bash
make -C services/user-service migrate
```

### Code Generation

Generate protobuf files and API clients:
```bash
make generate
```

## API Documentation

API documentation is available at:
- API Gateway: http://localhost:8080/docs
- User Service: http://localhost:8081/docs
- Code Analysis Service: http://localhost:8082/docs
- Notification Service: http://localhost:8083/docs

## Testing

Run all tests:
```bash
make test-all
```

Run tests for specific service:
```bash
make -C services/api-gateway test
```

## Monitoring

- Prometheus metrics available at `/metrics` on each service
- Grafana dashboard: http://localhost:3000
- Jaeger tracing: http://localhost:16686

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

MIT License - see LICENSE file for details.
