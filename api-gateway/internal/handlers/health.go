package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

// HealthHandler handles health check endpoints
type HealthHandler struct {
	logger      *logrus.Logger
	redisClient *redis.Client
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(logger *logrus.Logger, redisClient *redis.Client) *HealthHandler {
	return &HealthHandler{
		logger:      logger,
		redisClient: redisClient,
	}
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string            `json:"status"`
	Timestamp string            `json:"timestamp"`
	Version   string            `json:"version"`
	Checks    map[string]string `json:"checks"`
}

// Health returns the overall health status
func (h *HealthHandler) Health(c *gin.Context) {
	correlationID := c.GetString("correlation_id")

	checks := make(map[string]string)
	overallStatus := "healthy"

	// Check Redis connection
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := h.redisClient.Ping(ctx).Err(); err != nil {
		checks["redis"] = "unhealthy"
		overallStatus = "unhealthy"
		h.logger.WithField("correlation_id", correlationID).WithError(err).Error("Redis health check failed")
	} else {
		checks["redis"] = "healthy"
	}

	response := HealthResponse{
		Status:    overallStatus,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Version:   "1.0.0",
		Checks:    checks,
	}

	statusCode := http.StatusOK
	if overallStatus == "unhealthy" {
		statusCode = http.StatusServiceUnavailable
	}

	c.JSON(statusCode, response)
}

// Ready returns readiness status (ready to accept traffic)
func (h *HealthHandler) Ready(c *gin.Context) {
	correlationID := c.GetString("correlation_id")

	// Check if all dependencies are ready
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := h.redisClient.Ping(ctx).Err(); err != nil {
		h.logger.WithField("correlation_id", correlationID).WithError(err).Error("Readiness check failed - Redis unavailable")
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "not ready",
			"reason": "Redis unavailable",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "ready",
	})
}

// Live returns liveness status (application is running)
func (h *HealthHandler) Live(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "alive",
	})
}
