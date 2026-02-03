package domain

import (
	"context"

	"github.com/google/uuid"
)

// ObjectSchemaRepository defines the interface for object schema persistence
type ObjectSchemaRepository interface {
	// Schema management
	CreateSchema(ctx context.Context, schema *ObjectSchema) error
	GetSchema(ctx context.Context, name string) (*ObjectSchema, error)
	GetSchemaByID(ctx context.Context, id uuid.UUID) (*ObjectSchema, error)
	UpdateSchema(ctx context.Context, schema *ObjectSchema) error
	DeleteSchema(ctx context.Context, name string) error
	ListSchemas(ctx context.Context, page, pageSize int) ([]*ObjectSchema, int64, error)

	// Schema versioning
	GetSchemaVersions(ctx context.Context, name string) ([]*ObjectSchema, error)
	GetSchemaVersion(ctx context.Context, name string, version int) (*ObjectSchema, error)
}

// ObjectInstanceRepository defines the interface for object instance persistence
type ObjectInstanceRepository interface {
	// Instance management
	CreateInstance(ctx context.Context, instance *ObjectInstance) error
	GetInstance(ctx context.Context, id uuid.UUID) (*ObjectInstance, error)
	UpdateInstance(ctx context.Context, instance *ObjectInstance) error
	DeleteInstance(ctx context.Context, id uuid.UUID) error

	// Instance queries
	ListInstances(ctx context.Context, objectType string, page, pageSize int) ([]*ObjectInstance, int64, error)
	SearchInstances(ctx context.Context, query *SearchQuery) (*SearchResult, error)
	FullTextSearch(ctx context.Context, objectType, searchText string, page, pageSize int) (*SearchResult, error)
	CountInstances(ctx context.Context, objectType string) (int64, error)

	// Bulk operations
	CreateInstancesBatch(ctx context.Context, instances []*ObjectInstance) error
	UpdateInstancesBatch(ctx context.Context, instances []*ObjectInstance) error
	DeleteInstancesBatch(ctx context.Context, ids []uuid.UUID) error
}

// RelationshipRepository defines the interface for relationship persistence
type RelationshipRepository interface {
	// Relationship management
	CreateRelationship(ctx context.Context, relationship *RelationshipInstance) error
	GetRelationship(ctx context.Context, id uuid.UUID) (*RelationshipInstance, error)
	DeleteRelationship(ctx context.Context, id uuid.UUID) error

	// Relationship queries
	GetInstanceRelationships(ctx context.Context, instanceID uuid.UUID) ([]*RelationshipInstance, error)
	GetRelationshipsByType(ctx context.Context, instanceID uuid.UUID, relationshipType string) ([]*RelationshipInstance, error)
	GetRelationshipsByName(ctx context.Context, instanceID uuid.UUID, relationshipName string) ([]*RelationshipInstance, error)

	// Referential integrity
	CheckRelationshipExists(ctx context.Context, fromID, toID uuid.UUID, relationshipType string) (bool, error)
	GetDependentInstances(ctx context.Context, instanceID uuid.UUID) ([]*RelationshipInstance, error)
	DeleteRelationshipsByInstance(ctx context.Context, instanceID uuid.UUID) error

	// Batch operations
	BatchCreateRelationships(ctx context.Context, relationships []*RelationshipInstance) error
}

// ValidationService defines the interface for data validation
type ValidationService interface {
	// Schema validation
	ValidateSchema(ctx context.Context, schema *ObjectSchema) *ValidationResult
	ValidateSchemaUpdate(ctx context.Context, oldSchema, newSchema *ObjectSchema) *ValidationResult

	// Instance validation
	ValidateInstance(ctx context.Context, schema *ObjectSchema, instance *ObjectInstance) *ValidationResult
	ValidateInstanceUpdate(ctx context.Context, schema *ObjectSchema, oldInstance, newInstance *ObjectInstance) *ValidationResult

	// Batch validation
	ValidateInstancesBatch(ctx context.Context, schema *ObjectSchema, instances []*ObjectInstance) []*ValidationResult

	// Field validation
	ValidateFieldValue(ctx context.Context, field *FieldDefinition, value interface{}) *ValidationResult
}

