package service

import (
	"context"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"

	"object-management-service/internal/domain"
)

// ValidationService implements the ValidationService interface
type ValidationService struct {
	validator *validator.Validate
	logger    *logrus.Logger
}

// NewValidationService creates a new validation service
func NewValidationService(logger *logrus.Logger) *ValidationService {
	v := validator.New()

	// Register custom validators
	v.RegisterValidation("field_type", validateFieldType)
	v.RegisterValidation("relationship_type", validateRelationshipType)
	v.RegisterValidation("cascade_option", validateCascadeOption)

	return &ValidationService{
		validator: v,
		logger:    logger,
	}
}

// ValidateSchema validates an object schema
func (v *ValidationService) ValidateSchema(ctx context.Context, schema *domain.ObjectSchema) *domain.ValidationResult {
	result := &domain.ValidationResult{IsValid: true}

	// Basic struct validation
	if err := v.validator.Struct(schema); err != nil {
		result.IsValid = false
		for _, err := range err.(validator.ValidationErrors) {
			result.Errors = append(result.Errors, domain.ValidationError{
				Field:   err.Field(),
				Message: v.getValidationMessage(err),
			})
		}
	}

	// Custom schema validation
	v.validateSchemaFields(schema, result)
	v.validateSchemaRelationships(schema, result)
	v.validateSchemaUniqueness(schema, result)

	return result
}

// ValidateSchemaUpdate validates schema update compatibility
func (v *ValidationService) ValidateSchemaUpdate(ctx context.Context, oldSchema, newSchema *domain.ObjectSchema) *domain.ValidationResult {
	result := v.ValidateSchema(ctx, newSchema)
	if !result.IsValid {
		return result
	}

	// Check backward compatibility
	v.validateSchemaCompatibility(oldSchema, newSchema, result)

	return result
}

// ValidateInstance validates an object instance against its schema
func (v *ValidationService) ValidateInstance(ctx context.Context, schema *domain.ObjectSchema, instance *domain.ObjectInstance) *domain.ValidationResult {
	result := &domain.ValidationResult{IsValid: true}

	// Basic struct validation
	if err := v.validator.Struct(instance); err != nil {
		result.IsValid = false
		for _, err := range err.(validator.ValidationErrors) {
			result.Errors = append(result.Errors, domain.ValidationError{
				Field:   err.Field(),
				Message: v.getValidationMessage(err),
			})
		}
	}

	// Validate object type matches schema
	if instance.ObjectType != schema.Name {
		result.IsValid = false
		result.Errors = append(result.Errors, domain.ValidationError{
			Field:   "objectType",
			Message: fmt.Sprintf("Object type '%s' does not match schema '%s'", instance.ObjectType, schema.Name),
		})
	}

	// Validate instance data against schema fields
	v.validateInstanceData(schema, instance, result)

	return result
}

// ValidateInstanceUpdate validates instance update
func (v *ValidationService) ValidateInstanceUpdate(ctx context.Context, schema *domain.ObjectSchema, oldInstance, newInstance *domain.ObjectInstance) *domain.ValidationResult {
	result := v.ValidateInstance(ctx, schema, newInstance)
	if !result.IsValid {
		return result
	}

	// Additional update-specific validations can be added here
	return result
}

// ValidateInstancesBatch validates multiple instances
func (v *ValidationService) ValidateInstancesBatch(ctx context.Context, schema *domain.ObjectSchema, instances []*domain.ObjectInstance) []*domain.ValidationResult {
	results := make([]*domain.ValidationResult, len(instances))

	for i, instance := range instances {
		results[i] = v.ValidateInstance(ctx, schema, instance)
	}

	return results
}

// ValidateFieldValue validates a single field value
func (v *ValidationService) ValidateFieldValue(ctx context.Context, field *domain.FieldDefinition, value interface{}) *domain.ValidationResult {
	result := &domain.ValidationResult{IsValid: true}

	// Check required fields
	if field.Required && (value == nil || v.isEmpty(value)) {
		result.IsValid = false
		result.Errors = append(result.Errors, domain.ValidationError{
			Field:   field.Name,
			Message: "Field is required",
		})
		return result
	}

	// Skip validation for nil optional fields
	if value == nil {
		return result
	}

	// Validate field type
	v.validateFieldType(field, value, result)

	// Apply validation rules
	v.applyValidationRules(field, value, result)

	return result
}

