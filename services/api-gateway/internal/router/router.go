package router

import (
	"github.com/ai-code-review-assistant/pkg/auth"
	"github.com/ai-code-review-assistant/services/api-gateway/internal/handlers"
	"github.com/ai-code-review-assistant/services/api-gateway/internal/middleware"
	"github.com/gin-gonic/gin"
)

type Router struct {
	authService   *auth.JWTManager
	rateLimiter   *middleware.RateLimiter
	corsConfig    middleware.CORSConfig
	healthHandler *handlers.HealthHandler
	authHandler   *handlers.AuthHandler
}

func NewRouter(
	authService *auth.JWTManager,
	rateLimiter *middleware.RateLimiter,
	corsConfig middleware.CORSConfig,
	healthHandler *handlers.HealthHandler,
	authHandler *handlers.AuthHandler,
) *Router {
	return &Router{
		authService:   authService,
		rateLimiter:   rateLimiter,
		corsConfig:    corsConfig,
		healthHandler: healthHandler,
		authHandler:   authHandler,
	}
}

func (r *Router) SetupRoutes() *gin.Engine {
	router := gin.New()

	// Global middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(middleware.NewCORSMiddleware(r.corsConfig))

	// Health check endpoints (no rate limiting)
	router.GET("/health", r.healthHandler.HealthCheck)
	router.GET("/ready", r.healthHandler.ReadinessCheck)
	router.GET("/live", r.healthHandler.LivenessCheck)

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Apply rate limiting to all API routes
		v1.Use(r.rateLimiter.RateLimitMiddleware(middleware.RateLimitConfig{
			Requests: 100,
			Window:   60 * 1000000000, // 1 minute in nanoseconds
		}))

		// Auth routes (no authentication required)
		authGroup := v1.Group("/auth")
		{
			authGroup.POST("/login", r.authHandler.Login)
			authGroup.POST("/refresh", r.authHandler.RefreshToken)
			authGroup.POST("/validate", r.authHandler.ValidateToken)
		}

		// Protected routes
		protected := v1.Group("/")
		protected.Use(auth.AuthMiddleware(r.authService))
		{
			// User profile
			protected.GET("/profile", r.authHandler.GetProfile)
			protected.POST("/logout", r.authHandler.Logout)

			// API Gateway routes (proxy to other services)
			api := protected.Group("/api")
			{
				// User service routes
				users := api.Group("/users")
				{
					users.GET("", r.proxyToUserService)
					users.POST("", r.proxyToUserService)
					users.GET("/:id", r.proxyToUserService)
					users.PUT("/:id", r.proxyToUserService)
					users.DELETE("/:id", r.proxyToUserService)
				}

				// Code analysis service routes
				analysis := api.Group("/analysis")
				{
					analysis.GET("", r.proxyToCodeAnalysisService)
					analysis.POST("", r.proxyToCodeAnalysisService)
					analysis.GET("/:id", r.proxyToCodeAnalysisService)
					analysis.POST("/:id/run", r.proxyToCodeAnalysisService)
					analysis.GET("/:id/results", r.proxyToCodeAnalysisService)
				}

				// Notification service routes
				notifications := api.Group("/notifications")
				{
					notifications.GET("", r.proxyToNotificationService)
					notifications.POST("", r.proxyToNotificationService)
					notifications.GET("/:id", r.proxyToNotificationService)
					notifications.PUT("/:id/read", r.proxyToNotificationService)
					notifications.DELETE("/:id", r.proxyToNotificationService)
				}
			}
		}
	}

	return router
}

// Proxy handlers (placeholder - would implement actual service proxying)
func (r *Router) proxyToUserService(c *gin.Context) {
	c.JSON(501, gin.H{"error": "User service proxy not implemented"})
}

func (r *Router) proxyToCodeAnalysisService(c *gin.Context) {
	c.JSON(501, gin.H{"error": "Code analysis service proxy not implemented"})
}

func (r *Router) proxyToNotificationService(c *gin.Context) {
	c.JSON(501, gin.H{"error": "Notification service proxy not implemented"})
}
