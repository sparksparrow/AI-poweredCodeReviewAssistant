package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"golang.org/x/time/rate"
)

type RateLimiter struct {
	client  *redis.Client
	limiter *rate.Limiter
}

type RateLimitConfig struct {
	Requests int
	Window   time.Duration
}

func NewRateLimiter(redisURL string) *RateLimiter {
	rdb := redis.NewClient(&redis.Options{
		Addr: redisURL,
	})

	return &RateLimiter{
		client:  rdb,
		limiter: rate.NewLimiter(rate.Every(time.Second), 100), // 100 requests per second
	}
}

func (rl *RateLimiter) RateLimitMiddleware(config RateLimitConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get client IP
		clientIP := c.ClientIP()

		// Create rate limit key
		key := fmt.Sprintf("rate_limit:%s:%s", clientIP, c.Request.URL.Path)

		// Check rate limit using Redis
		allowed, err := rl.checkRateLimit(c.Request.Context(), key, config.Requests, config.Window)
		if err != nil {
			// If Redis is down, allow the request but log the error
			c.Next()
			return
		}

		if !allowed {
			c.Header("X-RateLimit-Limit", strconv.Itoa(config.Requests))
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(config.Window).Unix(), 10))
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":       "Rate limit exceeded",
				"retry_after": int(config.Window.Seconds()),
			})
			c.Abort()
			return
		}

		// Get remaining requests
		remaining, _ := rl.getRemainingRequests(c.Request.Context(), key, config.Requests, config.Window)

		c.Header("X-RateLimit-Limit", strconv.Itoa(config.Requests))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
		c.Header("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(config.Window).Unix(), 10))

		c.Next()
	}
}

func (rl *RateLimiter) checkRateLimit(ctx context.Context, key string, requests int, window time.Duration) (bool, error) {
	// Use Redis pipeline for atomic operations
	pipe := rl.client.Pipeline()

	// Increment counter
	incr := pipe.Incr(ctx, key)

	// Set expiration if this is the first request
	pipe.Expire(ctx, key, window)

	// Execute pipeline
	_, err := pipe.Exec(ctx)
	if err != nil {
		return false, err
	}

	// Check if limit exceeded
	count, err := incr.Result()
	if err != nil {
		return false, err
	}

	return count <= int64(requests), nil
}

func (rl *RateLimiter) getRemainingRequests(ctx context.Context, key string, requests int, window time.Duration) (int, error) {
	count, err := rl.client.Get(ctx, key).Int()
	if err != nil {
		if err == redis.Nil {
			return requests, nil
		}
		return 0, err
	}

	remaining := requests - count
	if remaining < 0 {
		remaining = 0
	}

	return remaining, nil
}

// User-based rate limiting
func (rl *RateLimiter) UserRateLimitMiddleware(config RateLimitConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user ID from context (set by auth middleware)
		userID, exists := c.Get("user_id")
		if !exists {
			// If no user ID, fall back to IP-based rate limiting
			rl.RateLimitMiddleware(config)(c)
			return
		}

		// Create rate limit key for user
		key := fmt.Sprintf("user_rate_limit:%s:%s", userID, c.Request.URL.Path)

		// Check rate limit
		allowed, err := rl.checkRateLimit(c.Request.Context(), key, config.Requests, config.Window)
		if err != nil {
			c.Next()
			return
		}

		if !allowed {
			c.Header("X-RateLimit-Limit", strconv.Itoa(config.Requests))
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(config.Window).Unix(), 10))
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":       "Rate limit exceeded",
				"retry_after": int(config.Window.Seconds()),
			})
			c.Abort()
			return
		}

		// Get remaining requests
		remaining, _ := rl.getRemainingRequests(c.Request.Context(), key, config.Requests, config.Window)

		c.Header("X-RateLimit-Limit", strconv.Itoa(config.Requests))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
		c.Header("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(config.Window).Unix(), 10))

		c.Next()
	}
}

func (rl *RateLimiter) Close() error {
	return rl.client.Close()
}
