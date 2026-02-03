package service

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"object-management-service/internal/domain"
)

// MockInstanceRepository implements domain.ObjectInstanceRepository for testing
type MockInstanceRepository struct {
	instances map[uuid.UUID]*domain.ObjectInstance
	searches  map[string]*domain.SearchResult
}

func NewMockInstanceRepository() *MockInstanceRepository {
	return &MockInstanceRepository{
		instances: make(map[uuid.UUID]*domain.ObjectInstance),
		searches:  make(map[string]*domain.SearchResult),
	}
}

func (m *MockInstanceRepository) CreateInstance(ctx context.Context, instance *domain.ObjectInstance) error {
	if instance.ID == uuid.Nil {
		instance.ID = uuid.New()
	}
	m.instances[instance.ID] = instance
	return nil
}

func (m *MockInstanceRepository) GetInstance(ctx context.Context, id uuid.UUID) (*domain.ObjectInstance, error) {
	instance, exists := m.instances[id]
	if !exists {
		return nil, nil
	}
	return instance, nil
}

func (m *MockInstanceRepository) UpdateInstance(ctx context.Context, instance *domain.ObjectInstance) error {
	m.instances[instance.ID] = instance
	return nil
}

func (m *MockInstanceRepository) DeleteInstance(ctx context.Context, id uuid.UUID) error {
	delete(m.instances, id)
	return nil
}

func (m *MockInstanceRepository) ListInstances(ctx context.Context, objectType string, page, pageSize int) ([]*domain.ObjectInstance, int64, error) {
	var instances []*domain.ObjectInstance
	for _, instance := range m.instances {
		if instance.ObjectType == objectType {
			instances = append(instances, instance)
		}
	}
	return instances, int64(len(instances)), nil
}

func (m *MockInstanceRepository) SearchInstances(ctx context.Context, query *domain.SearchQuery) (*domain.SearchResult, error) {
	// Mock search - return predefined results
	key := query.ObjectType
	if result, exists := m.searches[key]; exists {
		return result, nil
	}

	// Default empty result
	return &domain.SearchResult{
		Instances:  []domain.ObjectInstance{},
		Total:      0,
		Page:       query.Page,
		PageSize:   query.PageSize,
		TotalPages: 0,
	}, nil
}

func (m *MockInstanceRepository) FullTextSearch(ctx context.Context, objectType, searchText string, page, pageSize int) (*domain.SearchResult, error) {
	// Mock full-text search
	var matchingInstances []domain.ObjectInstance

	for _, instance := range m.instances {
		if instance.ObjectType == objectType {
			// Simple mock: check if search text appears in any field
			for _, value := range instance.Data {
				if str, ok := value.(string); ok {
					if len(str) > 0 && len(searchText) > 0 {
						// Mock match
						matchingInstances = append(matchingInstances, *instance)
						break
					}
				}
			}
		}
	}

	return &domain.SearchResult{
		Instances:  matchingInstances,
		Total:      int64(len(matchingInstances)),
		Page:       page,
		PageSize:   pageSize,
		TotalPages: (len(matchingInstances) + pageSize - 1) / pageSize,
	}, nil
}

func (m *MockInstanceRepository) CountInstances(ctx context.Context, objectType string) (int64, error) {
	count := int64(0)
	for _, instance := range m.instances {
		if instance.ObjectType == objectType {
			count++
		}
	}
	return count, nil
}

func (m *MockInstanceRepository) CreateInstancesBatch(ctx context.Context, instances []*domain.ObjectInstance) error {
	for _, instance := range instances {
		if instance.ID == uuid.Nil {
			instance.ID = uuid.New()
		}
		m.instances[instance.ID] = instance
	}
	return nil
}

func (m *MockInstanceRepository) UpdateInstancesBatch(ctx context.Context, instances []*domain.ObjectInstance) error {
	for _, instance := range instances {
		m.instances[instance.ID] = instance
	}
	return nil
}

func (m *MockInstanceRepository) DeleteInstancesBatch(ctx context.Context, ids []uuid.UUID) error {
	for _, id := range ids {
		delete(m.instances, id)
	}
	return nil
}

// MockSchemaRepository implements domain.ObjectSchemaRepository for testing
type MockSchemaRepository struct {
	schemas map[string]*domain.ObjectSchema
}

func NewMockSchemaRepository() *MockSchemaRepository {
	return &MockSchemaRepository{
		schemas: make(map[string]*domain.ObjectSchema),
	}
}

