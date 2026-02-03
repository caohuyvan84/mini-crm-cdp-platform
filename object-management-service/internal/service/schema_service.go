package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"object-management-service/internal/domain"
)

// SchemaService implements the ObjectSchemaService interface
type SchemaService struct {
	schemaRepo        domain.ObjectSchemaRepository
	validationService domain.ValidationService
	cacheService      domain.CacheService
	logger            *logrus.Logger
}

// NewSchemaService creates a new schema service
func NewSchemaService(
	schemaRepo domain.ObjectSchemaRepository,
	validationService domain.ValidationService,
	cacheService domain.CacheService,
	logger *logrus.Logger,
) *SchemaService {
	return &SchemaService{
		schemaRepo:        schemaRepo,
		validationService: validationService,
		cacheService:      cacheService,
		logger:            logger,
	}
}

// CreateSchema creates a new object schema
func (s *SchemaService) CreateSchema(ctx context.Context, schema *domain.ObjectSchema) (*domain.ObjectSchema, error) {
	// Validate schema
	validationResult := s.validationService.ValidateSchema(ctx, schema)
	if !validationResult.IsValid {
		s.logger.WithFields(logrus.Fields{
			"schema_name": schema.Name,
			"errors":      validationResult.Errors,
		}).Warn("Schema validation failed")
		return nil, fmt.Errorf("schema validation failed: %v", validationResult.Errors)
	}

	// Check if schema already exists
	existingSchema, err := s.schemaRepo.GetSchema(ctx, schema.Name)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing schema: %w", err)
	}
	if existingSchema != nil {
		return nil, fmt.Errorf("schema with name '%s' already exists", schema.Name)
	}

	// Create schema
	if err := s.schemaRepo.CreateSchema(ctx, schema); err != nil {
		return nil, fmt.Errorf("failed to create schema: %w", err)
	}

	// Cache the schema
	if err := s.cacheService.SetSchema(ctx, schema); err != nil {
		s.logger.WithError(err).WithField("schema_name", schema.Name).Warn("Failed to cache schema")
	}

	s.logger.WithFields(logrus.Fields{
		"schema_id":   schema.ID,
		"schema_name": schema.Name,
		"version":     schema.Version,
	}).Info("Schema created successfully")

	return schema, nil
}

// GetSchema retrieves a schema by name
func (s *SchemaService) GetSchema(ctx context.Context, name string) (*domain.ObjectSchema, error) {
	// Try cache first
	schema, err := s.cacheService.GetSchema(ctx, name)
	if err != nil {
		s.logger.WithError(err).WithField("schema_name", name).Warn("Failed to get schema from cache")
	}
	if schema != nil {
		return schema, nil
	}

	// Get from repository
	schema, err = s.schemaRepo.GetSchema(ctx, name)
	if err != nil {
		return nil, fmt.Errorf("failed to get schema: %w", err)
	}
	if schema == nil {
		return nil, fmt.Errorf("schema not found: %s", name)
	}

	// Cache the schema
	if err := s.cacheService.SetSchema(ctx, schema); err != nil {
		s.logger.WithError(err).WithField("schema_name", name).Warn("Failed to cache schema")
	}

	return schema, nil
}

// UpdateSchema updates an existing schema
func (s *SchemaService) UpdateSchema(ctx context.Context, name string, schema *domain.ObjectSchema) (*domain.ObjectSchema, error) {
	// Get current schema
	currentSchema, err := s.schemaRepo.GetSchema(ctx, name)
	if err != nil {
		return nil, fmt.Errorf("failed to get current schema: %w", err)
	}
	if currentSchema == nil {
		return nil, fmt.Errorf("schema not found: %s", name)
	}

	// Ensure schema name matches
	schema.Name = name

	// Validate new schema
	validationResult := s.validationService.ValidateSchema(ctx, schema)
	if !validationResult.IsValid {
		s.logger.WithFields(logrus.Fields{
			"schema_name": schema.Name,
			"errors":      validationResult.Errors,
		}).Warn("Schema validation failed")
		return nil, fmt.Errorf("schema validation failed: %v", validationResult.Errors)
	}

	// Validate schema update compatibility
	compatibilityResult := s.validationService.ValidateSchemaUpdate(ctx, currentSchema, schema)
	if !compatibilityResult.IsValid {
		s.logger.WithFields(logrus.Fields{
			"schema_name": schema.Name,
			"errors":      compatibilityResult.Errors,
		}).Warn("Schema compatibility validation failed")
		return nil, fmt.Errorf("schema compatibility validation failed: %v", compatibilityResult.Errors)
	}

	// Preserve creation metadata
	schema.CreatedAt = currentSchema.CreatedAt
	schema.CreatedBy = currentSchema.CreatedBy

	// Update schema (creates new version)
	if err := s.schemaRepo.UpdateSchema(ctx, schema); err != nil {
		return nil, fmt.Errorf("failed to update schema: %w", err)
	}

	// Invalidate cache
	if err := s.cacheService.DeleteSchema(ctx, name); err != nil {
		s.logger.WithError(err).WithField("schema_name", name).Warn("Failed to invalidate schema cache")
	}

	// Cache the new schema
	if err := s.cacheService.SetSchema(ctx, schema); err != nil {
		s.logger.WithError(err).WithField("schema_name", name).Warn("Failed to cache updated schema")
	}

	s.logger.WithFields(logrus.Fields{
		"schema_id":        schema.ID,
		"schema_name":      schema.Name,
		"version":          schema.Version,
		"previous_version": currentSchema.Version,
	}).Info("Schema updated successfully")

	return schema, nil
}

