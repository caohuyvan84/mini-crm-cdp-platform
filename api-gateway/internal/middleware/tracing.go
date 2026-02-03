package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// RequestTracing returns middleware for request/response tracing
func RequestTracing(logger *logrus.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		correlationID := c.GetString("correlation_id")

		// Log request start
		logger.WithFields(logrus.Fields{
			"correlation_id": correlationID,
			"method":         c.Request.Method,
			"path":           c.Request.URL.Path,
			"query":          c.Request.URL.RawQuery,
			"user_agent":     c.Request.UserAgent(),
			"client_ip":      c.ClientIP(),
			"content_length": c.Request.ContentLength,
		}).Info("Request started")

		// Process request
		c.Next()

		// Calculate duration
		duration := time.Since(start)

		// Get response size
		responseSize := c.Writer.Size()
		if responseSize < 0 {
			responseSize = 0
		}

		// Log request completion
		logEntry := logger.WithFields(logrus.Fields{
			"correlation_id": correlationID,
			"method":         c.Request.Method,
			"path":           c.Request.URL.Path,
			"status":         c.Writer.Status(),
			"duration_ms":    duration.Milliseconds(),
			"response_size":  responseSize,
			"user_id":        c.GetString("user_id"),
			"username":       c.GetString("username"),
		})

		// Log level based on status code
		status := c.Writer.Status()
		switch {
		case status >= 500:
			logEntry.Error("Request completed with server error")
		case status >= 400:
			logEntry.Warn("Request completed with client error")
		case status >= 300:
			logEntry.Info("Request completed with redirect")
		default:
			logEntry.Info("Request completed successfully")
		}

		// Log any errors that occurred during processing
		if len(c.Errors) > 0 {
			for _, err := range c.Errors {
				logger.WithFields(logrus.Fields{
					"correlation_id": correlationID,
					"error_type":     err.Type,
				}).WithError(err.Err).Error("Request processing error")
			}
		}
	}
}
