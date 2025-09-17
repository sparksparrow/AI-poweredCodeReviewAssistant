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
	"github.com/ai-code-review-assistant/services/code-analysis-service/internal/handlers"
	"github.com/ai-code-review-assistant/services/code-analysis-service/internal/services"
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
	serviceLogger := logger.NewServiceLogger("code-analysis-service")

	// Set Gin mode
	if cfg.IsDevelopment() {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize database
	dbConfig := database.NewPostgresConfig(
		"localhost", 5432, "postgres", "postgres", "code_analysis_service", "disable",
	)
	db, err := database.ConnectPostgres(dbConfig)
	if err != nil {
		serviceLogger.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize Kafka producer
	producer := kafka.NewProducer(kafka.ProducerConfig{
		Brokers: cfg.KafkaBrokers,
		Topic:   "code-analysis-events",
	})
	defer producer.Close()

	// Initialize LLM service
	llmService := services.NewLLMService(cfg.OllamaURL, cfg.OpenAIAPIKey)

	// Initialize code analysis service
	analysisService := services.NewCodeAnalysisService(db, llmService, producer)

	// Initialize handlers
	healthHandler := handlers.NewHealthHandler()
	analysisHandler := handlers.NewAnalysisHandler(analysisService)

	// Setup router
	router := setupRouter(healthHandler, analysisHandler)

	// Create HTTP server
	server := &http.Server{
		Addr:         cfg.GetCodeAnalysisServiceAddress(),
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		serviceLogger.Info("Starting Code Analysis Service", map[string]interface{}{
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

	serviceLogger.Info("Shutting down Code Analysis Service...")

	// Give outstanding requests 30 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		serviceLogger.Errorf("Server forced to shutdown: %v", err)
	}

	serviceLogger.Info("Code Analysis Service exited")
}

func setupRouter(healthHandler *handlers.HealthHandler, analysisHandler *handlers.AnalysisHandler) *gin.Engine {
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
		// Analysis routes
		analysis := v1.Group("/analysis")
		{
			analysis.POST("", analysisHandler.CreateAnalysis)
			analysis.GET("/:id", analysisHandler.GetAnalysis)
			analysis.GET("", analysisHandler.ListAnalyses)
			analysis.POST("/:id/run", analysisHandler.RunAnalysis)
			analysis.GET("/:id/results", analysisHandler.GetResults)
			analysis.DELETE("/:id", analysisHandler.DeleteAnalysis)
		}
	}

	return router
}
