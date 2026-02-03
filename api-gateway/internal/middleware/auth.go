package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/mini-crm-cdp/api-gateway/internal/config"
	"github.com/sirupsen/logrus"
)

// AuthMiddleware handles JWT token validation and user context
type AuthMiddleware struct {
	config *config.Config
	logger *logrus.Logger
	client *http.Client
}

// NewAuthMiddleware creates a new authentication middleware
func NewAuthMiddleware(cfg *config.Config, logger *logrus.Logger) *AuthMiddleware {
	return &AuthMiddleware{
		config: cfg,
		logger: logger,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// JWTClaims represents the JWT token claims
type JWTClaims struct {
	Sub               string                    `json:"sub"`
	Email             string                    `json:"email"`
	PreferredUsername string                    `json:"preferred_username"`
	RealmAccess       RealmAccess               `json:"realm_access"`
	ResourceAccess    map[string]ResourceAccess `json:"resource_access"`
	jwt.RegisteredClaims
}

// RealmAccess represents realm-level access
type RealmAccess struct {
	Roles []string `json:"roles"`
}

// ResourceAccess represents resource-level access
type ResourceAccess struct {
	Roles []string `json:"roles"`
}

// KeycloakJWKS represents Keycloak's JSON Web Key Set
type KeycloakJWKS struct {
	Keys []KeycloakJWK `json:"keys"`
}

// KeycloakJWK represents a single JSON Web Key
type KeycloakJWK struct {
	Kid string `json:"kid"`
	Kty string `json:"kty"`
	Use string `json:"use"`
	N   string `json:"n"`
	E   string `json:"e"`
}

// Authenticate returns middleware that validates JWT tokens
func (a *AuthMiddleware) Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		correlationID := c.GetString("correlation_id")

		// Extract token from Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			a.logger.WithField("correlation_id", correlationID).Warn("Missing Authorization header")
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{
					"code":    "MISSING_TOKEN",
					"message": "Authorization header is required",
				},
			})
			c.Abort()
			return
		}

		// Check Bearer token format
		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			a.logger.WithField("correlation_id", correlationID).Warn("Invalid Authorization header format")
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{
					"code":    "INVALID_TOKEN_FORMAT",
					"message": "Authorization header must be in format 'Bearer <token>'",
				},
			})
			c.Abort()
			return
		}

		tokenString := tokenParts[1]

		// Validate token with Keycloak
		claims, err := a.validateToken(tokenString)
		if err != nil {
			a.logger.WithField("correlation_id", correlationID).WithError(err).Warn("Token validation failed")
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{
					"code":    "INVALID_TOKEN",
					"message": "Token validation failed",
				},
			})
			c.Abort()
			return
		}

		// Set user context
		c.Set("user_id", claims.Sub)
		c.Set("user_email", claims.Email)
		c.Set("username", claims.PreferredUsername)
		c.Set("user_roles", claims.RealmAccess.Roles)
		c.Set("jwt_claims", claims)

		a.logger.WithFields(logrus.Fields{
			"correlation_id": correlationID,
			"user_id":        claims.Sub,
			"username":       claims.PreferredUsername,
		}).Debug("User authenticated successfully")

		c.Next()
	}
}

