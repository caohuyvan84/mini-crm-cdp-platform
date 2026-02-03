package handlers

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

// ProxyHandler creates a reverse proxy handler for the given target URL
func ProxyHandler(targetURL string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Parse target URL
		target, err := url.Parse(targetURL)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": gin.H{
					"code":    "PROXY_ERROR",
					"message": "Invalid target service URL",
				},
			})
			return
		}

		// Build the target URL with the request path
		targetPath := target.Path + c.Request.URL.Path
		if c.Request.URL.RawQuery != "" {
			targetPath += "?" + c.Request.URL.RawQuery
		}

		// Create new request
		var body io.Reader
		if c.Request.Body != nil {
			bodyBytes, err := io.ReadAll(c.Request.Body)
			if err != nil {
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

		proxyReq, err := http.NewRequestWithContext(
			c.Request.Context(),
			c.Request.Method,
			target.Scheme+"://"+target.Host+targetPath,
			body,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": gin.H{
					"code":    "PROXY_ERROR",
					"message": "Failed to create proxy request",
				},
			})
			return
		}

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

		// Add correlation ID if not present
		if correlationID := c.GetString("correlation_id"); correlationID != "" {
			proxyReq.Header.Set("X-Correlation-ID", correlationID)
		}

		// Set Host header
		proxyReq.Host = target.Host

		// Make the request
		client := &http.Client{}
		resp, err := client.Do(proxyReq)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{
				"error": gin.H{
					"code":    "SERVICE_UNAVAILABLE",
					"message": "Target service is unavailable",
				},
			})
			return
		}
		defer resp.Body.Close()

		// Copy response headers
		for key, values := range resp.Header {
			// Skip hop-by-hop headers
			if isHopByHopHeader(key) {
				continue
			}
			for _, value := range values {
				c.Header(key, value)
			}
		}

		// Copy response body
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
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
}

// isHopByHopHeader checks if a header is hop-by-hop
func isHopByHopHeader(header string) bool {
	hopByHopHeaders := []string{
		"Connection",
		"Keep-Alive",
		"Proxy-Authenticate",
		"Proxy-Authorization",
		"Te",
		"Trailers",
		"Transfer-Encoding",
		"Upgrade",
	}

	header = strings.ToLower(header)
	for _, hopHeader := range hopByHopHeaders {
		if strings.ToLower(hopHeader) == header {
			return true
		}
	}
	return false
}
