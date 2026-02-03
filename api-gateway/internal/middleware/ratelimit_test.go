package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/mini-crm-cdp/api-gateway/internal/config"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
)

func TestRateLimiter_GlobalRateLimit_WithoutRedis(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel) // Reduce noise in tests

	// Create Redis client with invalid address (to test fail-open behavior)
	redisClient := redis.NewClient(&redis.Options{
		Addr: "invalid:6379",
	})

	rateLimitConfig := &config.RateLimitConfig{
		RequestsPerMinute: 10,
		BurstSize:         5,
	}

	rateLimiter := NewRateLimiter(redisClient, logger, rateLimitConfig)

	// Create test router
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("correlation_id", "test-correlation-id")
		c.Next()
	})
	router.Use(rateLimiter.GlobalRateLimit())
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	// Test - should allow request when Redis is down (fail open)
	req, _ := http.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "success")
}

func TestRateLimiter_UserRateLimit_NoUser(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel) // Reduce noise in tests

	redisClient := redis.NewClient(&redis.Options{
		Addr: "invalid:6379",
	})

	rateLimitConfig := &config.RateLimitConfig{
		RequestsPerMinute: 10,
		BurstSize:         5,
	}

	rateLimiter := NewRateLimiter(redisClient, logger, rateLimitConfig)

	// Create test router
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("correlation_id", "test-correlation-id")
		// Don't set user_id to test unauthenticated behavior
		c.Next()
	})
	router.Use(rateLimiter.UserRateLimit(100))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	// Test - should skip rate limiting for unauthenticated users
	req, _ := http.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "success")
}

func TestRateLimiter_EndpointRateLimit_NoMatch(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel) // Reduce noise in tests

	redisClient := redis.NewClient(&redis.Options{
		Addr: "invalid:6379",
	})

	rateLimitConfig := &config.RateLimitConfig{
		RequestsPerMinute: 10,
		BurstSize:         5,
	}

	rateLimiter := NewRateLimiter(redisClient, logger, rateLimitConfig)

	// Define endpoint limits that don't match our test path
	endpointLimits := []EndpointRateLimit{
		{Path: "/api/v1/auth/login", RequestsPerMinute: 5, BurstSize: 2},
	}

	// Create test router
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("correlation_id", "test-correlation-id")
		c.Next()
	})
	router.Use(rateLimiter.EndpointRateLimit(endpointLimits))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	// Test - should continue when no endpoint limit matches
	req, _ := http.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "success")
}

func TestMatchPath(t *testing.T) {
	tests := []struct {
		requestPath string
		pattern     string
		expected    bool
	}{
		{"/api/v1/users", "/api/v1/users", true},
		{"/api/v1/users/123", "/api/v1/users", false},
		{"/api/v1/users/123", "/api/v1/users*", true},
		{"/api/v1/objects/contact/instances", "/api/v1/objects*", true},
		{"/different/path", "/api/v1/users", false},
	}

	for _, test := range tests {
		result := matchPath(test.requestPath, test.pattern)
		assert.Equal(t, test.expected, result,
			"matchPath(%s, %s) should return %v", test.requestPath, test.pattern, test.expected)
	}
}
