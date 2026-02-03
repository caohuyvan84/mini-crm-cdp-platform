package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"object-management-service/internal/domain"
)

// InstanceService implements the ObjectInstanceService interface
type InstanceService struct {
	instanceRepo      domain.ObjectInstanceRepository
	schemaRepo        domain.ObjectSchemaRepository
	validationService domain.ValidationService
	cacheService      domain.CacheService
	logger            *logrus.Logger
}

// NewInstanceService creates a new instance service
func NewInstanceService(
	instanceRepo domain.ObjectInstanceRepository,
	schemaRepo domain.ObjectSchemaRepository,
	validationService domain.ValidationService,
	cacheService domain.CacheService,
	logger *logrus.Logger,
) *InstanceService {
	return &InstanceService{
		instanceRepo:      instanceRepo,
		schemaRepo:        schemaRepo,
		validationService: validationService,
		cacheService:      cacheService,
		logger:            logger,
	}
}

// CreateInstance creates a new object instance
func (s *InstanceService) CreateInstance(ctx context.Context, objectType string, data map[string]interface{}, createdBy uuid.UUID) (*domain.ObjectInstance, error) {
	// Get object schema
	schema, err := s.schemaRepo.GetSchema(ctx, objectType)
	if err != nil {
		return nil, fmt.Errorf("failed to get schema: %w", err)
	}
	if schema == nil {
		return nil, fmt.Errorf("schema not found: %s", objectType)
	}

	// Create instance object
	instance := &domain.ObjectInstance{
		ObjectType: objectType,
		Data:       data,
		CreatedBy:  createdBy,
		UpdatedBy:  createdBy,
	}

	// Validate instance
	validationResult := s.validationService.ValidateInstance(ctx, schema, instance)
	if !validationResult.IsValid {
		s.logger.WithFields(logrus.Fields{
			"object_type": objectType,
			"errors":      validationResult.Errors,
		}).Warn("Instance validation failed")
		return nil, fmt.Errorf("instance validation failed: %v", validationResult.Errors)
	}

	// Create instance
	if err := s.instanceRepo.CreateInstance(ctx, instance); err != nil {
		return nil, fmt.Errorf("failed to create instance: %w", err)
	}

	// Cache the instance
	if err := s.cacheService.SetInstance(ctx, instance); err != nil {
		s.logger.WithError(err).WithField("instance_id", instance.ID).Warn("Failed to cache instance")
	}

	s.logger.WithFields(logrus.Fields{
		"instance_id": instance.ID,
		"object_type": objectType,
		"created_by":  createdBy,
	}).Info("Instance created successfully")

	return instance, nil
}

// GetInstance retrieves an instance by ID
func (s *InstanceService) GetInstance(ctx context.Context, id uuid.UUID) (*domain.ObjectInstance, error) {
	// Try cache first
	instance, err := s.cacheService.GetInstance(ctx, id)
	if err != nil {
		s.logger.WithError(err).WithField("instance_id", id).Warn("Failed to get instance from cache")
	}
	if instance != nil {
		return instance, nil
	}

	// Get from repository
	instance, err = s.instanceRepo.GetInstance(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get instance: %w", err)
	}
	if instance == nil {
		return nil, fmt.Errorf("instance not found: %s", id)
	}

	// Cache the instance
	if err := s.cacheService.SetInstance(ctx, instance); err != nil {
		s.logger.WithError(err).WithField("instance_id", id).Warn("Failed to cache instance")
	}

	return instance, nil
}

// UpdateInstance updates an existing instance
func (s *InstanceService) UpdateInstance(ctx context.Context, id uuid.UUID, data map[string]interface{}, updatedBy uuid.UUID) (*domain.ObjectInstance, error) {
	// Get existing instance
	existingInstance, err := s.instanceRepo.GetInstance(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get existing instance: %w", err)
	}
	if existingInstance == nil {
		return nil, fmt.Errorf("instance not found: %s", id)
	}

	// Get object schema
	schema, err := s.schemaRepo.GetSchema(ctx, existingInstance.ObjectType)
	if err != nil {
		return nil, fmt.Errorf("failed to get schema: %w", err)
	}
	if schema == nil {
		return nil, fmt.Errorf("schema not found: %s", existingInstance.ObjectType)
	}

	// Create updated instance
	updatedInstance := &domain.ObjectInstance{
		ID:         id,
		ObjectType: existingInstance.ObjectType,
		Data:       data,
		CreatedAt:  existingInstance.CreatedAt,
		CreatedBy:  existingInstance.CreatedBy,
		UpdatedBy:  updatedBy,
	}

	// Validate updated instance
	validationResult := s.validationService.ValidateInstanceUpdate(ctx, schema, existingInstance, updatedInstance)
	if !validationResult.IsValid {
		s.logger.WithFields(logrus.Fields{
			"instance_id": id,
			"object_type": existingInstance.ObjectType,
			"errors":      validationResult.Errors,
		}).Warn("Instance update validation failed")
		return nil, fmt.Errorf("instance validation failed: %v", validationResult.Errors)
	}

	// Update instance
	if err := s.instanceRepo.UpdateInstance(ctx, updatedInstance); err != nil {
		return nil, fmt.Errorf("failed to update instance: %w", err)
	}

	// Invalidate cache
	if err := s.cacheService.DeleteInstance(ctx, id); err != nil {
		s.logger.WithError(err).WithField("instance_id", id).Warn("Failed to invalidate instance cache")
	}

	// Cache the updated instance
	if err := s.cacheService.SetInstance(ctx, updatedInstance); err != nil {
		s.logger.WithError(err).WithField("instance_id", id).Warn("Failed to cache updated instance")
	}

	s.logger.WithFields(logrus.Fields{
		"instance_id": id,
		"object_type": existingInstance.ObjectType,
		"updated_by":  updatedBy,
	}).Info("Instance updated successfully")

	return updatedInstance, nil
}

