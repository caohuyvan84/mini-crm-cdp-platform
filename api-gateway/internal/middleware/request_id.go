package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// RequestID returns a gin.HandlerFunc for generating correlation IDs
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check if correlation ID is provided in header
		correlationID := c.GetHeader("X-Correlation-ID")

		// Generate new correlation ID if not provided
		if correlationID == "" {
			correlationID = uuid.New().String()
		}

		// Set correlation ID in context and response header
		c.Set("correlation_id", correlationID)
		c.Header("X-Correlation-ID", correlationID)

		c.Next()
	}
}
