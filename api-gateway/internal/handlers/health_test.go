package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
)

func TestHealthHandler_Live(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel) // Reduce noise in tests

	// Create a mock Redis client (we'll use a real one for simplicity)
	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	handler := NewHealthHandler(logger, redisClient)

	// Create test router
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("correlation_id", "test-correlation-id")
		c.Next()
	})
	router.GET("/health/live", handler.Live)

	// Test
	req, _ := http.NewRequest("GET", "/health/live", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "alive")
}

func TestHealthHandler_Ready_WithoutRedis(t *testing.T) {
	// Setup with invalid Redis connection
	gin.SetMode(gin.TestMode)
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel) // Reduce noise in tests

	// Create Redis client with invalid address
	redisClient := redis.NewClient(&redis.Options{
		Addr: "invalid:6379",
	})

	handler := NewHealthHandler(logger, redisClient)

	// Create test router
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("correlation_id", "test-correlation-id")
		c.Next()
	})
	router.GET("/health/ready", handler.Ready)

	// Test
	req, _ := http.NewRequest("GET", "/health/ready", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
	assert.Contains(t, w.Body.String(), "not ready")
}
