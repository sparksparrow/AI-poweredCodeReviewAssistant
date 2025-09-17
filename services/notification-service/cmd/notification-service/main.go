package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ai-code-review-assistant/pkg/config"
	"github.com/ai-code-review-assistant/pkg/database"
	"github.com/ai-code-review-assistant/pkg/kafka"
	"github.com/ai-code-review-assistant/pkg/logger"
	"github.com/ai-code-review-assistant/services/notification-service/internal/handlers"
	"github.com/ai-code-review-assistant/services/notification-service/internal/services"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.Logger.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize logger
	logger.InitLogger(cfg.LogLevel, cfg.LogFormat)
	serviceLogger := logger.NewServiceLogger("notification-service")

	// Set Gin mode
	if cfg.IsDevelopment() {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize database
	dbConfig := database.NewPostgresConfig(
		"localhost", 5432, "postgres", "postgres", "notification_service", "disable",
	)
	db, err := database.ConnectPostgres(dbConfig)
	if err != nil {
		serviceLogger.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize Kafka consumer
	consumer := kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: cfg.KafkaBrokers,
		Topic:   "user-events",
		GroupID: "notification-service",
	})

	// Initialize services
	notificationService := services.NewNotificationService(db, cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPassword)

	// Initialize handlers
	healthHandler := handlers.NewHealthHandler()
	notificationHandler := handlers.NewNotificationHandler(notificationService)

	// Setup router
	router := setupRouter(healthHandler, notificationHandler)

	// Start Kafka consumer in a goroutine
	go func() {
		serviceLogger.Info("Starting Kafka consumer...")
		err := consumer.Consume(context.Background(), notificationService.HandleEvent)
		if err != nil {
			serviceLogger.Errorf("Kafka consumer error: %v", err)
		}
	}()

	// Create HTTP server
	server := &http.Server{
		Addr:         cfg.GetNotificationServiceAddress(),
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		serviceLogger.Info("Starting Notification Service", map[string]interface{}{
			"address": server.Addr,
			"mode":    gin.Mode(),
		})

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serviceLogger.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	serviceLogger.Info("Shutting down Notification Service...")

	// Close consumer
	consumer.Close()

	// Give outstanding requests 30 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		serviceLogger.Errorf("Server forced to shutdown: %v", err)
	}

	serviceLogger.Info("Notification Service exited")
}

func setupRouter(healthHandler *handlers.HealthHandler, notificationHandler *handlers.NotificationHandler) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Health check endpoints
	router.GET("/health", healthHandler.HealthCheck)
	router.GET("/ready", healthHandler.ReadinessCheck)
	router.GET("/live", healthHandler.LivenessCheck)

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Notification routes
		notifications := v1.Group("/notifications")
		{
			notifications.GET("", notificationHandler.ListNotifications)
			notifications.GET("/:id", notificationHandler.GetNotification)
			notifications.PUT("/:id/read", notificationHandler.MarkAsRead)
			notifications.DELETE("/:id", notificationHandler.DeleteNotification)
			notifications.POST("/send", notificationHandler.SendNotification)
		}
	}

	return router
}