// RequireRole returns middleware that checks for specific roles
func (a *AuthMiddleware) RequireRole(requiredRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		correlationID := c.GetString("correlation_id")
		userRoles, exists := c.Get("user_roles")

		if !exists {
			a.logger.WithField("correlation_id", correlationID).Error("User roles not found in context")
			c.JSON(http.StatusForbidden, gin.H{
				"error": gin.H{
					"code":    "AUTHORIZATION_ERROR",
					"message": "User roles not available",
				},
			})
			c.Abort()
			return
		}

		roles, ok := userRoles.([]string)
		if !ok {
			a.logger.WithField("correlation_id", correlationID).Error("Invalid user roles format")
			c.JSON(http.StatusForbidden, gin.H{
				"error": gin.H{
					"code":    "AUTHORIZATION_ERROR",
					"message": "Invalid user roles format",
				},
			})
			c.Abort()
			return
		}

		// Check if user has any of the required roles
		hasRole := false
		for _, requiredRole := range requiredRoles {
			for _, userRole := range roles {
				if userRole == requiredRole {
					hasRole = true
					break
				}
			}
			if hasRole {
				break
			}
		}

		if !hasRole {
			a.logger.WithFields(logrus.Fields{
				"correlation_id": correlationID,
				"user_id":        c.GetString("user_id"),
				"required_roles": requiredRoles,
				"user_roles":     roles,
			}).Warn("Insufficient permissions")

			c.JSON(http.StatusForbidden, gin.H{
				"error": gin.H{
					"code":    "INSUFFICIENT_PERMISSIONS",
					"message": "User does not have required permissions",
				},
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequirePermission returns middleware that checks for specific permissions
func (a *AuthMiddleware) RequirePermission(resource, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		correlationID := c.GetString("correlation_id")
		userID := c.GetString("user_id")

		// Check permission with User Management Service
		hasPermission, err := a.checkPermission(userID, resource, action)
		if err != nil {
			a.logger.WithFields(logrus.Fields{
				"correlation_id": correlationID,
				"user_id":        userID,
				"resource":       resource,
				"action":         action,
			}).WithError(err).Error("Permission check failed")

			c.JSON(http.StatusInternalServerError, gin.H{
				"error": gin.H{
					"code":    "PERMISSION_CHECK_ERROR",
					"message": "Failed to verify permissions",
				},
			})
			c.Abort()
			return
		}

		if !hasPermission {
			a.logger.WithFields(logrus.Fields{
				"correlation_id": correlationID,
				"user_id":        userID,
				"resource":       resource,
				"action":         action,
			}).Warn("Permission denied")

			c.JSON(http.StatusForbidden, gin.H{
				"error": gin.H{
					"code":    "PERMISSION_DENIED",
					"message": fmt.Sprintf("Permission denied for %s on %s", action, resource),
				},
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// validateToken validates JWT token with Keycloak
func (a *AuthMiddleware) validateToken(tokenString string) (*JWTClaims, error) {
	// Parse token without verification first to get the header
	token, _, err := new(jwt.Parser).ParseUnverified(tokenString, &JWTClaims{})
	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	// Get key ID from token header
	kid, ok := token.Header["kid"].(string)
	if !ok {
		return nil, fmt.Errorf("missing key ID in token header")
	}

	// Get public key from Keycloak JWKS endpoint
	publicKey, err := a.getPublicKey(kid)
	if err != nil {
		return nil, fmt.Errorf("failed to get public key: %w", err)
	}

	// Parse and validate token with public key
	claims := &JWTClaims{}
	parsedToken, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return publicKey, nil
	})

	if err != nil {
		return nil, fmt.Errorf("token validation failed: %w", err)
	}

	if !parsedToken.Valid {
		return nil, fmt.Errorf("token is invalid")
	}

	return claims, nil
}

// getPublicKey retrieves public key from Keycloak JWKS endpoint
func (a *AuthMiddleware) getPublicKey(kid string) (interface{}, error) {
	// Build JWKS URL
	jwksURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/certs",
		a.config.Keycloak.URL, a.config.Keycloak.Realm)

	// Make request to JWKS endpoint
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", jwksURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := a.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("JWKS endpoint returned status %d", resp.StatusCode)
	}

	// Parse JWKS response
	var jwks KeycloakJWKS
	if err := json.NewDecoder(resp.Body).Decode(&jwks); err != nil {
		return nil, err
	}

	// Find key with matching kid
	for _, key := range jwks.Keys {
		if key.Kid == kid {
			// Convert JWK to public key (simplified - in production use a proper JWK library)
			// This is a placeholder - you would use a library like github.com/lestrrat-go/jwx
			return nil, fmt.Errorf("JWK to public key conversion not implemented - use jwx library")
		}
	}

	return nil, fmt.Errorf("key with ID %s not found", kid)
}

// checkPermission checks if user has permission for resource and action
func (a *AuthMiddleware) checkPermission(userID, resource, action string) (bool, error) {
	// Build permission check URL
	permissionURL := fmt.Sprintf("%s/api/v1/users/%s/permissions/check",
		a.config.Services.UserManagement, userID)

	// Create request payload
	payload := map[string]string{
		"resource": resource,
		"action":   action,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return false, err
	}

	// Make request to User Management Service
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "POST", permissionURL, strings.NewReader(string(payloadBytes)))
	if err != nil {
		return false, err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := a.client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	// Parse response
	var result struct {
		HasPermission bool `json:"hasPermission"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return false, err
	}

	return result.HasPermission, nil
}
