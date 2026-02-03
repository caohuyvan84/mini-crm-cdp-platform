package handlers

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mini-crm-cdp/api-gateway/internal/loadbalancer"
	"github.com/sirupsen/logrus"
)

// EnhancedProxyHandler creates a load-balanced reverse proxy handler
type EnhancedProxyHandler struct {
	serviceName  string
	loadBalancer *loadbalancer.LoadBalancer
	logger       *logrus.Logger
	cacheEnabled bool
	cacheTTL     time.Duration
}

// NewEnhancedProxyHandler creates a new enhanced proxy handler with load balancing
func NewEnhancedProxyHandler(serviceName string, lb *loadbalancer.LoadBalancer, logger *logrus.Logger) *EnhancedProxyHandler {
	return &EnhancedProxyHandler{
		serviceName:  serviceName,
		loadBalancer: lb,
		logger:       logger,
		cacheEnabled: true,
		cacheTTL:     5 * time.Minute,
	}
}

// ServeHTTP handles the HTTP request with load balancing and enhanced features
func (eph *EnhancedProxyHandler) ServeHTTP(c *gin.Context) {
	correlationID := c.GetString("correlation_id")

	// Get service instance from load balancer
	instance, err := eph.loadBalancer.GetServiceInstance(eph.serviceName)
	if err != nil {
		eph.logger.WithFields(logrus.Fields{
			"correlation_id": correlationID,
			"service":        eph.serviceName,
		}).WithError(err).Error("Failed to get service instance")

		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": gin.H{
				"code":    "SERVICE_UNAVAILABLE",
				"message": "Service is temporarily unavailable",
				"service": eph.serviceName,
			},
		})
		return
	}

	// Build target URL
	targetURL := instance.URL.String() + c.Request.URL.Path
	if c.Request.URL.RawQuery != "" {
		targetURL += "?" + c.Request.URL.RawQuery
	}

	// Handle request body
	var body io.Reader
	if c.Request.Body != nil {
		bodyBytes, err := io.ReadAll(c.Request.Body)
		if err != nil {
			eph.logger.WithField("correlation_id", correlationID).WithError(err).Error("Failed to read request body")
			c.JSON(http.StatusBadRequest, gin.H{
				"error": gin.H{
					"code":    "REQUEST_ERROR",
					"message": "Failed to read request body",
				},
			})
			return
		}
		body = bytes.NewReader(bodyBytes)
	}

	// Create proxy request with timeout
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	proxyReq, err := http.NewRequestWithContext(ctx, c.Request.Method, targetURL, body)
	if err != nil {
		eph.logger.WithField("correlation_id", correlationID).WithError(err).Error("Failed to create proxy request")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": gin.H{
				"code":    "PROXY_ERROR",
				"message": "Failed to create proxy request",
			},
		})
		return
	}

	// Copy and enhance headers
	eph.copyAndEnhanceHeaders(c, proxyReq, correlationID)

	// Make the request
	start := time.Now()
	resp, err := instance.Client.Do(proxyReq)
	duration := time.Since(start)

	// Log request metrics
	eph.logger.WithFields(logrus.Fields{
		"correlation_id": correlationID,
		"service":        eph.serviceName,
		"instance":       instance.URL.String(),
		"method":         c.Request.Method,
		"path":           c.Request.URL.Path,
		"duration_ms":    duration.Milliseconds(),
	}).Info("Proxy request completed")

	if err != nil {
		eph.logger.WithFields(logrus.Fields{
			"correlation_id": correlationID,
			"service":        eph.serviceName,
			"instance":       instance.URL.String(),
		}).WithError(err).Error("Proxy request failed")

		c.JSON(http.StatusBadGateway, gin.H{
			"error": gin.H{
				"code":    "SERVICE_UNAVAILABLE",
				"message": "Target service is unavailable",
				"service": eph.serviceName,
			},
		})
		return
	}
	defer resp.Body.Close()

	// Copy response headers
	eph.copyResponseHeaders(c, resp)

	// Add proxy-specific headers
	c.Header("X-Proxy-Service", eph.serviceName)
	c.Header("X-Proxy-Instance", instance.URL.Host)
	c.Header("X-Proxy-Duration", duration.String())

	// Handle response caching for GET requests
	if c.Request.Method == "GET" && eph.shouldCache(resp) {
		c.Header("Cache-Control", "public, max-age=300") // 5 minutes
	}

	// Copy response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		eph.logger.WithField("correlation_id", correlationID).WithError(err).Error("Failed to read response body")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": gin.H{
				"code":    "PROXY_ERROR",
				"message": "Failed to read response body",
			},
		})
		return
	}

	c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), respBody)
}

// copyAndEnhanceHeaders copies headers from original request and adds proxy-specific headers
func (eph *EnhancedProxyHandler) copyAndEnhanceHeaders(c *gin.Context, proxyReq *http.Request, correlationID string) {
	// Copy headers from original request
	for key, values := range c.Request.Header {
		// Skip hop-by-hop headers
		if isHopByHopHeader(key) {
			continue
		}
		for _, value := range values {
			proxyReq.Header.Add(key, value)
		}
	}

	// Add/override proxy-specific headers
	proxyReq.Header.Set("X-Correlation-ID", correlationID)
	proxyReq.Header.Set("X-Forwarded-For", c.ClientIP())
	proxyReq.Header.Set("X-Forwarded-Proto", "http")
	if c.Request.TLS != nil {
		proxyReq.Header.Set("X-Forwarded-Proto", "https")
	}
	proxyReq.Header.Set("X-Forwarded-Host", c.Request.Host)
	proxyReq.Header.Set("X-Real-IP", c.ClientIP())

	// Add user context if available
	if userID := c.GetString("user_id"); userID != "" {
		proxyReq.Header.Set("X-User-ID", userID)
	}
	if username := c.GetString("username"); username != "" {
		proxyReq.Header.Set("X-Username", username)
	}

	// Set Host header to target service
	proxyReq.Host = proxyReq.URL.Host
}

// copyResponseHeaders copies response headers from upstream service
func (eph *EnhancedProxyHandler) copyResponseHeaders(c *gin.Context, resp *http.Response) {
	for key, values := range resp.Header {
		// Skip hop-by-hop headers
		if isHopByHopHeader(key) {
			continue
		}
		// Skip headers that might conflict with proxy headers
		if strings.ToLower(key) == "server" {
			continue
		}
		for _, value := range values {
			c.Header(key, value)
		}
	}
}

// shouldCache determines if the response should be cached
func (eph *EnhancedProxyHandler) shouldCache(resp *http.Response) bool {
	// Only cache successful responses
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return false
	}

	// Check if response is already marked as non-cacheable
	cacheControl := resp.Header.Get("Cache-Control")
	if strings.Contains(strings.ToLower(cacheControl), "no-cache") ||
		strings.Contains(strings.ToLower(cacheControl), "no-store") ||
		strings.Contains(strings.ToLower(cacheControl), "private") {
		return false
	}

	// Cache responses that don't have explicit cache headers
	return cacheControl == ""
}

// ProxyHandlerWithLoadBalancing creates a gin.HandlerFunc with load balancing
func ProxyHandlerWithLoadBalancing(serviceName string, lb *loadbalancer.LoadBalancer, logger *logrus.Logger) gin.HandlerFunc {
	handler := NewEnhancedProxyHandler(serviceName, lb, logger)
	return handler.ServeHTTP
}
