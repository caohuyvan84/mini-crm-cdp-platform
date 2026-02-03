package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"

	"object-management-service/internal/config"
	"object-management-service/internal/domain"
)

// RedisCache implements the CacheService interface using Redis
type RedisCache struct {
	client *redis.Client
	logger *logrus.Logger
}

// NewRedisCache creates a new Redis cache instance
func NewRedisCache(cfg *config.RedisConfig, logger *logrus.Logger) (*RedisCache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         cfg.Address,
		Password:     cfg.Password,
		DB:           cfg.Database,
		MaxRetries:   cfg.MaxRetries,
		PoolSize:     cfg.PoolSize,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	logger.WithFields(logrus.Fields{
		"address":  cfg.Address,
		"database": cfg.Database,
	}).Info("Redis connection established")

	return &RedisCache{
		client: client,
		logger: logger,
	}, nil
}

// Close closes the Redis connection
func (r *RedisCache) Close() error {
	if r.client != nil {
		err := r.client.Close()
		r.logger.Info("Redis connection closed")
		return err
	}
	return nil
}

// GetSchema retrieves a schema from cache
func (r *RedisCache) GetSchema(ctx context.Context, name string) (*domain.ObjectSchema, error) {
	key := fmt.Sprintf("schema:%s", name)

	data, err := r.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // Cache miss
		}
		return nil, fmt.Errorf("failed to get schema from cache: %w", err)
	}

	var schema domain.ObjectSchema
	if err := json.Unmarshal([]byte(data), &schema); err != nil {
		return nil, fmt.Errorf("failed to unmarshal schema: %w", err)
	}

	return &schema, nil
}

// SetSchema stores a schema in cache
func (r *RedisCache) SetSchema(ctx context.Context, schema *domain.ObjectSchema) error {
	key := fmt.Sprintf("schema:%s", schema.Name)

	data, err := json.Marshal(schema)
	if err != nil {
		return fmt.Errorf("failed to marshal schema: %w", err)
	}

	// Cache for 1 hour
	if err := r.client.Set(ctx, key, data, time.Hour).Err(); err != nil {
		return fmt.Errorf("failed to set schema in cache: %w", err)
	}

	return nil
}

// DeleteSchema removes a schema from cache
func (r *RedisCache) DeleteSchema(ctx context.Context, name string) error {
	key := fmt.Sprintf("schema:%s", name)

	if err := r.client.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to delete schema from cache: %w", err)
	}

	return nil
}

// GetInstance retrieves an instance from cache
func (r *RedisCache) GetInstance(ctx context.Context, id uuid.UUID) (*domain.ObjectInstance, error) {
	key := fmt.Sprintf("instance:%s", id.String())

	data, err := r.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // Cache miss
		}
		return nil, fmt.Errorf("failed to get instance from cache: %w", err)
	}

	var instance domain.ObjectInstance
	if err := json.Unmarshal([]byte(data), &instance); err != nil {
		return nil, fmt.Errorf("failed to unmarshal instance: %w", err)
	}

	return &instance, nil
}

// SetInstance stores an instance in cache
func (r *RedisCache) SetInstance(ctx context.Context, instance *domain.ObjectInstance) error {
	key := fmt.Sprintf("instance:%s", instance.ID.String())

	data, err := json.Marshal(instance)
	if err != nil {
		return fmt.Errorf("failed to marshal instance: %w", err)
	}

	// Cache for 30 minutes
	if err := r.client.Set(ctx, key, data, 30*time.Minute).Err(); err != nil {
		return fmt.Errorf("failed to set instance in cache: %w", err)
	}

	return nil
}

// DeleteInstance removes an instance from cache
func (r *RedisCache) DeleteInstance(ctx context.Context, id uuid.UUID) error {
	key := fmt.Sprintf("instance:%s", id.String())

	if err := r.client.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to delete instance from cache: %w", err)
	}

	return nil
}

// GetSearchResult retrieves a search result from cache
func (r *RedisCache) GetSearchResult(ctx context.Context, queryHash string) (*domain.SearchResult, error) {
	key := fmt.Sprintf("search:%s", queryHash)

	data, err := r.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // Cache miss
		}
		return nil, fmt.Errorf("failed to get search result from cache: %w", err)
	}

	var result domain.SearchResult
	if err := json.Unmarshal([]byte(data), &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal search result: %w", err)
	}

	return &result, nil
}

// SetSearchResult stores a search result in cache
func (r *RedisCache) SetSearchResult(ctx context.Context, queryHash string, result *domain.SearchResult) error {
	key := fmt.Sprintf("search:%s", queryHash)

	data, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("failed to marshal search result: %w", err)
	}

	// Cache for 10 minutes
	if err := r.client.Set(ctx, key, data, 10*time.Minute).Err(); err != nil {
		return fmt.Errorf("failed to set search result in cache: %w", err)
	}

	return nil
}

// InvalidatePattern removes all keys matching a pattern
func (r *RedisCache) InvalidatePattern(ctx context.Context, pattern string) error {
	keys, err := r.client.Keys(ctx, pattern).Result()
	if err != nil {
		return fmt.Errorf("failed to get keys for pattern %s: %w", pattern, err)
	}

	if len(keys) > 0 {
		if err := r.client.Del(ctx, keys...).Err(); err != nil {
			return fmt.Errorf("failed to delete keys: %w", err)
		}
	}

	return nil
}

// Clear removes all cached data
func (r *RedisCache) Clear(ctx context.Context) error {
	if err := r.client.FlushDB(ctx).Err(); err != nil {
		return fmt.Errorf("failed to clear cache: %w", err)
	}

	return nil
}

// Health checks the health of the Redis connection
func (r *RedisCache) Health(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

// Get retrieves a value from cache
func (r *RedisCache) Get(ctx context.Context, key string) (string, error) {
	result, err := r.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return "", nil // Cache miss
		}
		return "", fmt.Errorf("failed to get value from cache: %w", err)
	}
	return result, nil
}

// Set stores a value in cache with expiration
func (r *RedisCache) Set(ctx context.Context, key, value string, expiration time.Duration) error {
	if err := r.client.Set(ctx, key, value, expiration).Err(); err != nil {
		return fmt.Errorf("failed to set value in cache: %w", err)
	}
	return nil
}

// Delete removes a key from cache
func (r *RedisCache) Delete(ctx context.Context, key string) error {
	if err := r.client.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to delete key from cache: %w", err)
	}
	return nil
}

// DeletePattern removes all keys matching a pattern
func (r *RedisCache) DeletePattern(ctx context.Context, pattern string) error {
	return r.InvalidatePattern(ctx, pattern)
}

// FlushAll removes all cached data
func (r *RedisCache) FlushAll(ctx context.Context) error {
	return r.Clear(ctx)
}
