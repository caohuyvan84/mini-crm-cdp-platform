package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mini-crm-cdp/api-gateway/internal/config"
	"github.com/mini-crm-cdp/api-gateway/internal/loadbalancer"
	"github.com/mini-crm-cdp/api-gateway/internal/middleware"
	"github.com/mini-crm-cdp/api-gateway/internal/router"
	"github.com/mini-crm-cdp/api-gateway/pkg/logger"
	"github.com/mini-crm-cdp/api-gateway/pkg/redis"
)

func main() {
	// Initialize configuration
	cfg := config.Load()

	// Initialize logger
	logger := logger.New(cfg.LogLevel)

	// Initialize Redis client
	redisClient := redis.NewClient(cfg.Redis)

	// Test Redis connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := redisClient.Ping(ctx).Err(); err != nil {
		logger.WithError(err).Fatal("Failed to connect to Redis")
	}

	// Initialize load balancer
	lb := loadbalancer.NewLoadBalancer(logger)

	// Add services to load balancer
	if err := lb.AddService("object-management", cfg.Services.ObjectManagement); err != nil {
		logger.WithError(err).Fatal("Failed to add Object Management Service to load balancer")
	}
	if err := lb.AddService("user-management", cfg.Services.UserManagement); err != nil {
		logger.WithError(err).Fatal("Failed to add User Management Service to load balancer")
	}
	if err := lb.AddService("ui-configuration", cfg.Services.UIConfiguration); err != nil {
		logger.WithError(err).Fatal("Failed to add UI Configuration Service to load balancer")
	}

	// Start health checking in background
	healthCtx, healthCancel := context.WithCancel(context.Background())
	defer healthCancel()
	go lb.HealthCheck(healthCtx)

	// Set Gin mode
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize Gin router
	r := gin.New()

	// Add middleware
	r.Use(middleware.Logger(logger))
	r.Use(middleware.Recovery(logger))
	r.Use(middleware.CORS())
	r.Use(middleware.RequestID())

	// Setup routes
	router.SetupRoutes(r, cfg, logger, redisClient, lb)

	// Create HTTP server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      r,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	// Start server in a goroutine
	go func() {
		logger.WithField("port", cfg.Port).Info("Starting API Gateway server")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.WithError(err).Fatal("Failed to start server")
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel = context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.WithError(err).Fatal("Server forced to shutdown")
	}

	logger.Info("Server exited")
}
