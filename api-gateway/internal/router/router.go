package router

import (
	"github.com/gin-gonic/gin"
	"github.com/mini-crm-cdp/api-gateway/internal/config"
	"github.com/mini-crm-cdp/api-gateway/internal/handlers"
	"github.com/mini-crm-cdp/api-gateway/internal/loadbalancer"
	"github.com/mini-crm-cdp/api-gateway/internal/middleware"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

// SetupRoutes configures all routes for the API Gateway
func SetupRoutes(r *gin.Engine, cfg *config.Config, logger *logrus.Logger, redisClient *redis.Client, lb *loadbalancer.LoadBalancer) {
	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(cfg, logger)
	rateLimiter := middleware.NewRateLimiter(redisClient, logger, &cfg.RateLimit)
	circuitBreaker := middleware.NewCircuitBreakerMiddleware(logger)

	// Global middleware
	r.Use(rateLimiter.GlobalRateLimit())

	// Define endpoint-specific rate limits
	endpointLimits := []middleware.EndpointRateLimit{
		{Path: "/api/v1/auth/login", RequestsPerMinute: 10, BurstSize: 5},
		{Path: "/api/v1/objects/*/instances", RequestsPerMinute: 100, BurstSize: 20},
		{Path: "/api/v1/users", RequestsPerMinute: 50, BurstSize: 10},
	}
	r.Use(rateLimiter.EndpointRateLimit(endpointLimits))

	// Health check endpoints
	healthHandler := handlers.NewHealthHandler(logger, redisClient)
	statsHandler := handlers.NewStatsHandler(lb)

	// Health check routes (no authentication required)
	health := r.Group("/health")
	{
		health.GET("/", healthHandler.Health)
		health.GET("/ready", healthHandler.Ready)
		health.GET("/live", healthHandler.Live)
	}

	// Stats endpoint (no authentication required for monitoring)
	r.GET("/stats", statsHandler.GetLoadBalancerStats)

	// Metrics endpoint (no authentication required)
	r.GET("/metrics", handlers.PrometheusHandler())

	// API v1 routes (authentication required)
	v1 := r.Group("/api/v1")
	v1.Use(authMiddleware.Authenticate())
	v1.Use(middleware.RequestTracing(logger))
	v1.Use(rateLimiter.UserRateLimit(200)) // 200 requests per minute per user
	{
		// Object Management Service routes
		objects := v1.Group("/objects")
		objects.Use(circuitBreaker.ObjectManagementCircuitBreaker())
		objects.Use(authMiddleware.RequirePermission("objects", "read"))
		{
			objects.GET("/", handlers.ProxyHandlerWithLoadBalancing("object-management", lb, logger))
			objects.GET("/:objectName", handlers.ProxyHandlerWithLoadBalancing("object-management", lb, logger))
			objects.GET("/:objectName/instances", handlers.ProxyHandlerWithLoadBalancing("object-management", lb, logger))
			objects.GET("/:objectName/instances/:id", handlers.ProxyHandlerWithLoadBalancing("object-management", lb, logger))
		}

		// Object creation/modification routes (require write permission)
		objectsWrite := v1.Group("/objects")
		objectsWrite.Use(circuitBreaker.ObjectManagementCircuitBreaker())
		objectsWrite.Use(authMiddleware.RequirePermission("objects", "write"))
		{
			objectsWrite.POST("/", handlers.ProxyHandlerWithLoadBalancing("object-management", lb, logger))
			objectsWrite.PUT("/:objectName", handlers.ProxyHandlerWithLoadBalancing("object-management", lb, logger))
			objectsWrite.POST("/:objectName/instances", handlers.ProxyHandlerWithLoadBalancing("object-management", lb, logger))
			objectsWrite.PUT("/:objectName/instances/:id", handlers.ProxyHandlerWithLoadBalancing("object-management", lb, logger))
			objectsWrite.POST("/:objectName/instances/batch", handlers.ProxyHandlerWithLoadBalancing("object-management", lb, logger))
		}

		// Object deletion routes (require delete permission)
		objectsDelete := v1.Group("/objects")
		objectsDelete.Use(circuitBreaker.ObjectManagementCircuitBreaker())
		objectsDelete.Use(authMiddleware.RequirePermission("objects", "delete"))
		{
			objectsDelete.DELETE("/:objectName", handlers.ProxyHandlerWithLoadBalancing("object-management", lb, logger))
			objectsDelete.DELETE("/:objectName/instances/:id", handlers.ProxyHandlerWithLoadBalancing("object-management", lb, logger))
		}

		// User Management Service routes
		users := v1.Group("/users")
		users.Use(circuitBreaker.UserManagementCircuitBreaker())
		users.Use(authMiddleware.RequireRole("admin", "user_manager"))
		{
			users.GET("/", handlers.ProxyHandlerWithLoadBalancing("user-management", lb, logger))
			users.POST("/", handlers.ProxyHandlerWithLoadBalancing("user-management", lb, logger))
			users.GET("/:id", handlers.ProxyHandlerWithLoadBalancing("user-management", lb, logger))
			users.PUT("/:id", handlers.ProxyHandlerWithLoadBalancing("user-management", lb, logger))
			users.DELETE("/:id", handlers.ProxyHandlerWithLoadBalancing("user-management", lb, logger))
		}

		// Role and permission routes (admin only)
		roles := v1.Group("/roles")
		roles.Use(circuitBreaker.UserManagementCircuitBreaker())
		roles.Use(authMiddleware.RequireRole("admin"))
		{
			roles.GET("/", handlers.ProxyHandlerWithLoadBalancing("user-management", lb, logger))
			roles.POST("/", handlers.ProxyHandlerWithLoadBalancing("user-management", lb, logger))
			roles.GET("/:id", handlers.ProxyHandlerWithLoadBalancing("user-management", lb, logger))
			roles.PUT("/:id", handlers.ProxyHandlerWithLoadBalancing("user-management", lb, logger))
			roles.DELETE("/:id", handlers.ProxyHandlerWithLoadBalancing("user-management", lb, logger))
		}

		// UI Configuration Service routes
		ui := v1.Group("/ui")
		ui.Use(circuitBreaker.UIConfigurationCircuitBreaker())
		{
			// Layout read access
			uiRead := ui.Group("")
			uiRead.Use(authMiddleware.RequirePermission("ui_config", "read"))
			{
				uiRead.GET("/layouts/:objectType", handlers.ProxyHandlerWithLoadBalancing("ui-configuration", lb, logger))
				uiRead.GET("/themes", handlers.ProxyHandlerWithLoadBalancing("ui-configuration", lb, logger))
			}

			// Layout write access (admin or ui_manager)
			uiWrite := ui.Group("")
			uiWrite.Use(authMiddleware.RequireRole("admin", "ui_manager"))
			{
				uiWrite.POST("/layouts", handlers.ProxyHandlerWithLoadBalancing("ui-configuration", lb, logger))
				uiWrite.PUT("/layouts/:id", handlers.ProxyHandlerWithLoadBalancing("ui-configuration", lb, logger))
				uiWrite.DELETE("/layouts/:id", handlers.ProxyHandlerWithLoadBalancing("ui-configuration", lb, logger))
			}

			// User preferences (users can manage their own preferences)
			ui.GET("/preferences/:userId", handlers.ProxyHandlerWithLoadBalancing("ui-configuration", lb, logger))
			ui.PUT("/preferences/:userId", handlers.ProxyHandlerWithLoadBalancing("ui-configuration", lb, logger))
		}
	}

	// Authentication routes (no authentication required for login)
	auth := r.Group("/api/v1/auth")
	auth.Use(circuitBreaker.UserManagementCircuitBreaker())
	{
		auth.POST("/login", handlers.ProxyHandlerWithLoadBalancing("user-management", lb, logger))
		auth.POST("/sso/:provider", handlers.ProxyHandlerWithLoadBalancing("user-management", lb, logger))
		auth.POST("/sso/callback", handlers.ProxyHandlerWithLoadBalancing("user-management", lb, logger))

		// Logout and refresh require authentication
		authProtected := auth.Group("")
		authProtected.Use(authMiddleware.Authenticate())
		{
			authProtected.POST("/logout", handlers.ProxyHandlerWithLoadBalancing("user-management", lb, logger))
			authProtected.POST("/refresh", handlers.ProxyHandlerWithLoadBalancing("user-management", lb, logger))
		}
	}
}