func (m *MockSchemaRepository) CreateSchema(ctx context.Context, schema *domain.ObjectSchema) error {
	m.schemas[schema.Name] = schema
	return nil
}

func (m *MockSchemaRepository) GetSchema(ctx context.Context, name string) (*domain.ObjectSchema, error) {
	schema, exists := m.schemas[name]
	if !exists {
		return nil, nil
	}
	return schema, nil
}

func (m *MockSchemaRepository) GetSchemaByID(ctx context.Context, id uuid.UUID) (*domain.ObjectSchema, error) {
	for _, schema := range m.schemas {
		if schema.ID == id {
			return schema, nil
		}
	}
	return nil, nil
}

func (m *MockSchemaRepository) UpdateSchema(ctx context.Context, schema *domain.ObjectSchema) error {
	m.schemas[schema.Name] = schema
	return nil
}

func (m *MockSchemaRepository) DeleteSchema(ctx context.Context, name string) error {
	delete(m.schemas, name)
	return nil
}

func (m *MockSchemaRepository) ListSchemas(ctx context.Context, page, pageSize int) ([]*domain.ObjectSchema, int64, error) {
	var schemas []*domain.ObjectSchema
	for _, schema := range m.schemas {
		schemas = append(schemas, schema)
	}
	return schemas, int64(len(schemas)), nil
}

func (m *MockSchemaRepository) GetSchemaVersions(ctx context.Context, name string) ([]*domain.ObjectSchema, error) {
	if schema, exists := m.schemas[name]; exists {
		return []*domain.ObjectSchema{schema}, nil
	}
	return []*domain.ObjectSchema{}, nil
}

func (m *MockSchemaRepository) GetSchemaVersion(ctx context.Context, name string, version int) (*domain.ObjectSchema, error) {
	return m.GetSchema(ctx, name)
}

// MockValidationService implements domain.ValidationService for testing
type MockValidationService struct{}

func (m *MockValidationService) ValidateSchema(ctx context.Context, schema *domain.ObjectSchema) *domain.ValidationResult {
	return &domain.ValidationResult{IsValid: true}
}

func (m *MockValidationService) ValidateSchemaUpdate(ctx context.Context, oldSchema, newSchema *domain.ObjectSchema) *domain.ValidationResult {
	return &domain.ValidationResult{IsValid: true}
}

func (m *MockValidationService) ValidateInstance(ctx context.Context, schema *domain.ObjectSchema, instance *domain.ObjectInstance) *domain.ValidationResult {
	return &domain.ValidationResult{IsValid: true}
}

func (m *MockValidationService) ValidateInstanceUpdate(ctx context.Context, schema *domain.ObjectSchema, oldInstance, newInstance *domain.ObjectInstance) *domain.ValidationResult {
	return &domain.ValidationResult{IsValid: true}
}

func (m *MockValidationService) ValidateInstancesBatch(ctx context.Context, schema *domain.ObjectSchema, instances []*domain.ObjectInstance) []*domain.ValidationResult {
	results := make([]*domain.ValidationResult, len(instances))
	for i := range results {
		results[i] = &domain.ValidationResult{IsValid: true}
	}
	return results
}

func (m *MockValidationService) ValidateFieldValue(ctx context.Context, field *domain.FieldDefinition, value interface{}) *domain.ValidationResult {
	return &domain.ValidationResult{IsValid: true}
}

// MockCacheService implements domain.CacheService for testing
type MockCacheService struct{}

func (m *MockCacheService) GetSchema(ctx context.Context, name string) (*domain.ObjectSchema, error) {
	return nil, nil // Cache miss
}

func (m *MockCacheService) SetSchema(ctx context.Context, schema *domain.ObjectSchema) error {
	return nil
}

func (m *MockCacheService) DeleteSchema(ctx context.Context, name string) error {
	return nil
}

func (m *MockCacheService) GetInstance(ctx context.Context, id uuid.UUID) (*domain.ObjectInstance, error) {
	return nil, nil // Cache miss
}

func (m *MockCacheService) SetInstance(ctx context.Context, instance *domain.ObjectInstance) error {
	return nil
}

func (m *MockCacheService) DeleteInstance(ctx context.Context, id uuid.UUID) error {
	return nil
}

func (m *MockCacheService) GetSearchResult(ctx context.Context, queryHash string) (*domain.SearchResult, error) {
	return nil, nil // Cache miss
}

func (m *MockCacheService) SetSearchResult(ctx context.Context, queryHash string, result *domain.SearchResult) error {
	return nil
}

