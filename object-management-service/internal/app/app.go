package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"object-management-service/internal/config"
	"object-management-service/internal/handlers"
	"object-management-service/internal/infrastructure/cache"
	"object-management-service/internal/infrastructure/database"
	"object-management-service/internal/infrastructure/search"
	"object-management-service/internal/repository"
	"object-management-service/internal/service"
)

// App represents the main application
type App struct {
	config              *config.Config
	logger              *logrus.Logger
	server              *http.Server
	db                  *database.Connection
	cache               *cache.RedisCache
	searchClient        *search.ElasticsearchClient
	schemaRepo          *repository.SchemaRepository
	instanceRepo        *repository.InstanceRepository
	relationshipRepo    *repository.RelationshipRepository
	validationService   *service.ValidationService
	cacheService        *service.CacheService
	schemaService       *service.SchemaService
	instanceService     *service.InstanceService
	relationshipService *service.RelationshipService
}

// New creates a new application instance
func New() (*App, error) {
	// Load configuration
	cfg := config.Load()

	// Setup logger
	logger := setupLogger(cfg.Logging)

	// Create database connection
	db, err := database.NewConnection(&cfg.Database, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Create Redis cache
	redisCache, err := cache.NewRedisCache(&cfg.Redis, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	// Create Elasticsearch client (optional)
	var searchClient *search.ElasticsearchClient
	if cfg.Elasticsearch.Enabled {
		searchClient, err = search.NewElasticsearchClient(cfg.Elasticsearch.Addresses, logger)
		if err != nil {
			logger.WithError(err).Warn("Failed to connect to Elasticsearch, search functionality will be limited")
			searchClient = nil
		}
	}

	// Create repositories
	schemaRepo := repository.NewSchemaRepository(db.Pool, logger)

	var instanceRepo *repository.InstanceRepository
	if searchClient != nil {
		instanceRepo = repository.NewInstanceRepository(db.Pool, searchClient, logger)
	} else {
		instanceRepo = repository.NewInstanceRepository(db.Pool, nil, logger)
	}

	relationshipRepo := repository.NewRelationshipRepository(db.Pool, logger)

	// Create services
	validationService := service.NewValidationService(logger)
	cacheService := service.NewCacheService(redisCache, logger)
	schemaService := service.NewSchemaService(schemaRepo, validationService, cacheService, logger)
	instanceService := service.NewInstanceService(instanceRepo, schemaRepo, validationService, cacheService, logger)
	relationshipService := service.NewRelationshipService(relationshipRepo, instanceRepo, schemaRepo, logger)

	// Setup HTTP server
	router := setupRouter(cfg, logger, schemaService, instanceService, relationshipService)
	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	return &App{
		config:              cfg,
		logger:              logger,
		server:              server,
		db:                  db,
		cache:               redisCache,
		searchClient:        searchClient,
		schemaRepo:          schemaRepo,
		instanceRepo:        instanceRepo,
		relationshipRepo:    relationshipRepo,
		validationService:   validationService,
		cacheService:        cacheService,
		schemaService:       schemaService,
		instanceService:     instanceService,
		relationshipService: relationshipService,
	}, nil
}

// Run starts the application
func (a *App) Run() error {
	// Start HTTP server
	go func() {
		a.logger.WithField("port", a.config.Server.Port).Info("Starting HTTP server")
		if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			a.logger.WithError(err).Fatal("Failed to start HTTP server")
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	a.logger.Info("Shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := a.server.Shutdown(ctx); err != nil {
		a.logger.WithError(err).Error("Server forced to shutdown")
		return err
	}

	a.logger.Info("Server exited")
	return nil
}

// Close closes all connections and resources
func (a *App) Close() error {
	if a.db != nil {
		a.db.Close()
	}
	if a.cache != nil {
		a.cache.Close()
	}
	// Elasticsearch client doesn't need explicit closing
	return nil
}

// setupLogger configures the application logger
func setupLogger(cfg config.LoggingConfig) *logrus.Logger {
	logger := logrus.New()

	// Set log level
	level, err := logrus.ParseLevel(cfg.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	logger.SetLevel(level)

	// Set log format
	if cfg.Format == "json" {
		logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
		})
	} else {
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: time.RFC3339,
		})
	}

	return logger
}

// setupRouter configures the HTTP router
func setupRouter(cfg *config.Config, logger *logrus.Logger, schemaService *service.SchemaService, instanceService *service.InstanceService, relationshipService *service.RelationshipService) *gin.Engine {
	// Set Gin mode
	if logger.Level == logrus.DebugLevel {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Add middleware
	router.Use(gin.Recovery())
	router.Use(corsMiddleware())
	router.Use(loggingMiddleware(logger))
	router.Use(authMiddleware()) // Mock auth middleware for now

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"timestamp": time.Now().UTC(),
			"service":   "object-management-service",
		})
	})

	// Create handlers
	schemaHandler := handlers.NewSchemaHandler(schemaService, logger)
	instanceHandler := handlers.NewInstanceHandler(instanceService, logger)
	relationshipHandler := handlers.NewRelationshipHandler(relationshipService, logger)

	// API routes
	v1 := router.Group("/v1")
	{
		// Object schema routes
		objects := v1.Group("/objects")
		{
			objects.GET("", schemaHandler.ListSchemas)
			objects.POST("", schemaHandler.CreateSchema)
			objects.GET("/:name", schemaHandler.GetSchema)
			objects.PUT("/:name", schemaHandler.UpdateSchema)
			objects.DELETE("/:name", schemaHandler.DeleteSchema)

			// Object instance routes
			objects.GET("/:objectType/instances", instanceHandler.ListInstances)
			objects.POST("/:objectType/instances", instanceHandler.CreateInstance)
			objects.POST("/:objectType/instances/search", instanceHandler.SearchInstances)
			objects.POST("/:objectType/instances/full-text-search", instanceHandler.FullTextSearch)
			objects.POST("/:objectType/instances/batch", instanceHandler.BatchCreateInstances)
			objects.PUT("/instances/batch", instanceHandler.BatchUpdateInstances)
			objects.DELETE("/instances/batch", instanceHandler.BatchDeleteInstances)
			objects.GET("/:objectType/instances/:id", instanceHandler.GetInstance)
			objects.PUT("/:objectType/instances/:id", instanceHandler.UpdateInstance)
			objects.DELETE("/:objectType/instances/:id", instanceHandler.DeleteInstance)

			// Relationship routes
			objects.GET("/:objectType/instances/:id/relationships", relationshipHandler.GetInstanceRelationships)
			objects.POST("/:objectType/instances/:id/relationships", relationshipHandler.CreateRelationship)
			objects.DELETE("/relationships/:id", relationshipHandler.DeleteRelationship)
		}
	}

	return router
}

// corsMiddleware adds CORS headers
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Header("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// loggingMiddleware adds request logging
func loggingMiddleware(logger *logrus.Logger) gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		logger.WithFields(logrus.Fields{
			"status_code": param.StatusCode,
			"latency":     param.Latency,
			"client_ip":   param.ClientIP,
			"method":      param.Method,
			"path":        param.Path,
			"user_agent":  param.Request.UserAgent(),
			"error":       param.ErrorMessage,
		}).Info("HTTP Request")
		return ""
	})
}

// authMiddleware adds mock authentication (for development)
func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// For now, set a mock user ID
		// In production, this would validate JWT tokens and extract user info
		c.Set("user_id", "00000000-0000-0000-0000-000000000001")
		c.Next()
	}
}