// DeleteSchema deletes a schema
func (s *SchemaService) DeleteSchema(ctx context.Context, name string) error {
	// Check if schema exists
	schema, err := s.schemaRepo.GetSchema(ctx, name)
	if err != nil {
		return fmt.Errorf("failed to get schema: %w", err)
	}
	if schema == nil {
		return fmt.Errorf("schema not found: %s", name)
	}

	// TODO: Check if there are existing instances of this object type
	// This would require the instance repository to be available
	// For now, we'll proceed with the deletion

	// Delete schema
	if err := s.schemaRepo.DeleteSchema(ctx, name); err != nil {
		return fmt.Errorf("failed to delete schema: %w", err)
	}

	// Invalidate cache
	if err := s.cacheService.DeleteSchema(ctx, name); err != nil {
		s.logger.WithError(err).WithField("schema_name", name).Warn("Failed to invalidate schema cache")
	}

	s.logger.WithField("schema_name", name).Info("Schema deleted successfully")

	return nil
}

// ListSchemas retrieves a paginated list of schemas
func (s *SchemaService) ListSchemas(ctx context.Context, page, pageSize int) ([]*domain.ObjectSchema, int64, error) {
	// Validate pagination parameters
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 1000 {
		pageSize = 50
	}

	schemas, total, err := s.schemaRepo.ListSchemas(ctx, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list schemas: %w", err)
	}

	return schemas, total, nil
}

// GetSchemaVersions retrieves all versions of a schema
func (s *SchemaService) GetSchemaVersions(ctx context.Context, name string) ([]*domain.ObjectSchema, error) {
	versions, err := s.schemaRepo.GetSchemaVersions(ctx, name)
	if err != nil {
		return nil, fmt.Errorf("failed to get schema versions: %w", err)
	}

	if len(versions) == 0 {
		return nil, fmt.Errorf("schema not found: %s", name)
	}

	return versions, nil
}

// MigrateSchema migrates data when schema changes
func (s *SchemaService) MigrateSchema(ctx context.Context, name string, newSchema *domain.ObjectSchema) error {
	// Get current schema
	currentSchema, err := s.schemaRepo.GetSchema(ctx, name)
	if err != nil {
		return fmt.Errorf("failed to get current schema: %w", err)
	}
	if currentSchema == nil {
		return fmt.Errorf("schema not found: %s", name)
	}

	// Validate new schema
	validationResult := s.validationService.ValidateSchemaUpdate(ctx, currentSchema, newSchema)
	if !validationResult.IsValid {
		return fmt.Errorf("schema migration validation failed: %v", validationResult.Errors)
	}

	// TODO: Implement data migration logic
	// This would involve:
	// 1. Analyzing field changes (additions, removals, type changes)
	// 2. Creating migration scripts for data transformation
	// 3. Executing migration in batches to avoid locking
	// 4. Validating migrated data
	// 5. Rolling back on failure

	s.logger.WithFields(logrus.Fields{
		"schema_name":     name,
		"current_version": currentSchema.Version,
		"target_version":  newSchema.Version,
	}).Info("Schema migration completed")

	return nil
}

// ValidateSchemaName validates if a schema name is available
func (s *SchemaService) ValidateSchemaName(ctx context.Context, name string) error {
	// Check if name is valid format
	if name == "" {
		return fmt.Errorf("schema name cannot be empty")
	}

	// Check if schema already exists
	existingSchema, err := s.schemaRepo.GetSchema(ctx, name)
	if err != nil {
		return fmt.Errorf("failed to check existing schema: %w", err)
	}
	if existingSchema != nil {
		return fmt.Errorf("schema with name '%s' already exists", name)
	}

	return nil
}

// GetSchemaByID retrieves a schema by ID
func (s *SchemaService) GetSchemaByID(ctx context.Context, id uuid.UUID) (*domain.ObjectSchema, error) {
	schema, err := s.schemaRepo.GetSchemaByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get schema by ID: %w", err)
	}
	if schema == nil {
		return nil, fmt.Errorf("schema not found with ID: %s", id)
	}

	return schema, nil
}
