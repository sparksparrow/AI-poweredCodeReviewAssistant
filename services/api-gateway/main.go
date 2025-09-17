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
	"github.com/ai-code-review-assistant/pkg/logger"
	"github.com/ai-code-review-assistant/services/api-gateway/internal/handlers"
	"github.com/ai-code-review-assistant/services/api-gateway/internal/middleware"
	"github.com/ai-code-review-assistant/services/api-gateway/internal/router"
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
	serviceLogger := logger.NewServiceLogger("api-gateway")

	// Set Gin mode
	if cfg.IsDevelopment() {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize services
	authService := auth.NewJWTManager(cfg.JWTSecret, 24*time.Hour)

	// Initialize middleware
	rateLimiter := middleware.NewRateLimiter(cfg.RedisURL)
	corsConfig := middleware.CORSConfig{
		AllowedOrigins: cfg.CORSAllowedOrigins,
		AllowedMethods: cfg.CORSAllowedMethods,
		AllowedHeaders: cfg.CORSAllowedHeaders,
	}

	// Initialize handlers
	healthHandler := handlers.NewHealthHandler()
	authHandler := handlers.NewAuthHandler(authService)

	// Initialize router
	appRouter := router.NewRouter(
		authService,
		rateLimiter,
		corsConfig,
		healthHandler,
		authHandler,
	)

	// Create HTTP server
	server := &http.Server{
		Addr:         cfg.GetAPIGatewayAddress(),
		Handler:      appRouter.SetupRoutes(),
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		serviceLogger.Info("Starting API Gateway server", map[string]interface{}{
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

	serviceLogger.Info("Shutting down API Gateway server...")

	// Give outstanding requests 30 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		serviceLogger.Errorf("Server forced to shutdown: %v", err)
	}

	serviceLogger.Info("API Gateway server exited")
}
