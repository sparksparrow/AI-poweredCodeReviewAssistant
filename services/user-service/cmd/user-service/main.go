package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ai-code-review-assistant/pkg/auth"
	"github.com/ai-code-review-assistant/pkg/config"
	"github.com/ai-code-review-assistant/pkg/database"
	"github.com/ai-code-review-assistant/pkg/kafka"
	"github.com/ai-code-review-assistant/pkg/logger"
	"github.com/ai-code-review-assistant/services/user-service/internal/handlers"
	"github.com/ai-code-review-assistant/services/user-service/internal/services"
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
	serviceLogger := logger.NewServiceLogger("user-service")

	// Set Gin mode
	if cfg.IsDevelopment() {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize database
	dbConfig := database.NewPostgresConfig(
		"localhost", 5432, "postgres", "postgres", "user_service", "disable",
	)
	db, err := database.ConnectPostgres(dbConfig)
	if err != nil {
		serviceLogger.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize Kafka producer
	producer := kafka.NewProducer(kafka.ProducerConfig{
		Brokers: cfg.KafkaBrokers,
		Topic:   "user-events",
	})
	defer producer.Close()

	// Initialize services
	authService := auth.NewJWTManager(cfg.JWTSecret, 24*time.Hour)
	userService := services.NewUserService(db, authService, producer)

	// Initialize handlers
	healthHandler := handlers.NewHealthHandler()
	userHandler := handlers.NewUserHandler(userService)

	// Setup router
	router := setupRouter(authService, healthHandler, userHandler)

	// Create HTTP server
	server := &http.Server{
		Addr:         cfg.GetUserServiceAddress(),
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		serviceLogger.Info("Starting User Service", map[string]interface{}{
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

	serviceLogger.Info("Shutting down User Service...")

	// Give outstanding requests 30 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		serviceLogger.Errorf("Server forced to shutdown: %v", err)
	}

	serviceLogger.Info("User Service exited")
}

func setupRouter(authService *auth.JWTManager, healthHandler *handlers.HealthHandler, userHandler *handlers.UserHandler) *gin.Engine {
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
		// Public routes
		authGroup := v1.Group("/auth")
		{
			authGroup.POST("/register", userHandler.Register)
			authGroup.POST("/login", userHandler.Login)
			authGroup.POST("/refresh", userHandler.RefreshToken)
		}

		// Protected routes
		protected := v1.Group("/")
		protected.Use(auth.AuthMiddleware(authService))
		{
			// User management
			users := protected.Group("/users")
			{
				users.GET("/profile", userHandler.GetProfile)
				users.PUT("/profile", userHandler.UpdateProfile)
				users.POST("/change-password", userHandler.ChangePassword)
				users.DELETE("/account", userHandler.DeleteAccount)
			}

			// Admin routes
			admin := protected.Group("/admin")
			admin.Use(auth.RequireAdmin())
			{
				admin.GET("/users", userHandler.ListUsers)
				admin.GET("/users/:id", userHandler.GetUser)
				admin.PUT("/users/:id", userHandler.UpdateUser)
				admin.DELETE("/users/:id", userHandler.DeleteUser)
				admin.PUT("/users/:id/roles", userHandler.UpdateUserRoles)
			}
		}
	}

	return router
}
