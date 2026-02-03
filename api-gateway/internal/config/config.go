package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all configuration for the API Gateway
type Config struct {
	Environment  string
	Port         int
	LogLevel     string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration

	// Keycloak configuration
	Keycloak KeycloakConfig

	// Redis configuration
	Redis RedisConfig

	// Service endpoints
	Services ServiceConfig

	// Rate limiting
	RateLimit RateLimitConfig
}

// KeycloakConfig holds Keycloak-specific configuration
type KeycloakConfig struct {
	URL          string
	Realm        string
	ClientID     string
	ClientSecret string
}

// RedisConfig holds Redis-specific configuration
type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

// ServiceConfig holds downstream service endpoints
type ServiceConfig struct {
	ObjectManagement []string `json:"objectManagement"`
	UserManagement   []string `json:"userManagement"`
	UIConfiguration  []string `json:"uiConfiguration"`
}

// RateLimitConfig holds rate limiting configuration
type RateLimitConfig struct {
	RequestsPerMinute int
	BurstSize         int
}

// Load loads configuration from environment variables with defaults
func Load() *Config {
	return &Config{
		Environment:  getEnv("ENVIRONMENT", "development"),
		Port:         getEnvAsInt("PORT", 8080),
		LogLevel:     getEnv("LOG_LEVEL", "info"),
		ReadTimeout:  getEnvAsDuration("READ_TIMEOUT", "15s"),
		WriteTimeout: getEnvAsDuration("WRITE_TIMEOUT", "15s"),
		IdleTimeout:  getEnvAsDuration("IDLE_TIMEOUT", "60s"),

		Keycloak: KeycloakConfig{
			URL:          getEnv("KEYCLOAK_URL", "http://localhost:8081"),
			Realm:        getEnv("KEYCLOAK_REALM", "crm"),
			ClientID:     getEnv("KEYCLOAK_CLIENT_ID", "crm-api"),
			ClientSecret: getEnv("KEYCLOAK_CLIENT_SECRET", "crm-api-secret"),
		},

		Redis: RedisConfig{
			Addr:     getEnv("REDIS_ADDR", "localhost:6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvAsInt("REDIS_DB", 0),
		},

		Services: ServiceConfig{
			ObjectManagement: getEnvAsStringSlice("OBJECT_MANAGEMENT_SERVICE", []string{"http://localhost:8082"}),
			UserManagement:   getEnvAsStringSlice("USER_MANAGEMENT_SERVICE", []string{"http://localhost:8083"}),
			UIConfiguration:  getEnvAsStringSlice("UI_CONFIGURATION_SERVICE", []string{"http://localhost:8084"}),
		},

		RateLimit: RateLimitConfig{
			RequestsPerMinute: getEnvAsInt("RATE_LIMIT_RPM", 1000),
			BurstSize:         getEnvAsInt("RATE_LIMIT_BURST", 100),
		},
	}
}

// Helper functions for environment variable parsing
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvAsDuration(key string, defaultValue string) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	duration, _ := time.ParseDuration(defaultValue)
	return duration
}
func getEnvAsStringSlice(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		// Split by comma and trim spaces
		parts := strings.Split(value, ",")
		result := make([]string, 0, len(parts))
		for _, part := range parts {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				result = append(result, trimmed)
			}
		}
		if len(result) > 0 {
			return result
		}
	}
	return defaultValue
}
