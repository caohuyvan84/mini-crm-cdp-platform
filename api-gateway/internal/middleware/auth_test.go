package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/mini-crm-cdp/api-gateway/internal/config"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
)

func TestAuthMiddleware_Authenticate_MissingToken(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel) // Reduce noise in tests

	cfg := &config.Config{
		Keycloak: config.KeycloakConfig{
			URL:   "http://localhost:8081",
			Realm: "crm",
		},
	}

	authMiddleware := NewAuthMiddleware(cfg, logger)

	// Create test router
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("correlation_id", "test-correlation-id")
		c.Next()
	})
	router.Use(authMiddleware.Authenticate())
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	// Test
	req, _ := http.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "MISSING_TOKEN")
}

func TestAuthMiddleware_Authenticate_InvalidTokenFormat(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel) // Reduce noise in tests

	cfg := &config.Config{
		Keycloak: config.KeycloakConfig{
			URL:   "http://localhost:8081",
			Realm: "crm",
		},
	}

	authMiddleware := NewAuthMiddleware(cfg, logger)

	// Create test router
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("correlation_id", "test-correlation-id")
		c.Next()
	})
	router.Use(authMiddleware.Authenticate())
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	// Test with invalid token format
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "InvalidFormat")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "INVALID_TOKEN_FORMAT")
}

func TestAuthMiddleware_RequireRole_MissingRoles(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel) // Reduce noise in tests

	cfg := &config.Config{}
	authMiddleware := NewAuthMiddleware(cfg, logger)

	// Create test router
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("correlation_id", "test-correlation-id")
		c.Next()
	})
	router.Use(authMiddleware.RequireRole("admin"))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	// Test
	req, _ := http.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Contains(t, w.Body.String(), "AUTHORIZATION_ERROR")
}

func TestAuthMiddleware_RequireRole_InsufficientPermissions(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel) // Reduce noise in tests

	cfg := &config.Config{}
	authMiddleware := NewAuthMiddleware(cfg, logger)

	// Create test router
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("correlation_id", "test-correlation-id")
		c.Set("user_roles", []string{"user"}) // User has 'user' role
		c.Next()
	})
	router.Use(authMiddleware.RequireRole("admin")) // But admin role is required
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	// Test
	req, _ := http.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Contains(t, w.Body.String(), "INSUFFICIENT_PERMISSIONS")
}

func TestAuthMiddleware_RequireRole_Success(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel) // Reduce noise in tests

	cfg := &config.Config{}
	authMiddleware := NewAuthMiddleware(cfg, logger)

	// Create test router
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("correlation_id", "test-correlation-id")
		c.Set("user_roles", []string{"admin", "user"}) // User has admin role
		c.Next()
	})
	router.Use(authMiddleware.RequireRole("admin")) // Admin role is required
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	// Test
	req, _ := http.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "success")
}