// DeleteInstance deletes an instance
func (s *InstanceService) DeleteInstance(ctx context.Context, id uuid.UUID) error {
	// Get existing instance to check dependencies
	existingInstance, err := s.instanceRepo.GetInstance(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get existing instance: %w", err)
	}
	if existingInstance == nil {
		return fmt.Errorf("instance not found: %s", id)
	}

	// TODO: Check for dependencies/relationships before deletion
	// This would require the relationship repository to be available

	// Delete instance
	if err := s.instanceRepo.DeleteInstance(ctx, id); err != nil {
		return fmt.Errorf("failed to delete instance: %w", err)
	}

	// Invalidate cache
	if err := s.cacheService.DeleteInstance(ctx, id); err != nil {
		s.logger.WithError(err).WithField("instance_id", id).Warn("Failed to invalidate instance cache")
	}

	s.logger.WithFields(logrus.Fields{
		"instance_id": id,
		"object_type": existingInstance.ObjectType,
	}).Info("Instance deleted successfully")

	return nil
}

// ListInstances retrieves a paginated list of instances
func (s *InstanceService) ListInstances(ctx context.Context, objectType string, page, pageSize int) ([]*domain.ObjectInstance, int64, error) {
	// Validate object type exists
	schema, err := s.schemaRepo.GetSchema(ctx, objectType)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get schema: %w", err)
	}
	if schema == nil {
		return nil, 0, fmt.Errorf("schema not found: %s", objectType)
	}

	// Validate pagination parameters
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 1000 {
		pageSize = 50
	}

	instances, total, err := s.instanceRepo.ListInstances(ctx, objectType, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list instances: %w", err)
	}

	return instances, total, nil
}

// SearchInstances performs a search query on instances
func (s *InstanceService) SearchInstances(ctx context.Context, query *domain.SearchQuery) (*domain.SearchResult, error) {
	// Validate object type exists
	schema, err := s.schemaRepo.GetSchema(ctx, query.ObjectType)
	if err != nil {
		return nil, fmt.Errorf("failed to get schema: %w", err)
	}
	if schema == nil {
		return nil, fmt.Errorf("schema not found: %s", query.ObjectType)
	}

	// Validate pagination parameters
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PageSize < 1 || query.PageSize > 1000 {
		query.PageSize = 50
	}

	// Validate search fields exist in schema
	if err := s.validateSearchFields(schema, query); err != nil {
		return nil, fmt.Errorf("search validation failed: %w", err)
	}

	result, err := s.instanceRepo.SearchInstances(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to search instances: %w", err)
	}

	return result, nil
}

// FullTextSearch performs full-text search on instances
func (s *InstanceService) FullTextSearch(ctx context.Context, objectType, searchText string, page, pageSize int) (*domain.SearchResult, error) {
	// Validate object type exists
	schema, err := s.schemaRepo.GetSchema(ctx, objectType)
	if err != nil {
		return nil, fmt.Errorf("failed to get schema: %w", err)
	}
	if schema == nil {
		return nil, fmt.Errorf("schema not found: %s", objectType)
	}

	// Validate pagination parameters
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 1000 {
		pageSize = 50
	}

	// Validate search text
	if strings.TrimSpace(searchText) == "" {
		return nil, fmt.Errorf("search text cannot be empty")
	}

	result, err := s.instanceRepo.FullTextSearch(ctx, objectType, searchText, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("failed to perform full-text search: %w", err)
	}

	return result, nil
}

