package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// Recovery returns a gin.HandlerFunc for panic recovery
func Recovery(logger *logrus.Logger) gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		correlationID := c.GetString("correlation_id")

		logger.WithFields(logrus.Fields{
			"correlation_id": correlationID,
			"panic":          recovered,
			"path":           c.Request.URL.Path,
			"method":         c.Request.Method,
		}).Error("Panic recovered")

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": gin.H{
				"code":           "INTERNAL_SERVER_ERROR",
				"message":        "An internal server error occurred",
				"correlation_id": correlationID,
			},
		})
	})
}