// CacheService defines the interface for caching operations
type CacheService interface {
	// Schema caching
	GetSchema(ctx context.Context, name string) (*ObjectSchema, error)
	SetSchema(ctx context.Context, schema *ObjectSchema) error
	DeleteSchema(ctx context.Context, name string) error

	// Instance caching
	GetInstance(ctx context.Context, id uuid.UUID) (*ObjectInstance, error)
	SetInstance(ctx context.Context, instance *ObjectInstance) error
	DeleteInstance(ctx context.Context, id uuid.UUID) error

	// Query result caching
	GetSearchResult(ctx context.Context, queryHash string) (*SearchResult, error)
	SetSearchResult(ctx context.Context, queryHash string, result *SearchResult) error

	// Cache management
	InvalidatePattern(ctx context.Context, pattern string) error
	Clear(ctx context.Context) error
}

// ObjectSchemaService defines the business logic interface for object schemas
type ObjectSchemaService interface {
	// Schema operations
	CreateSchema(ctx context.Context, schema *ObjectSchema) (*ObjectSchema, error)
	GetSchema(ctx context.Context, name string) (*ObjectSchema, error)
	UpdateSchema(ctx context.Context, name string, schema *ObjectSchema) (*ObjectSchema, error)
	DeleteSchema(ctx context.Context, name string) error
	ListSchemas(ctx context.Context, page, pageSize int) ([]*ObjectSchema, int64, error)

	// Schema versioning
	GetSchemaVersions(ctx context.Context, name string) ([]*ObjectSchema, error)
	MigrateSchema(ctx context.Context, name string, newSchema *ObjectSchema) error
}

// ObjectInstanceService defines the business logic interface for object instances
type ObjectInstanceService interface {
	// Instance operations
	CreateInstance(ctx context.Context, objectType string, data map[string]interface{}, createdBy uuid.UUID) (*ObjectInstance, error)
	GetInstance(ctx context.Context, id uuid.UUID) (*ObjectInstance, error)
	UpdateInstance(ctx context.Context, id uuid.UUID, data map[string]interface{}, updatedBy uuid.UUID) (*ObjectInstance, error)
	DeleteInstance(ctx context.Context, id uuid.UUID) error

	// Instance queries
	ListInstances(ctx context.Context, objectType string, page, pageSize int) ([]*ObjectInstance, int64, error)
	SearchInstances(ctx context.Context, query *SearchQuery) (*SearchResult, error)
	FullTextSearch(ctx context.Context, objectType, searchText string, page, pageSize int) (*SearchResult, error)

	// Bulk operations
	CreateInstancesBatch(ctx context.Context, objectType string, instances []map[string]interface{}, createdBy uuid.UUID) ([]*ObjectInstance, error)
	UpdateInstancesBatch(ctx context.Context, updates []struct {
		ID   uuid.UUID
		Data map[string]interface{}
	}, updatedBy uuid.UUID) ([]*ObjectInstance, error)
	DeleteInstancesBatch(ctx context.Context, ids []uuid.UUID) error
}

// RelationshipService defines the business logic interface for relationships
type RelationshipService interface {
	// Relationship operations
	CreateRelationship(ctx context.Context, fromInstanceID, toInstanceID uuid.UUID, relationshipType, relationshipName string, createdBy uuid.UUID) (*RelationshipInstance, error)
	CreateRelationshipsBatch(ctx context.Context, relationships []*RelationshipInstance) error
	GetInstanceRelationships(ctx context.Context, instanceID uuid.UUID) ([]*RelationshipInstance, error)
	GetRelationshipsByType(ctx context.Context, instanceID uuid.UUID, relationshipType string) ([]*RelationshipInstance, error)
	DeleteRelationship(ctx context.Context, id uuid.UUID) error

	// Referential integrity
	ValidateRelationship(ctx context.Context, fromInstanceID, toInstanceID uuid.UUID, relationshipType string) error
	CheckDependencies(ctx context.Context, instanceID uuid.UUID) ([]*RelationshipInstance, error)
	HandleCascadeDelete(ctx context.Context, instanceID uuid.UUID, cascadeOption CascadeOption) error
}