// CreateInstancesBatch creates multiple instances in a batch
func (s *InstanceService) CreateInstancesBatch(ctx context.Context, objectType string, instances []map[string]interface{}, createdBy uuid.UUID) ([]*domain.ObjectInstance, error) {
	// Get object schema
	schema, err := s.schemaRepo.GetSchema(ctx, objectType)
	if err != nil {
		return nil, fmt.Errorf("failed to get schema: %w", err)
	}
	if schema == nil {
		return nil, fmt.Errorf("schema not found: %s", objectType)
	}

	// Create instance objects
	var instanceObjects []*domain.ObjectInstance
	for i, data := range instances {
		instance := &domain.ObjectInstance{
			ObjectType: objectType,
			Data:       data,
			CreatedBy:  createdBy,
			UpdatedBy:  createdBy,
		}

		// Validate each instance
		validationResult := s.validationService.ValidateInstance(ctx, schema, instance)
		if !validationResult.IsValid {
			s.logger.WithFields(logrus.Fields{
				"object_type": objectType,
				"index":       i,
				"errors":      validationResult.Errors,
			}).Warn("Batch instance validation failed")
			return nil, fmt.Errorf("instance validation failed at index %d: %v", i, validationResult.Errors)
		}

		instanceObjects = append(instanceObjects, instance)
	}

	// Create instances in batch
	if err := s.instanceRepo.CreateInstancesBatch(ctx, instanceObjects); err != nil {
		return nil, fmt.Errorf("failed to create instances batch: %w", err)
	}

	s.logger.WithFields(logrus.Fields{
		"object_type": objectType,
		"count":       len(instanceObjects),
		"created_by":  createdBy,
	}).Info("Batch instances created successfully")

	return instanceObjects, nil
}

// UpdateInstancesBatch updates multiple instances in a batch
func (s *InstanceService) UpdateInstancesBatch(ctx context.Context, updates []struct {
	ID   uuid.UUID
	Data map[string]interface{}
}, updatedBy uuid.UUID) ([]*domain.ObjectInstance, error) {
	if len(updates) == 0 {
		return []*domain.ObjectInstance{}, nil
	}

	// Get existing instances and validate
	var instanceObjects []*domain.ObjectInstance
	for i, update := range updates {
		existingInstance, err := s.instanceRepo.GetInstance(ctx, update.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get existing instance at index %d: %w", i, err)
		}
		if existingInstance == nil {
			return nil, fmt.Errorf("instance not found at index %d: %s", i, update.ID)
		}

		// Get schema
		schema, err := s.schemaRepo.GetSchema(ctx, existingInstance.ObjectType)
		if err != nil {
			return nil, fmt.Errorf("failed to get schema at index %d: %w", i, err)
		}

		// Create updated instance
		updatedInstance := &domain.ObjectInstance{
			ID:         update.ID,
			ObjectType: existingInstance.ObjectType,
			Data:       update.Data,
			CreatedAt:  existingInstance.CreatedAt,
			CreatedBy:  existingInstance.CreatedBy,
			UpdatedBy:  updatedBy,
		}

		// Validate updated instance
		validationResult := s.validationService.ValidateInstanceUpdate(ctx, schema, existingInstance, updatedInstance)
		if !validationResult.IsValid {
			s.logger.WithFields(logrus.Fields{
				"instance_id": update.ID,
				"index":       i,
				"errors":      validationResult.Errors,
			}).Warn("Batch instance update validation failed")
			return nil, fmt.Errorf("instance validation failed at index %d: %v", i, validationResult.Errors)
		}

		instanceObjects = append(instanceObjects, updatedInstance)
	}

	// Update instances in batch
	if err := s.instanceRepo.UpdateInstancesBatch(ctx, instanceObjects); err != nil {
		return nil, fmt.Errorf("failed to update instances batch: %w", err)
	}

	// Invalidate cache for all updated instances
	for _, instance := range instanceObjects {
		if err := s.cacheService.DeleteInstance(ctx, instance.ID); err != nil {
			s.logger.WithError(err).WithField("instance_id", instance.ID).Warn("Failed to invalidate instance cache")
		}
	}

	s.logger.WithFields(logrus.Fields{
		"count":      len(instanceObjects),
		"updated_by": updatedBy,
	}).Info("Batch instances updated successfully")

	return instanceObjects, nil
}

// DeleteInstancesBatch deletes multiple instances in a batch
func (s *InstanceService) DeleteInstancesBatch(ctx context.Context, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}

	// TODO: Check for dependencies/relationships before deletion
	// This would require the relationship repository to be available

	// Delete instances in batch
	if err := s.instanceRepo.DeleteInstancesBatch(ctx, ids); err != nil {
		return fmt.Errorf("failed to delete instances batch: %w", err)
	}

	// Invalidate cache for all deleted instances
	for _, id := range ids {
		if err := s.cacheService.DeleteInstance(ctx, id); err != nil {
			s.logger.WithError(err).WithField("instance_id", id).Warn("Failed to invalidate instance cache")
		}
	}

	s.logger.WithField("count", len(ids)).Info("Batch instances deleted successfully")

	return nil
}

// validateSearchFields validates that search fields exist in the schema
func (s *InstanceService) validateSearchFields(schema *domain.ObjectSchema, query *domain.SearchQuery) error {
	fieldMap := make(map[string]bool)
	for _, field := range schema.Fields {
		fieldMap[field.Name] = true
	}

	// Add system fields
	fieldMap["created_at"] = true
	fieldMap["updated_at"] = true

	// Validate filter fields
	for _, filter := range query.Filters {
		if !fieldMap[filter.Field] {
			return fmt.Errorf("field '%s' not found in schema", filter.Field)
		}
	}

	// Validate sort field
	if query.SortBy != "" && !fieldMap[query.SortBy] {
		return fmt.Errorf("sort field '%s' not found in schema", query.SortBy)
	}

	return nil
}
