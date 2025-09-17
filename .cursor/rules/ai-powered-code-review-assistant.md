# Go Microservices Project Rules

## Language and Version Requirements
- Use Go 1.21 or higher
- Follow standard Go project structure with cmd/, internal/, pkg/, api/, configs/, deployments/ directories
- Use go.mod for dependency management
- Maintain go.sum for dependency integrity

## Code Style and Conventions
- Follow Go naming conventions:
  - Use camelCase for unexported functions and variables
  - Use PascalCase for exported functions, types, and variables
  - Use short, descriptive names
  - Avoid abbreviations unless they're widely understood
- Use idiomatic Go patterns:
  - Prefer composition over inheritance
  - Use interfaces for abstraction
  - Implement proper error handling with custom error types
  - Use context.Context for request handling and cancellation
- Write comprehensive comments for all exported functions, types, and packages
- Use godoc format for documentation

## Framework and Libraries
- Use Gin framework for HTTP services
- Use GORM v2 for database operations with proper tags
- Use logrus for structured logging
- Use viper for configuration management
- Use go-playground/validator for input validation
- Use swaggo/swag for Swagger documentation generation

## Project Structure
```
project/
├── cmd/                    # Application entry points
│   └── server/
│       └── main.go
├── internal/               # Private application code
│   ├── config/            # Configuration
│   ├── handlers/          # HTTP handlers
│   ├── middleware/        # HTTP middleware
│   ├── models/            # Database models
│   ├── services/          # Business logic
│   ├── repositories/      # Data access layer
│   └── utils/             # Internal utilities
├── pkg/                   # Public library code
├── api/                   # API definitions
│   └── docs/             # Swagger documentation
├── configs/               # Configuration files
├── deployments/           # Docker and deployment configs
├── scripts/               # Build and deployment scripts
├── go.mod
├── go.sum
├── Dockerfile
└── docker-compose.yml
```

## Database and Models
- All database models must have proper GORM tags:
  - Use `gorm:"primaryKey"` for primary keys
  - Use `gorm:"column:name"` for custom column names
  - Use `gorm:"index"` for indexes
  - Use `gorm:"uniqueIndex"` for unique constraints
  - Use `gorm:"not null"` for required fields
  - Use `gorm:"default:value"` for default values
- Implement proper model relationships with GORM
- Use database migrations for schema changes
- Always use transactions for multi-table operations

## Error Handling
- Create custom error types for different error categories
- Use error wrapping with fmt.Errorf and errors.Is/As
- Return meaningful error messages
- Log errors with appropriate levels
- Use HTTP status codes correctly:
  - 200 OK for successful GET requests
  - 201 Created for successful POST requests
  - 400 Bad Request for client errors
  - 401 Unauthorized for authentication failures
  - 403 Forbidden for authorization failures
  - 404 Not Found for missing resources
  - 500 Internal Server Error for server errors

## Dependency Injection
- Use dependency injection pattern for services
- Create interfaces for all services to improve testability
- Use constructor functions for service initialization
- Pass dependencies through constructors, not global variables
- Use context.Context to pass request-scoped data

## Middleware Implementation
- Implement authentication middleware using JWT or similar
- Create logging middleware for request/response logging
- Implement CORS middleware for cross-origin requests
- Add rate limiting middleware for API protection
- Create recovery middleware for panic handling
- Use middleware chaining with Gin

## Configuration Management
- Use environment variables for all configuration
- Use viper for configuration loading and management
- Create configuration structs with proper validation
- Support multiple environments (dev, staging, prod)
- Use .env files for local development
- Never commit sensitive configuration to version control

## API Design
- Follow RESTful API design principles
- Use proper HTTP methods (GET, POST, PUT, DELETE, PATCH)
- Use consistent URL patterns (/api/v1/resource)
- Implement proper pagination for list endpoints
- Use query parameters for filtering and sorting
- Return consistent JSON response formats
- Implement proper API versioning

## Logging
- Use structured logging with logrus
- Include request ID in all log entries
- Log at appropriate levels (DEBUG, INFO, WARN, ERROR, FATAL)
- Include relevant context in log messages
- Use consistent log format across all services
- Implement log rotation and retention policies

## Validation
- Use go-playground/validator for input validation
- Create custom validation rules when needed
- Validate all incoming requests
- Return clear validation error messages
- Use struct tags for validation rules

## Testing
- Write unit tests for all business logic
- Use interfaces for better testability
- Mock external dependencies in tests
- Achieve high test coverage (>80%)
- Use table-driven tests for multiple scenarios
- Write integration tests for API endpoints
- Use testify/assert for assertions

## Context Usage
- Always use context.Context for request handling
- Pass context through all function calls
- Use context for cancellation and timeouts
- Implement proper context propagation
- Use context.WithTimeout for external service calls
- Handle context cancellation gracefully

## Graceful Shutdown
- Implement graceful shutdown for all services
- Handle SIGTERM and SIGINT signals
- Close database connections properly
- Wait for ongoing requests to complete
- Use sync.WaitGroup for goroutine management
- Implement shutdown timeout

## Docker Best Practices
- Use multi-stage builds for smaller images
- Use .dockerignore to exclude unnecessary files
- Use specific version tags, not 'latest'
- Run as non-root user in containers
- Use health checks in Dockerfile
- Optimize layer caching
- Use alpine-based images when possible

## Swagger Documentation
- Generate Swagger documentation for all APIs
- Use proper annotations in handler functions
- Include request/response examples
- Document all error responses
- Keep documentation up to date
- Use swaggo/swag for automatic generation

## Security
- Implement proper authentication and authorization
- Use HTTPS in production
- Validate all inputs
- Implement rate limiting
- Use secure headers
- Sanitize user inputs
- Implement proper CORS policies

## Performance
- Use connection pooling for databases
- Implement caching where appropriate
- Use goroutines for concurrent operations
- Optimize database queries
- Use proper indexing
- Monitor performance metrics

## Code Organization
- Keep functions small and focused
- Use meaningful variable and function names
- Avoid deep nesting
- Use early returns to reduce complexity
- Group related functionality together
- Keep packages focused and cohesive

## Git and Version Control
- Use meaningful commit messages
- Create feature branches for new development
- Use pull requests for code review
- Keep commits atomic and focused
- Use conventional commit format
- Tag releases properly

## Monitoring and Observability
- Implement health check endpoints
- Use structured logging for monitoring
- Implement metrics collection
- Use distributed tracing
- Monitor application performance
- Set up alerting for critical issues

## Documentation
- Maintain README.md with setup instructions
- Document API endpoints with examples
- Keep architecture documentation updated
- Document deployment procedures
- Include troubleshooting guides
- Document environment variables

## Code Review Guidelines
- Review for security vulnerabilities
- Check for proper error handling
- Verify test coverage
- Ensure proper logging
- Check for performance issues
- Validate configuration management
- Review Docker and deployment configs