// validateSchemaFields validates schema field definitions
func (v *ValidationService) validateSchemaFields(schema *domain.ObjectSchema, result *domain.ValidationResult) {
	fieldNames := make(map[string]bool)

	for i, field := range schema.Fields {
		// Check for duplicate field names
		if fieldNames[field.Name] {
			result.IsValid = false
			result.Errors = append(result.Errors, domain.ValidationError{
				Field:   fmt.Sprintf("fields[%d].name", i),
				Message: fmt.Sprintf("Duplicate field name: %s", field.Name),
			})
		}
		fieldNames[field.Name] = true

		// Validate field name format
		if !v.isValidFieldName(field.Name) {
			result.IsValid = false
			result.Errors = append(result.Errors, domain.ValidationError{
				Field:   fmt.Sprintf("fields[%d].name", i),
				Message: "Field name must contain only letters, numbers, and underscores, and start with a letter",
			})
		}

		// Validate dropdown options
		if field.Type == domain.FieldTypeDropdown && len(field.Options) == 0 {
			result.IsValid = false
			result.Errors = append(result.Errors, domain.ValidationError{
				Field:   fmt.Sprintf("fields[%d].options", i),
				Message: "Dropdown field must have at least one option",
			})
		}
	}
}

// validateSchemaRelationships validates relationship definitions
func (v *ValidationService) validateSchemaRelationships(schema *domain.ObjectSchema, result *domain.ValidationResult) {
	relationshipNames := make(map[string]bool)

	for i, rel := range schema.Relationships {
		// Check for duplicate relationship names
		if relationshipNames[rel.Name] {
			result.IsValid = false
			result.Errors = append(result.Errors, domain.ValidationError{
				Field:   fmt.Sprintf("relationships[%d].name", i),
				Message: fmt.Sprintf("Duplicate relationship name: %s", rel.Name),
			})
		}
		relationshipNames[rel.Name] = true

		// Validate relationship name format
		if !v.isValidFieldName(rel.Name) {
			result.IsValid = false
			result.Errors = append(result.Errors, domain.ValidationError{
				Field:   fmt.Sprintf("relationships[%d].name", i),
				Message: "Relationship name must contain only letters, numbers, and underscores, and start with a letter",
			})
		}

		// Validate self-reference for one-to-one relationships
		if rel.Type == domain.RelationshipOneToOne && rel.TargetObject == schema.Name {
			result.IsValid = false
			result.Errors = append(result.Errors, domain.ValidationError{
				Field:   fmt.Sprintf("relationships[%d].targetObject", i),
				Message: "One-to-one relationships cannot reference the same object type",
			})
		}
	}
}

// validateSchemaUniqueness validates unique constraints
func (v *ValidationService) validateSchemaUniqueness(schema *domain.ObjectSchema, result *domain.ValidationResult) {
	// Check if there are multiple unique fields (which might need composite indexes)
	uniqueFields := 0
	for _, field := range schema.Fields {
		if field.Unique {
			uniqueFields++
		}
	}

	if uniqueFields > 5 {
		result.Errors = append(result.Errors, domain.ValidationError{
			Field:   "fields",
			Message: "Too many unique fields (maximum 5 recommended for performance)",
		})
	}
}

// validateSchemaCompatibility checks backward compatibility
func (v *ValidationService) validateSchemaCompatibility(oldSchema, newSchema *domain.ObjectSchema, result *domain.ValidationResult) {
	oldFieldMap := make(map[string]*domain.FieldDefinition)
	for _, field := range oldSchema.Fields {
		oldFieldMap[field.Name] = &field
	}

	for _, newField := range newSchema.Fields {
		if oldField, exists := oldFieldMap[newField.Name]; exists {
			// Check if required field was added
			if !oldField.Required && newField.Required {
				result.Errors = append(result.Errors, domain.ValidationError{
					Field:   newField.Name,
					Message: "Cannot make existing field required in schema update",
				})
			}

			// Check if field type changed incompatibly
			if oldField.Type != newField.Type && !v.isCompatibleTypeChange(oldField.Type, newField.Type) {
				result.Errors = append(result.Errors, domain.ValidationError{
					Field:   newField.Name,
					Message: fmt.Sprintf("Incompatible type change from %s to %s", oldField.Type, newField.Type),
				})
			}
		}
	}
}