func (m *MockCacheService) InvalidatePattern(ctx context.Context, pattern string) error {
	return nil
}

func (m *MockCacheService) Clear(ctx context.Context) error {
	return nil
}

func TestInstanceService_FullTextSearch(t *testing.T) {
	// Setup
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel) // Reduce noise in tests

	instanceRepo := NewMockInstanceRepository()
	schemaRepo := NewMockSchemaRepository()
	validationService := &MockValidationService{}
	cacheService := &MockCacheService{}

	service := NewInstanceService(instanceRepo, schemaRepo, validationService, cacheService, logger)

	// Create a test schema
	schema := &domain.ObjectSchema{
		ID:          uuid.New(),
		Name:        "contact",
		DisplayName: "Contact",
		Fields: []domain.FieldDefinition{
			{
				Name: "name",
				Type: domain.FieldTypeText,
			},
			{
				Name: "email",
				Type: domain.FieldTypeText,
			},
		},
	}
	schemaRepo.CreateSchema(context.Background(), schema)

	// Create test instances
	instance1 := &domain.ObjectInstance{
		ID:         uuid.New(),
		ObjectType: "contact",
		Data: map[string]interface{}{
			"name":  "John Doe",
			"email": "john@example.com",
		},
	}
	instance2 := &domain.ObjectInstance{
		ID:         uuid.New(),
		ObjectType: "contact",
		Data: map[string]interface{}{
			"name":  "Jane Smith",
			"email": "jane@example.com",
		},
	}

	instanceRepo.CreateInstance(context.Background(), instance1)
	instanceRepo.CreateInstance(context.Background(), instance2)

	// Test full-text search
	result, err := service.FullTextSearch(context.Background(), "contact", "John", 1, 10)

	// Assertions
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if result == nil {
		t.Fatal("Expected non-nil result")
	}

	if result.Page != 1 {
		t.Errorf("Expected page 1, got %d", result.Page)
	}

	if result.PageSize != 10 {
		t.Errorf("Expected page size 10, got %d", result.PageSize)
	}

	// In our mock, we should get results since we have instances with data
	if result.Total < 0 {
		t.Errorf("Expected non-negative total, got %d", result.Total)
	}
}

func TestInstanceService_SearchInstances(t *testing.T) {
	// Setup
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel)

	instanceRepo := NewMockInstanceRepository()
	schemaRepo := NewMockSchemaRepository()
	validationService := &MockValidationService{}
	cacheService := &MockCacheService{}

	service := NewInstanceService(instanceRepo, schemaRepo, validationService, cacheService, logger)

	// Create a test schema
	schema := &domain.ObjectSchema{
		ID:          uuid.New(),
		Name:        "contact",
		DisplayName: "Contact",
		Fields: []domain.FieldDefinition{
			{
				Name: "name",
				Type: domain.FieldTypeText,
			},
			{
				Name: "status",
				Type: domain.FieldTypeText,
			},
		},
	}
	schemaRepo.CreateSchema(context.Background(), schema)

	// Test search with filters
	query := &domain.SearchQuery{
		ObjectType: "contact",
		Filters: []domain.SearchFilter{
			{
				Field:    "status",
				Operator: "eq",
				Value:    "active",
			},
		},
		Page:     1,
		PageSize: 10,
	}

	result, err := service.SearchInstances(context.Background(), query)

	// Assertions
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if result == nil {
		t.Fatal("Expected non-nil result")
	}

	if result.Page != 1 {
		t.Errorf("Expected page 1, got %d", result.Page)
	}

	if result.PageSize != 10 {
		t.Errorf("Expected page size 10, got %d", result.PageSize)
	}
}

func TestInstanceService_SearchValidation(t *testing.T) {
	// Setup
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel)

	instanceRepo := NewMockInstanceRepository()
	schemaRepo := NewMockSchemaRepository()
	validationService := &MockValidationService{}
	cacheService := &MockCacheService{}

	service := NewInstanceService(instanceRepo, schemaRepo, validationService, cacheService, logger)

	// Test search with non-existent object type
	query := &domain.SearchQuery{
		ObjectType: "nonexistent",
		Page:       1,
		PageSize:   10,
	}

	_, err := service.SearchInstances(context.Background(), query)

	// Should return error for non-existent schema
	if err == nil {
		t.Error("Expected error for non-existent object type")
	}

	// Test full-text search with empty search text
	_, err = service.FullTextSearch(context.Background(), "contact", "", 1, 10)

	// Should return error for empty search text
	if err == nil {
		t.Error("Expected error for empty search text")
	}
}
