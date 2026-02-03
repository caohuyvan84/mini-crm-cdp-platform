package service

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"object-management-service/internal/domain"
	"object-management-service/internal/infrastructure/cache"
)

// CacheService implements the domain.CacheService interface
type CacheService struct {
	cache  *cache.RedisCache
	logger *logrus.Logger
}

// NewCacheService creates a new cache service
func NewCacheService(cache *cache.RedisCache, logger *logrus.Logger) *CacheService {
	return &CacheService{
		cache:  cache,
		logger: logger,
	}
}

// Schema caching

// GetSchema retrieves a schema from cache
func (s *CacheService) GetSchema(ctx context.Context, name string) (*domain.ObjectSchema, error) {
	key := fmt.Sprintf("schema:%s", name)

	data, err := s.cache.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	if data == "" {
		return nil, nil // Cache miss
	}

	var schema domain.ObjectSchema
	if err := json.Unmarshal([]byte(data), &schema); err != nil {
		s.logger.WithError(err).WithField("key", key).Warn("Failed to unmarshal cached schema")
		return nil, err
	}

	return &schema, nil
}

// SetSchema stores a schema in cache
func (s *CacheService) SetSchema(ctx context.Context, schema *domain.ObjectSchema) error {
	key := fmt.Sprintf("schema:%s", schema.Name)

	data, err := json.Marshal(schema)
	if err != nil {
		return err
	}

	// Cache for 1 hour
	return s.cache.Set(ctx, key, string(data), time.Hour)
}

// DeleteSchema removes a schema from cache
func (s *CacheService) DeleteSchema(ctx context.Context, name string) error {
	key := fmt.Sprintf("schema:%s", name)
	return s.cache.Delete(ctx, key)
}

// Instance caching

// GetInstance retrieves an instance from cache
func (s *CacheService) GetInstance(ctx context.Context, id uuid.UUID) (*domain.ObjectInstance, error) {
	key := fmt.Sprintf("instance:%s", id.String())

	data, err := s.cache.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	if data == "" {
		return nil, nil // Cache miss
	}

	var instance domain.ObjectInstance
	if err := json.Unmarshal([]byte(data), &instance); err != nil {
		s.logger.WithError(err).WithField("key", key).Warn("Failed to unmarshal cached instance")
		return nil, err
	}

	return &instance, nil
}

// SetInstance stores an instance in cache
func (s *CacheService) SetInstance(ctx context.Context, instance *domain.ObjectInstance) error {
	key := fmt.Sprintf("instance:%s", instance.ID.String())

	data, err := json.Marshal(instance)
	if err != nil {
		return err
	}

	// Cache for 30 minutes
	return s.cache.Set(ctx, key, string(data), 30*time.Minute)
}

// DeleteInstance removes an instance from cache
func (s *CacheService) DeleteInstance(ctx context.Context, id uuid.UUID) error {
	key := fmt.Sprintf("instance:%s", id.String())
	return s.cache.Delete(ctx, key)
}

// Query result caching

// GetSearchResult retrieves a search result from cache
func (s *CacheService) GetSearchResult(ctx context.Context, queryHash string) (*domain.SearchResult, error) {
	key := fmt.Sprintf("search:%s", queryHash)

	data, err := s.cache.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	if data == "" {
		return nil, nil // Cache miss
	}

	var result domain.SearchResult
	if err := json.Unmarshal([]byte(data), &result); err != nil {
		s.logger.WithError(err).WithField("key", key).Warn("Failed to unmarshal cached search result")
		return nil, err
	}

	return &result, nil
}

// SetSearchResult stores a search result in cache
func (s *CacheService) SetSearchResult(ctx context.Context, queryHash string, result *domain.SearchResult) error {
	key := fmt.Sprintf("search:%s", queryHash)

	data, err := json.Marshal(result)
	if err != nil {
		return err
	}

	// Cache for 5 minutes
	return s.cache.Set(ctx, key, string(data), 5*time.Minute)
}

// Cache management

// InvalidatePattern removes all keys matching a pattern
func (s *CacheService) InvalidatePattern(ctx context.Context, pattern string) error {
	// Redis cache implementation should handle pattern deletion
	return s.cache.DeletePattern(ctx, pattern)
}

// Clear removes all cached data
func (s *CacheService) Clear(ctx context.Context) error {
	return s.cache.FlushAll(ctx)
}

// Helper functions

// GenerateQueryHash generates a hash for a search query for caching
func GenerateQueryHash(query *domain.SearchQuery) string {
	data, _ := json.Marshal(query)
	hash := md5.Sum(data)
	return fmt.Sprintf("%x", hash)
}
