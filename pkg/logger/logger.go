package logger

import (
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

var (
	// Global logger instance
	Logger *logrus.Logger
)

func init() {
	Logger = logrus.New()

	// Set default formatter
	Logger.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: time.RFC3339,
	})

	// Set default level
	Logger.SetLevel(logrus.InfoLevel)
}

func InitLogger(logLevel, logFormat string) {
	// Set log level
	switch strings.ToLower(logLevel) {
	case "debug":
		Logger.SetLevel(logrus.DebugLevel)
	case "info":
		Logger.SetLevel(logrus.InfoLevel)
	case "warn", "warning":
		Logger.SetLevel(logrus.WarnLevel)
	case "error":
		Logger.SetLevel(logrus.ErrorLevel)
	case "fatal":
		Logger.SetLevel(logrus.FatalLevel)
	case "panic":
		Logger.SetLevel(logrus.PanicLevel)
	default:
		Logger.SetLevel(logrus.InfoLevel)
	}

	// Set log format
	switch strings.ToLower(logFormat) {
	case "json":
		Logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
		})
	case "text":
		Logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: time.RFC3339,
		})
	default:
		Logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
		})
	}

	// Set output
	Logger.SetOutput(os.Stdout)
}

func WithField(key string, value interface{}) *logrus.Entry {
	return Logger.WithField(key, value)
}

func WithFields(fields logrus.Fields) *logrus.Entry {
	return Logger.WithFields(fields)
}

func WithError(err error) *logrus.Entry {
	return Logger.WithError(err)
}

func Debug(args ...interface{}) {
	Logger.Debug(args...)
}

func Info(args ...interface{}) {
	Logger.Info(args...)
}

func Warn(args ...interface{}) {
	Logger.Warn(args...)
}

func Error(args ...interface{}) {
	Logger.Error(args...)
}

func Fatal(args ...interface{}) {
	Logger.Fatal(args...)
}

func Panic(args ...interface{}) {
	Logger.Panic(args...)
}

// Gin middleware for structured logging
func GinLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// Process request
		c.Next()

		// Calculate latency
		latency := time.Since(start)

		// Get client IP
		clientIP := c.ClientIP()

		// Get method and status
		method := c.Request.Method
		statusCode := c.Writer.Status()

		// Get body size
		bodySize := c.Writer.Size()

		// Get user agent
		userAgent := c.Request.UserAgent()

		// Get user info if available
		userID := ""
		if user, exists := c.Get("user"); exists {
			if claims, ok := user.(interface{ GetUserID() string }); ok {
				userID = claims.GetUserID()
			}
		}

		// Create log entry
		entry := Logger.WithFields(logrus.Fields{
			"status":     statusCode,
			"latency":    latency,
			"client_ip":  clientIP,
			"method":     method,
			"path":       path,
			"query":      raw,
			"body_size":  bodySize,
			"user_agent": userAgent,
			"user_id":    userID,
		})

		// Log based on status code
		switch {
		case statusCode >= 500:
			entry.Error("Server error")
		case statusCode >= 400:
			entry.Warn("Client error")
		default:
			entry.Info("Request completed")
		}
	}
}

// Structured logger for services
type ServiceLogger struct {
	*logrus.Logger
	service string
}

func NewServiceLogger(service string) *ServiceLogger {
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: time.RFC3339,
	})
	logger.SetLevel(Logger.GetLevel())
	logger.SetOutput(Logger.Out)

	return &ServiceLogger{
		Logger:  logger,
		service: service,
	}
}

func (sl *ServiceLogger) WithField(key string, value interface{}) *logrus.Entry {
	return sl.Logger.WithField(key, value).WithField("service", sl.service)
}

func (sl *ServiceLogger) WithFields(fields logrus.Fields) *logrus.Entry {
	fields["service"] = sl.service
	return sl.Logger.WithFields(fields)
}

func (sl *ServiceLogger) WithError(err error) *logrus.Entry {
	return sl.Logger.WithError(err).WithField("service", sl.service)
}