// validateInstanceData validates instance data against schema
func (v *ValidationService) validateInstanceData(schema *domain.ObjectSchema, instance *domain.ObjectInstance, result *domain.ValidationResult) {
	fieldMap := make(map[string]*domain.FieldDefinition)
	for _, field := range schema.Fields {
		fieldMap[field.Name] = &field
	}

	// Validate each field in the instance data
	for fieldName, value := range instance.Data {
		field, exists := fieldMap[fieldName]
		if !exists {
			result.IsValid = false
			result.Errors = append(result.Errors, domain.ValidationError{
				Field:   fieldName,
				Message: "Field not defined in schema",
			})
			continue
		}

		fieldResult := v.ValidateFieldValue(context.Background(), field, value)
		if !fieldResult.IsValid {
			result.IsValid = false
			result.Errors = append(result.Errors, fieldResult.Errors...)
		}
	}

	// Check for missing required fields
	for _, field := range schema.Fields {
		if field.Required {
			if value, exists := instance.Data[field.Name]; !exists || v.isEmpty(value) {
				result.IsValid = false
				result.Errors = append(result.Errors, domain.ValidationError{
					Field:   field.Name,
					Message: "Required field is missing",
				})
			}
		}
	}
}

// validateFieldType validates field value type
func (v *ValidationService) validateFieldType(field *domain.FieldDefinition, value interface{}, result *domain.ValidationResult) {
	switch field.Type {
	case domain.FieldTypeText:
		if _, ok := value.(string); !ok {
			result.IsValid = false
			result.Errors = append(result.Errors, domain.ValidationError{
				Field:   field.Name,
				Message: "Value must be a string",
			})
		}
	case domain.FieldTypeNumber:
		if !v.isNumeric(value) {
			result.IsValid = false
			result.Errors = append(result.Errors, domain.ValidationError{
				Field:   field.Name,
				Message: "Value must be a number",
			})
		}
	case domain.FieldTypeBoolean:
		if _, ok := value.(bool); !ok {
			result.IsValid = false
			result.Errors = append(result.Errors, domain.ValidationError{
				Field:   field.Name,
				Message: "Value must be a boolean",
			})
		}
	case domain.FieldTypeDate, domain.FieldTypeDateTime:
		if !v.isValidDate(value) {
			result.IsValid = false
			result.Errors = append(result.Errors, domain.ValidationError{
				Field:   field.Name,
				Message: "Value must be a valid date",
			})
		}
	case domain.FieldTypeDropdown:
		strValue, ok := value.(string)
		if !ok {
			result.IsValid = false
			result.Errors = append(result.Errors, domain.ValidationError{
				Field:   field.Name,
				Message: "Dropdown value must be a string",
			})
		} else if !v.isValidDropdownOption(strValue, field.Options) {
			result.IsValid = false
			result.Errors = append(result.Errors, domain.ValidationError{
				Field:   field.Name,
				Message: "Value is not a valid dropdown option",
			})
		}
	}
}

// applyValidationRules applies custom validation rules
func (v *ValidationService) applyValidationRules(field *domain.FieldDefinition, value interface{}, result *domain.ValidationResult) {
	for _, rule := range field.ValidationRules {
		switch rule.Type {
		case "min_length":
			if str, ok := value.(string); ok {
				if minLen, ok := rule.Value.(float64); ok && len(str) < int(minLen) {
					result.IsValid = false
					result.Errors = append(result.Errors, domain.ValidationError{
						Field:   field.Name,
						Message: rule.Message,
					})
				}
			}
		case "max_length":
			if str, ok := value.(string); ok {
				if maxLen, ok := rule.Value.(float64); ok && len(str) > int(maxLen) {
					result.IsValid = false
					result.Errors = append(result.Errors, domain.ValidationError{
						Field:   field.Name,
						Message: rule.Message,
					})
				}
			}
		case "pattern":
			if str, ok := value.(string); ok {
				if pattern, ok := rule.Value.(string); ok {
					if matched, _ := regexp.MatchString(pattern, str); !matched {
						result.IsValid = false
						result.Errors = append(result.Errors, domain.ValidationError{
							Field:   field.Name,
							Message: rule.Message,
						})
					}
				}
			}
		case "min_value":
			if v.isNumeric(value) {
				numValue := v.toFloat64(value)
				if minVal, ok := rule.Value.(float64); ok && numValue < minVal {
					result.IsValid = false
					result.Errors = append(result.Errors, domain.ValidationError{
						Field:   field.Name,
						Message: rule.Message,
					})
				}
			}
		case "max_value":
			if v.isNumeric(value) {
				numValue := v.toFloat64(value)
				if maxVal, ok := rule.Value.(float64); ok && numValue > maxVal {
					result.IsValid = false
					result.Errors = append(result.Errors, domain.ValidationError{
						Field:   field.Name,
						Message: rule.Message,
					})
				}
			}
		}
	}
}

