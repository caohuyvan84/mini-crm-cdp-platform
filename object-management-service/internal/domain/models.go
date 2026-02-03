package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// FieldType represents the type of a field in an object schema
type FieldType string

const (
	FieldTypeText     FieldType = "text"
	FieldTypeNumber   FieldType = "number"
	FieldTypeDate     FieldType = "date"
	FieldTypeDateTime FieldType = "datetime"
	FieldTypeBoolean  FieldType = "boolean"
	FieldTypeDropdown FieldType = "dropdown"
	FieldTypeFile     FieldType = "file"
	FieldTypeRelation FieldType = "relation"
)

// ValidationRule represents a validation rule for a field
type ValidationRule struct {
	Type    string      `json:"type" validate:"required"`
	Value   interface{} `json:"value,omitempty"`
	Message string      `json:"message,omitempty"`
}

// FieldDefinition represents a field in an object schema
type FieldDefinition struct {
	Name            string            `json:"name" validate:"required,min=1,max=100"`
	Type            FieldType         `json:"type" validate:"required"`
	Required        bool              `json:"required"`
	Unique          bool              `json:"unique"`
	DefaultValue    interface{}       `json:"defaultValue,omitempty"`
	ValidationRules []ValidationRule  `json:"validationRules,omitempty"`
	Options         []string          `json:"options,omitempty"` // For dropdown fields
	Properties      map[string]string `json:"properties,omitempty"`
}

// RelationshipType represents the type of relationship between objects
type RelationshipType string

const (
	RelationshipOneToOne   RelationshipType = "one_to_one"
	RelationshipOneToMany  RelationshipType = "one_to_many"
	RelationshipManyToMany RelationshipType = "many_to_many"
)

// CascadeOption represents cascade behavior for relationships
type CascadeOption string

const (
	CascadeRestrict CascadeOption = "restrict"
	CascadeCascade  CascadeOption = "cascade"
	CascadeSetNull  CascadeOption = "set_null"
)

// RelationshipDefinition represents a relationship between objects
type RelationshipDefinition struct {
	Name          string           `json:"name" validate:"required,min=1,max=100"`
	TargetObject  string           `json:"targetObject" validate:"required"`
	Type          RelationshipType `json:"type" validate:"required"`
	CascadeDelete CascadeOption    `json:"cascadeDelete" validate:"required"`
	InverseName   string           `json:"inverseName,omitempty"`
	Required      bool             `json:"required"`
}

// ObjectSchema represents the schema definition of a dynamic object
type ObjectSchema struct {
	ID            uuid.UUID                `json:"id" db:"id"`
	Name          string                   `json:"name" db:"name" validate:"required,min=1,max=100"`
	DisplayName   string                   `json:"displayName" db:"display_name" validate:"required,min=1,max=200"`
	Description   string                   `json:"description" db:"description"`
	Fields        []FieldDefinition        `json:"fields" db:"fields" validate:"required,min=1"`
	Relationships []RelationshipDefinition `json:"relationships" db:"relationships"`
	Version       int                      `json:"version" db:"version"`
	IsActive      bool                     `json:"isActive" db:"is_active"`
	CreatedAt     time.Time                `json:"createdAt" db:"created_at"`
	UpdatedAt     time.Time                `json:"updatedAt" db:"updated_at"`
	CreatedBy     uuid.UUID                `json:"createdBy" db:"created_by"`
}

// ObjectInstance represents an instance of a dynamic object
type ObjectInstance struct {
	ID            uuid.UUID              `json:"id" db:"id"`
	ObjectType    string                 `json:"objectType" db:"object_type" validate:"required"`
	Data          map[string]interface{} `json:"data" db:"data" validate:"required"`
	Relationships []RelationshipInstance `json:"relationships,omitempty"`
	CreatedAt     time.Time              `json:"createdAt" db:"created_at"`
	UpdatedAt     time.Time              `json:"updatedAt" db:"updated_at"`
	CreatedBy     uuid.UUID              `json:"createdBy" db:"created_by"`
	UpdatedBy     uuid.UUID              `json:"updatedBy" db:"updated_by"`
}

// RelationshipInstance represents a relationship between object instances
type RelationshipInstance struct {
	ID               uuid.UUID `json:"id" db:"id"`
	FromInstanceID   uuid.UUID `json:"fromInstanceId" db:"from_instance_id"`
	ToInstanceID     uuid.UUID `json:"toInstanceId" db:"to_instance_id"`
	RelationshipType string    `json:"relationshipType" db:"relationship_type"`
	RelationshipName string    `json:"relationshipName" db:"relationship_name"`
	CreatedAt        time.Time `json:"createdAt" db:"created_at"`
	CreatedBy        uuid.UUID `json:"createdBy" db:"created_by"`
}

// SearchFilter represents a filter for searching object instances
type SearchFilter struct {
	Field    string      `json:"field" validate:"required"`
	Operator string      `json:"operator" validate:"required"`
	Value    interface{} `json:"value" validate:"required"`
}

// SearchQuery represents a search query for object instances
type SearchQuery struct {
	ObjectType string         `json:"objectType" validate:"required"`
	Filters    []SearchFilter `json:"filters,omitempty"`
	Logic      string         `json:"logic,omitempty"` // "AND" or "OR"
	SortBy     string         `json:"sortBy,omitempty"`
	SortOrder  string         `json:"sortOrder,omitempty"` // "ASC" or "DESC"
	Page       int            `json:"page" validate:"min=1"`
	PageSize   int            `json:"pageSize" validate:"min=1,max=1000"`
}

// SearchResult represents the result of a search query
type SearchResult struct {
	Instances  []ObjectInstance `json:"instances"`
	Total      int64            `json:"total"`
	Page       int              `json:"page"`
	PageSize   int              `json:"pageSize"`
	TotalPages int              `json:"totalPages"`
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationResult represents the result of validation
type ValidationResult struct {
	IsValid bool              `json:"isValid"`
	Errors  []ValidationError `json:"errors,omitempty"`
}

// Custom JSON marshaling for ObjectSchema to handle JSONB fields
func (os *ObjectSchema) MarshalJSON() ([]byte, error) {
	type Alias ObjectSchema
	return json.Marshal(&struct {
		*Alias
	}{
		Alias: (*Alias)(os),
	})
}

// Custom JSON unmarshaling for ObjectSchema to handle JSONB fields
func (os *ObjectSchema) UnmarshalJSON(data []byte) error {
	type Alias ObjectSchema
	aux := &struct {
		*Alias
	}{
		Alias: (*Alias)(os),
	}
	return json.Unmarshal(data, &aux)
}
