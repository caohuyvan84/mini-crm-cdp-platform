package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mini-crm-cdp/api-gateway/internal/config"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

// RateLimiter handles rate limiting using Redis
type RateLimiter struct {
	redisClient *redis.Client
	logger      *logrus.Logger
	config      *config.RateLimitConfig
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(redisClient *redis.Client, logger *logrus.Logger, cfg *config.RateLimitConfig) *RateLimiter {
	return &RateLimiter{
		redisClient: redisClient,
		logger:      logger,
		config:      cfg,
	}
}

// RateLimitConfig represents rate limit configuration for specific endpoints
type EndpointRateLimit struct {
	Path              string
	RequestsPerMinute int
	BurstSize         int
}

// GlobalRateLimit applies global rate limiting based on client IP
func (rl *RateLimiter) GlobalRateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		correlationID := c.GetString("correlation_id")
		clientIP := c.ClientIP()

		// Create rate limit key
		key := fmt.Sprintf("rate_limit:global:%s", clientIP)

		// Check rate limit
		allowed, remaining, resetTime, err := rl.checkRateLimit(key, rl.config.RequestsPerMinute, 60)
		if err != nil {
			rl.logger.WithFields(logrus.Fields{
				"correlation_id": correlationID,
				"client_ip":      clientIP,
			}).WithError(err).Error("Rate limit check failed")

			// Allow request if Redis is down (fail open)
			c.Next()
			return
		}

		// Set rate limit headers
		c.Header("X-RateLimit-Limit", strconv.Itoa(rl.config.RequestsPerMinute))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
		c.Header("X-RateLimit-Reset", strconv.FormatInt(resetTime, 10))

		if !allowed {
			rl.logger.WithFields(logrus.Fields{
				"correlation_id": correlationID,
				"client_ip":      clientIP,
				"path":           c.Request.URL.Path,
			}).Warn("Rate limit exceeded")

			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": gin.H{
					"code":        "RATE_LIMIT_EXCEEDED",
					"message":     "Too many requests. Please try again later.",
					"retry_after": resetTime - time.Now().Unix(),
				},
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// EndpointRateLimit applies rate limiting for specific endpoints
func (rl *RateLimiter) EndpointRateLimit(endpointLimits []EndpointRateLimit) gin.HandlerFunc {
	return func(c *gin.Context) {
		correlationID := c.GetString("correlation_id")
		clientIP := c.ClientIP()
		path := c.Request.URL.Path

		// Find matching endpoint configuration
		var endpointConfig *EndpointRateLimit
		for _, limit := range endpointLimits {
			if matchPath(path, limit.Path) {
				endpointConfig = &limit
				break
			}
		}

		// If no specific limit found, continue
		if endpointConfig == nil {
			c.Next()
			return
		}

		// Create rate limit key for this endpoint
		key := fmt.Sprintf("rate_limit:endpoint:%s:%s", endpointConfig.Path, clientIP)

		// Check rate limit
		allowed, remaining, resetTime, err := rl.checkRateLimit(key, endpointConfig.RequestsPerMinute, 60)
		if err != nil {
			rl.logger.WithFields(logrus.Fields{
				"correlation_id": correlationID,
				"client_ip":      clientIP,
				"endpoint":       endpointConfig.Path,
			}).WithError(err).Error("Endpoint rate limit check failed")

			// Allow request if Redis is down (fail open)
			c.Next()
			return
		}

		// Set endpoint-specific rate limit headers
		c.Header("X-RateLimit-Endpoint-Limit", strconv.Itoa(endpointConfig.RequestsPerMinute))
		c.Header("X-RateLimit-Endpoint-Remaining", strconv.Itoa(remaining))
		c.Header("X-RateLimit-Endpoint-Reset", strconv.FormatInt(resetTime, 10))

		if !allowed {
			rl.logger.WithFields(logrus.Fields{
				"correlation_id": correlationID,
				"client_ip":      clientIP,
				"endpoint":       endpointConfig.Path,
				"path":           path,
			}).Warn("Endpoint rate limit exceeded")

			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": gin.H{
					"code":        "ENDPOINT_RATE_LIMIT_EXCEEDED",
					"message":     fmt.Sprintf("Too many requests to %s. Please try again later.", endpointConfig.Path),
					"retry_after": resetTime - time.Now().Unix(),
				},
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// UserRateLimit applies rate limiting per authenticated user
func (rl *RateLimiter) UserRateLimit(requestsPerMinute int) gin.HandlerFunc {
	return func(c *gin.Context) {
		correlationID := c.GetString("correlation_id")
		userID := c.GetString("user_id")

		// Skip if user is not authenticated
		if userID == "" {
			c.Next()
			return
		}

		// Create rate limit key for this user
		key := fmt.Sprintf("rate_limit:user:%s", userID)

		// Check rate limit
		allowed, remaining, resetTime, err := rl.checkRateLimit(key, requestsPerMinute, 60)
		if err != nil {
			rl.logger.WithFields(logrus.Fields{
				"correlation_id": correlationID,
				"user_id":        userID,
			}).WithError(err).Error("User rate limit check failed")

			// Allow request if Redis is down (fail open)
			c.Next()
			return
		}

		// Set user-specific rate limit headers
		c.Header("X-RateLimit-User-Limit", strconv.Itoa(requestsPerMinute))
		c.Header("X-RateLimit-User-Remaining", strconv.Itoa(remaining))
		c.Header("X-RateLimit-User-Reset", strconv.FormatInt(resetTime, 10))

		if !allowed {
			rl.logger.WithFields(logrus.Fields{
				"correlation_id": correlationID,
				"user_id":        userID,
				"path":           c.Request.URL.Path,
			}).Warn("User rate limit exceeded")

			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": gin.H{
					"code":        "USER_RATE_LIMIT_EXCEEDED",
					"message":     "Too many requests for this user. Please try again later.",
					"retry_after": resetTime - time.Now().Unix(),
				},
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// checkRateLimit implements sliding window rate limiting using Redis
func (rl *RateLimiter) checkRateLimit(key string, limit int, windowSeconds int) (allowed bool, remaining int, resetTime int64, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	now := time.Now().Unix()
	windowStart := now - int64(windowSeconds)

	// Use Redis pipeline for atomic operations
	pipe := rl.redisClient.Pipeline()

	// Remove expired entries
	pipe.ZRemRangeByScore(ctx, key, "0", strconv.FormatInt(windowStart, 10))

	// Count current requests in window
	countCmd := pipe.ZCard(ctx, key)

	// Add current request
	pipe.ZAdd(ctx, key, redis.Z{
		Score:  float64(now),
		Member: fmt.Sprintf("%d-%d", now, time.Now().UnixNano()),
	})

	// Set expiration
	pipe.Expire(ctx, key, time.Duration(windowSeconds)*time.Second)

	// Execute pipeline
	_, err = pipe.Exec(ctx)
	if err != nil {
		return false, 0, 0, err
	}

	// Get current count
	currentCount, err := countCmd.Result()
	if err != nil {
		return false, 0, 0, err
	}

	// Calculate remaining requests and reset time
	remaining = limit - int(currentCount)
	if remaining < 0 {
		remaining = 0
	}

	resetTime = now + int64(windowSeconds)
	allowed = int(currentCount) <= limit

	return allowed, remaining, resetTime, nil
}

// matchPath checks if a request path matches a rate limit pattern
func matchPath(requestPath, pattern string) bool {
	// Simple pattern matching - in production, use a more sophisticated matcher
	if pattern == requestPath {
		return true
	}

	// Handle wildcard patterns (simplified)
	if pattern[len(pattern)-1] == '*' {
		prefix := pattern[:len(pattern)-1]
		return len(requestPath) >= len(prefix) && requestPath[:len(prefix)] == prefix
	}

	return false
}
