package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	// Database
	DatabaseURL string

	// Redis
	RedisURL string

	// Kafka
	KafkaBrokers []string

	// JWT
	JWTSecret string
	JWTExpiry string

	// API Gateway
	APIGatewayPort string
	APIGatewayHost string

	// User Service
	UserServicePort string
	UserServiceHost string

	// Code Analysis Service
	CodeAnalysisServicePort string
	CodeAnalysisServiceHost string
	OllamaURL               string
	OpenAIAPIKey            string

	// Notification Service
	NotificationServicePort string
	NotificationServiceHost string

	// SMTP
	SMTPHost     string
	SMTPPort     string
	SMTPUser     string
	SMTPPassword string

	// OpenSearch
	OpenSearchURL string

	// Rate Limiting
	RateLimitRequests string
	RateLimitWindow   string

	// Logging
	LogLevel  string
	LogFormat string

	// CORS
	CORSAllowedOrigins string
	CORSAllowedMethods string
	CORSAllowedHeaders string

	// Environment
	Environment string
}

func Load() (*Config, error) {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		// .env file is optional, so we don't return the error
	}

	config := &Config{
		// Database
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/ai_code_review?sslmode=disable"),

		// Redis
		RedisURL: getEnv("REDIS_URL", "redis://localhost:6379"),

		// Kafka
		KafkaBrokers: strings.Split(getEnv("KAFKA_BROKERS", "localhost:9092"), ","),

		// JWT
		JWTSecret: getEnv("JWT_SECRET", "your-super-secret-jwt-key-change-this-in-production"),
		JWTExpiry: getEnv("JWT_EXPIRY", "24h"),

		// API Gateway
		APIGatewayPort: getEnv("API_GATEWAY_PORT", "8080"),
		APIGatewayHost: getEnv("API_GATEWAY_HOST", "0.0.0.0"),

		// User Service
		UserServicePort: getEnv("USER_SERVICE_PORT", "8081"),
		UserServiceHost: getEnv("USER_SERVICE_HOST", "0.0.0.0"),

		// Code Analysis Service
		CodeAnalysisServicePort: getEnv("CODE_ANALYSIS_SERVICE_PORT", "8082"),
		CodeAnalysisServiceHost: getEnv("CODE_ANALYSIS_SERVICE_HOST", "0.0.0.0"),
		OllamaURL:               getEnv("OLLAMA_URL", "http://localhost:11434"),
		OpenAIAPIKey:            getEnv("OPENAI_API_KEY", ""),

		// Notification Service
		NotificationServicePort: getEnv("NOTIFICATION_SERVICE_PORT", "8083"),
		NotificationServiceHost: getEnv("NOTIFICATION_SERVICE_HOST", "0.0.0.0"),

		// SMTP
		SMTPHost:     getEnv("SMTP_HOST", ""),
		SMTPPort:     getEnv("SMTP_PORT", "587"),
		SMTPUser:     getEnv("SMTP_USER", ""),
		SMTPPassword: getEnv("SMTP_PASSWORD", ""),

		// OpenSearch
		OpenSearchURL: getEnv("OPENSEARCH_URL", "http://localhost:9200"),

		// Rate Limiting
		RateLimitRequests: getEnv("RATE_LIMIT_REQUESTS", "100"),
		RateLimitWindow:   getEnv("RATE_LIMIT_WINDOW", "1m"),

		// Logging
		LogLevel:  getEnv("LOG_LEVEL", "info"),
		LogFormat: getEnv("LOG_FORMAT", "json"),

		// CORS
		CORSAllowedOrigins: getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:4200,http://localhost:3000"),
		CORSAllowedMethods: getEnv("CORS_ALLOWED_METHODS", "GET,POST,PUT,DELETE,OPTIONS"),
		CORSAllowedHeaders: getEnv("CORS_ALLOWED_HEADERS", "Content-Type,Authorization"),

		// Environment
		Environment: getEnv("ENVIRONMENT", "development"),
	}

	return config, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

// Service-specific config helpers
func (c *Config) GetAPIGatewayAddress() string {
	return c.APIGatewayHost + ":" + c.APIGatewayPort
}

func (c *Config) GetUserServiceAddress() string {
	return c.UserServiceHost + ":" + c.UserServicePort
}

func (c *Config) GetCodeAnalysisServiceAddress() string {
	return c.CodeAnalysisServiceHost + ":" + c.CodeAnalysisServicePort
}

func (c *Config) GetNotificationServiceAddress() string {
	return c.NotificationServiceHost + ":" + c.NotificationServicePort
}

func (c *Config) IsDevelopment() bool {
	return c.Environment == "development"
}

func (c *Config) IsProduction() bool {
	return c.Environment == "production"
}