// Helper functions

func (v *ValidationService) isEmpty(value interface{}) bool {
	if value == nil {
		return true
	}

	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v) == ""
	case []interface{}:
		return len(v) == 0
	case map[string]interface{}:
		return len(v) == 0
	default:
		return reflect.ValueOf(value).IsZero()
	}
}

func (v *ValidationService) isNumeric(value interface{}) bool {
	switch value.(type) {
	case int, int8, int16, int32, int64:
		return true
	case uint, uint8, uint16, uint32, uint64:
		return true
	case float32, float64:
		return true
	case string:
		_, err := strconv.ParseFloat(value.(string), 64)
		return err == nil
	default:
		return false
	}
}

func (v *ValidationService) toFloat64(value interface{}) float64 {
	switch v := value.(type) {
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case float64:
		return v
	case string:
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return 0
}

func (v *ValidationService) isValidDate(value interface{}) bool {
	str, ok := value.(string)
	if !ok {
		return false
	}

	// Try common date formats
	formats := []string{
		time.RFC3339,
		"2006-01-02",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
	}

	for _, format := range formats {
		if _, err := time.Parse(format, str); err == nil {
			return true
		}
	}

	return false
}

func (v *ValidationService) isValidDropdownOption(value string, options []string) bool {
	for _, option := range options {
		if option == value {
			return true
		}
	}
	return false
}

func (v *ValidationService) isValidFieldName(name string) bool {
	// Field name must start with letter and contain only letters, numbers, underscores
	matched, _ := regexp.MatchString(`^[a-zA-Z][a-zA-Z0-9_]*$`, name)
	return matched
}

func (v *ValidationService) isCompatibleTypeChange(oldType, newType domain.FieldType) bool {
	// Define compatible type changes
	compatibleChanges := map[domain.FieldType][]domain.FieldType{
		domain.FieldTypeText:   {domain.FieldTypeDropdown},
		domain.FieldTypeNumber: {domain.FieldTypeText},
		domain.FieldTypeDate:   {domain.FieldTypeDateTime, domain.FieldTypeText},
	}

	if compatible, exists := compatibleChanges[oldType]; exists {
		for _, compatibleType := range compatible {
			if compatibleType == newType {
				return true
			}
		}
	}

	return oldType == newType
}

func (v *ValidationService) getValidationMessage(err validator.FieldError) string {
	switch err.Tag() {
	case "required":
		return "Field is required"
	case "min":
		return fmt.Sprintf("Value must be at least %s", err.Param())
	case "max":
		return fmt.Sprintf("Value must be at most %s", err.Param())
	case "field_type":
		return "Invalid field type"
	case "relationship_type":
		return "Invalid relationship type"
	case "cascade_option":
		return "Invalid cascade option"
	default:
		return "Invalid value"
	}
}

// Custom validators

func validateFieldType(fl validator.FieldLevel) bool {
	fieldType := fl.Field().String()
	validTypes := []string{
		string(domain.FieldTypeText),
		string(domain.FieldTypeNumber),
		string(domain.FieldTypeDate),
		string(domain.FieldTypeDateTime),
		string(domain.FieldTypeBoolean),
		string(domain.FieldTypeDropdown),
		string(domain.FieldTypeFile),
		string(domain.FieldTypeRelation),
	}

	for _, validType := range validTypes {
		if fieldType == validType {
			return true
		}
	}
	return false
}

func validateRelationshipType(fl validator.FieldLevel) bool {
	relType := fl.Field().String()
	validTypes := []string{
		string(domain.RelationshipOneToOne),
		string(domain.RelationshipOneToMany),
		string(domain.RelationshipManyToMany),
	}

	for _, validType := range validTypes {
		if relType == validType {
			return true
		}
	}
	return false
}

func validateCascadeOption(fl validator.FieldLevel) bool {
	cascade := fl.Field().String()
	validOptions := []string{
		string(domain.CascadeRestrict),
		string(domain.CascadeCascade),
		string(domain.CascadeSetNull),
	}

	for _, validOption := range validOptions {
		if cascade == validOption {
			return true
		}
	}
	return false
}
