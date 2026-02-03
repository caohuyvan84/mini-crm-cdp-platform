package redis

import (
	"github.com/mini-crm-cdp/api-gateway/internal/config"
	"github.com/redis/go-redis/v9"
)

// NewClient creates a new Redis client
func NewClient(cfg config.RedisConfig) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})
}
