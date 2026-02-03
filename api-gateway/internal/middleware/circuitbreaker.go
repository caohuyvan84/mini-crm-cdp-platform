package middleware

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/sony/gobreaker"
)

// CircuitBreakerMiddleware handles circuit breaker functionality
type CircuitBreakerMiddleware struct {
	breakers map[string]*gobreaker.CircuitBreaker
	logger   *logrus.Logger
}

// NewCircuitBreakerMiddleware creates a new circuit breaker middleware
func NewCircuitBreakerMiddleware(logger *logrus.Logger) *CircuitBreakerMiddleware {
	return &CircuitBreakerMiddleware{
		breakers: make(map[string]*gobreaker.CircuitBreaker),
		logger:   logger,
	}
}

// CircuitBreakerConfig represents circuit breaker configuration
type CircuitBreakerConfig struct {
	Name          string
	MaxRequests   uint32
	Interval      time.Duration
	Timeout       time.Duration
	ReadyToTrip   func(counts gobreaker.Counts) bool
	OnStateChange func(name string, from gobreaker.State, to gobreaker.State)
}

// ServiceCircuitBreaker applies circuit breaker pattern for downstream services
func (cb *CircuitBreakerMiddleware) ServiceCircuitBreaker(serviceName string, config CircuitBreakerConfig) gin.HandlerFunc {
	// Get or create circuit breaker for this service
	breaker := cb.getOrCreateBreaker(serviceName, config)

	return func(c *gin.Context) {
		correlationID := c.GetString("correlation_id")

		// Execute request through circuit breaker
		_, err := breaker.Execute(func() (interface{}, error) {
			// Continue with the request
			c.Next()

			// Check if the request was successful
			status := c.Writer.Status()
			if status >= 500 {
				// Server errors should trip the circuit breaker
				return nil, &ServiceError{
					StatusCode: status,
					Message:    "Downstream service error",
				}
			}

			return nil, nil
		})

		if err != nil {
			cb.logger.WithFields(logrus.Fields{
				"correlation_id": correlationID,
				"service":        serviceName,
				"error":          err.Error(),
			}).Error("Circuit breaker error")

			// Handle circuit breaker errors
			if err == gobreaker.ErrOpenState {
				c.JSON(http.StatusServiceUnavailable, gin.H{
					"error": gin.H{
						"code":    "SERVICE_UNAVAILABLE",
						"message": "Service is temporarily unavailable. Please try again later.",
						"service": serviceName,
					},
				})
				c.Abort()
				return
			}

			if err == gobreaker.ErrTooManyRequests {
				c.JSON(http.StatusTooManyRequests, gin.H{
					"error": gin.H{
						"code":    "TOO_MANY_REQUESTS",
						"message": "Too many requests to service. Please try again later.",
						"service": serviceName,
					},
				})
				c.Abort()
				return
			}

			// For other errors, let the original response through
			if serviceErr, ok := err.(*ServiceError); ok && serviceErr.StatusCode >= 500 {
				c.JSON(serviceErr.StatusCode, gin.H{
					"error": gin.H{
						"code":    "DOWNSTREAM_SERVICE_ERROR",
						"message": "Downstream service is experiencing issues",
						"service": serviceName,
					},
				})
				c.Abort()
				return
			}
		}
	}
}

// getOrCreateBreaker gets existing circuit breaker or creates a new one
func (cb *CircuitBreakerMiddleware) getOrCreateBreaker(serviceName string, config CircuitBreakerConfig) *gobreaker.CircuitBreaker {
	if breaker, exists := cb.breakers[serviceName]; exists {
		return breaker
	}

	// Create new circuit breaker with configuration
	settings := gobreaker.Settings{
		Name:        config.Name,
		MaxRequests: config.MaxRequests,
		Interval:    config.Interval,
		Timeout:     config.Timeout,
		ReadyToTrip: config.ReadyToTrip,
		OnStateChange: func(name string, from gobreaker.State, to gobreaker.State) {
			cb.logger.WithFields(logrus.Fields{
				"service":    serviceName,
				"from_state": from.String(),
				"to_state":   to.String(),
			}).Info("Circuit breaker state changed")

			if config.OnStateChange != nil {
				config.OnStateChange(name, from, to)
			}
		},
	}

	breaker := gobreaker.NewCircuitBreaker(settings)
	cb.breakers[serviceName] = breaker

	return breaker
}

// DefaultCircuitBreakerConfig returns default circuit breaker configuration
func DefaultCircuitBreakerConfig(serviceName string) CircuitBreakerConfig {
	return CircuitBreakerConfig{
		Name:        serviceName,
		MaxRequests: 3,                // Allow 3 requests in half-open state
		Interval:    10 * time.Second, // Reset failure count every 10 seconds
		Timeout:     30 * time.Second, // Stay open for 30 seconds before trying half-open
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			// Trip if failure rate is >= 60% and we have at least 5 requests
			failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
			return counts.Requests >= 5 && failureRatio >= 0.6
		},
	}
}

// ServiceError represents a downstream service error
type ServiceError struct {
	StatusCode int
	Message    string
}

func (e *ServiceError) Error() string {
	return e.Message
}

// ObjectManagementCircuitBreaker creates circuit breaker for Object Management Service
func (cb *CircuitBreakerMiddleware) ObjectManagementCircuitBreaker() gin.HandlerFunc {
	config := DefaultCircuitBreakerConfig("object-management-service")
	return cb.ServiceCircuitBreaker("object-management", config)
}

// UserManagementCircuitBreaker creates circuit breaker for User Management Service
func (cb *CircuitBreakerMiddleware) UserManagementCircuitBreaker() gin.HandlerFunc {
	config := DefaultCircuitBreakerConfig("user-management-service")
	return cb.ServiceCircuitBreaker("user-management", config)
}

// UIConfigurationCircuitBreaker creates circuit breaker for UI Configuration Service
func (cb *CircuitBreakerMiddleware) UIConfigurationCircuitBreaker() gin.HandlerFunc {
	config := DefaultCircuitBreakerConfig("ui-configuration-service")
	return cb.ServiceCircuitBreaker("ui-configuration", config)
}
