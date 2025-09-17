package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	AuthorizationHeader = "Authorization"
	BearerPrefix        = "Bearer "
	UserContextKey      = "user"
)

func AuthMiddleware(jwtManager *JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader(AuthorizationHeader)
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			c.Abort()
			return
		}

		if !strings.HasPrefix(authHeader, BearerPrefix) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header format"})
			c.Abort()
			return
		}

		token := strings.TrimPrefix(authHeader, BearerPrefix)
		claims, err := jwtManager.Verify(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		// Set user info in context
		c.Set(UserContextKey, claims)
		c.Next()
	}
}

func OptionalAuthMiddleware(jwtManager *JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader(AuthorizationHeader)
		if authHeader == "" {
			c.Next()
			return
		}

		if !strings.HasPrefix(authHeader, BearerPrefix) {
			c.Next()
			return
		}

		token := strings.TrimPrefix(authHeader, BearerPrefix)
		claims, err := jwtManager.Verify(token)
		if err != nil {
			c.Next()
			return
		}

		// Set user info in context if valid token
		c.Set(UserContextKey, claims)
		c.Next()
	}
}

func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, exists := c.Get(UserContextKey)
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
			c.Abort()
			return
		}

		claims, ok := user.(*Claims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user claims"})
			c.Abort()
			return
		}

		hasRequiredRole := false
		for _, role := range roles {
			if claims.HasRole(role) {
				hasRequiredRole = true
				break
			}
		}

		if !hasRequiredRole {
			c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
			c.Abort()
			return
		}

		c.Next()
	}
}

func RequireAdmin() gin.HandlerFunc {
	return RequireRole("admin")
}

func RequireUser() gin.HandlerFunc {
	return RequireRole("user", "admin")
}

func GetUserFromContext(c *gin.Context) (*Claims, bool) {
	user, exists := c.Get(UserContextKey)
	if !exists {
		return nil, false
	}

	claims, ok := user.(*Claims)
	return claims, ok
}

func GetUserFromContextWithDefault(c *gin.Context) *Claims {
	claims, _ := GetUserFromContext(c)
	return claims
}

// Context key for request context
type contextKey string

const (
	UserContextKeyType contextKey = "user"
)

func SetUserInContext(ctx context.Context, claims *Claims) context.Context {
	return context.WithValue(ctx, UserContextKeyType, claims)
}

func GetUserFromRequestContext(ctx context.Context) (*Claims, bool) {
	user, exists := ctx.Value(UserContextKeyType).(*Claims)
	return user, exists
}
