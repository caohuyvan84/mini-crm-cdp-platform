package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// Logger returns a gin.HandlerFunc for structured logging
func Logger(logger *logrus.Logger) gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		// Get correlation ID from context
		correlationID := param.Keys["correlation_id"]
		if correlationID == nil {
			correlationID = "unknown"
		}

		// Log request details
		logger.WithFields(logrus.Fields{
			"correlation_id": correlationID,
			"timestamp":      param.TimeStamp.Format(time.RFC3339),
			"status":         param.StatusCode,
			"latency":        param.Latency.String(),
			"client_ip":      param.ClientIP,
			"method":         param.Method,
			"path":           param.Path,
			"user_agent":     param.Request.UserAgent(),
			"error_message":  param.ErrorMessage,
		}).Info("HTTP Request")

		return ""
	})
}
