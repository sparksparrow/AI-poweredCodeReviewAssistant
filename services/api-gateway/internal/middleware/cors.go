package middleware

import (
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type CORSConfig struct {
	AllowedOrigins string
	AllowedMethods string
	AllowedHeaders string
}

func NewCORSMiddleware(config CORSConfig) gin.HandlerFunc {
	origins := strings.Split(config.AllowedOrigins, ",")
	methods := strings.Split(config.AllowedMethods, ",")
	headers := strings.Split(config.AllowedHeaders, ",")

	// Clean up whitespace
	for i, origin := range origins {
		origins[i] = strings.TrimSpace(origin)
	}
	for i, method := range methods {
		methods[i] = strings.TrimSpace(method)
	}
	for i, header := range headers {
		headers[i] = strings.TrimSpace(header)
	}

	corsConfig := cors.Config{
		AllowOrigins:     origins,
		AllowMethods:     methods,
		AllowHeaders:     headers,
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * 3600, // 12 hours
	}

	return cors.New(corsConfig)
}
