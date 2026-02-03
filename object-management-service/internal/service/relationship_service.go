package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"object-management-service/internal/domain"
)

// RelationshipService implements the RelationshipService interface
type RelationshipService struct {
	relationshipRepo domain.RelationshipRepository
	instanceRepo     domain.ObjectInstanceRepository
	schemaRepo       domain.ObjectSchemaRepository
	logger           *logrus.Logger
}

// NewRelationshipService creates a new relationship service
func NewRelationshipService(
	relationshipRepo domain.RelationshipRepository,
	instanceRepo domain.ObjectInstanceRepository,
	schemaRepo domain.ObjectSchemaRepository,
	logger *logrus.Logger,
) *RelationshipService {
	return &RelationshipService{
		relationshipRepo: relationshipRepo,
		instanceRepo:     instanceRepo,
		schemaRepo:       schemaRepo,
		logger:           logger,
	}
}

// CreateRelationship creates a new relationship between object instances
func (s *RelationshipService) CreateRelationship(ctx context.Context, fromInstanceID, toInstanceID uuid.UUID, relationshipType, relationshipName string, createdBy uuid.UUID) (*domain.RelationshipInstance, error) {
	// Validate that both instances exist
	fromInstance, err := s.instanceRepo.GetInstance(ctx, fromInstanceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get from instance: %w", err)
	}
	if fromInstance == nil {
		return nil, fmt.Errorf("from instance not found: %s", fromInstanceID)
	}

	toInstance, err := s.instanceRepo.GetInstance(ctx, toInstanceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get to instance: %w", err)
	}
	if toInstance == nil {
		return nil, fmt.Errorf("to instance not found: %s", toInstanceID)
	}

	// Validate relationship against schemas
	if err := s.ValidateRelationship(ctx, fromInstanceID, toInstanceID, relationshipType); err != nil {
		return nil, fmt.Errorf("relationship validation failed: %w", err)
	}

	// Check if relationship already exists (for one-to-one relationships)
	exists, err := s.relationshipRepo.CheckRelationshipExists(ctx, fromInstanceID, toInstanceID, relationshipType)
	if err != nil {
		return nil, fmt.Errorf("failed to check relationship existence: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("relationship already exists between instances %s and %s", fromInstanceID, toInstanceID)
	}

	// Create relationship
	relationship := &domain.RelationshipInstance{
		FromInstanceID:   fromInstanceID,
		ToInstanceID:     toInstanceID,
		RelationshipType: relationshipType,
		RelationshipName: relationshipName,
		CreatedBy:        createdBy,
	}

	if err := s.relationshipRepo.CreateRelationship(ctx, relationship); err != nil {
		return nil, fmt.Errorf("failed to create relationship: %w", err)
	}

	s.logger.WithFields(logrus.Fields{
		"relationship_id":   relationship.ID,
		"from_instance_id":  fromInstanceID,
		"to_instance_id":    toInstanceID,
		"relationship_type": relationshipType,
		"created_by":        createdBy,
	}).Info("Relationship created successfully")

	return relationship, nil
}

// GetInstanceRelationships retrieves all relationships for an instance
func (s *RelationshipService) GetInstanceRelationships(ctx context.Context, instanceID uuid.UUID) ([]*domain.RelationshipInstance, error) {
	// Validate that instance exists
	instance, err := s.instanceRepo.GetInstance(ctx, instanceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get instance: %w", err)
	}
	if instance == nil {
		return nil, fmt.Errorf("instance not found: %s", instanceID)
	}

	relationships, err := s.relationshipRepo.GetInstanceRelationships(ctx, instanceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get instance relationships: %w", err)
	}

	return relationships, nil
}

// DeleteRelationship deletes a relationship
func (s *RelationshipService) DeleteRelationship(ctx context.Context, id uuid.UUID) error {
	// Check if relationship exists
	relationship, err := s.relationshipRepo.GetRelationship(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get relationship: %w", err)
	}
	if relationship == nil {
		return fmt.Errorf("relationship not found: %s", id)
	}

	// Delete relationship
	if err := s.relationshipRepo.DeleteRelationship(ctx, id); err != nil {
		return fmt.Errorf("failed to delete relationship: %w", err)
	}

	s.logger.WithFields(logrus.Fields{
		"relationship_id":   id,
		"from_instance_id":  relationship.FromInstanceID,
		"to_instance_id":    relationship.ToInstanceID,
		"relationship_type": relationship.RelationshipType,
	}).Info("Relationship deleted successfully")

	return nil
}

// ValidateRelationship validates a relationship against object schemas
func (s *RelationshipService) ValidateRelationship(ctx context.Context, fromInstanceID, toInstanceID uuid.UUID, relationshipType string) error {
	// Get instances to determine their object types
	fromInstance, err := s.instanceRepo.GetInstance(ctx, fromInstanceID)
	if err != nil {
		return fmt.Errorf("failed to get from instance: %w", err)
	}
	if fromInstance == nil {
		return fmt.Errorf("from instance not found: %s", fromInstanceID)
	}

	toInstance, err := s.instanceRepo.GetInstance(ctx, toInstanceID)
	if err != nil {
		return fmt.Errorf("failed to get to instance: %w", err)
	}
	if toInstance == nil {
		return fmt.Errorf("to instance not found: %s", toInstanceID)
	}

	// Get schema for from instance
	fromSchema, err := s.schemaRepo.GetSchema(ctx, fromInstance.ObjectType)
	if err != nil {
		return fmt.Errorf("failed to get from schema: %w", err)
	}
	if fromSchema == nil {
		return fmt.Errorf("schema not found for object type: %s", fromInstance.ObjectType)
	}

	// Check if relationship is defined in the schema
	var relationshipDef *domain.RelationshipDefinition
	for _, rel := range fromSchema.Relationships {
		if rel.Name == relationshipType && rel.TargetObject == toInstance.ObjectType {
			relationshipDef = &rel
			break
		}
	}

	if relationshipDef == nil {
		return fmt.Errorf("relationship '%s' not defined between %s and %s", relationshipType, fromInstance.ObjectType, toInstance.ObjectType)
	}

	// Validate relationship constraints based on type
	switch relationshipDef.Type {
	case domain.RelationshipOneToOne:
		// Check if from instance already has this relationship
		existing, err := s.relationshipRepo.GetRelationshipsByType(ctx, fromInstanceID, relationshipType)
		if err != nil {
			return fmt.Errorf("failed to check existing relationships: %w", err)
		}
		if len(existing) > 0 {
			return fmt.Errorf("one-to-one relationship '%s' already exists for instance %s", relationshipType, fromInstanceID)
		}

		// Check if to instance already has the inverse relationship
		existing, err = s.relationshipRepo.GetRelationshipsByType(ctx, toInstanceID, relationshipType)
		if err != nil {
			return fmt.Errorf("failed to check existing inverse relationships: %w", err)
		}
		if len(existing) > 0 {
			return fmt.Errorf("one-to-one relationship '%s' already exists for target instance %s", relationshipType, toInstanceID)
		}

	case domain.RelationshipOneToMany:
		// For one-to-many, check if the "one" side already has this relationship
		// This depends on which side is the "one" - typically the from side
		existing, err := s.relationshipRepo.GetRelationshipsByType(ctx, fromInstanceID, relationshipType)
		if err != nil {
			return fmt.Errorf("failed to check existing relationships: %w", err)
		}

		// Count relationships where this instance is the "from" side
		fromCount := 0
		for _, rel := range existing {
			if rel.FromInstanceID == fromInstanceID {
				fromCount++
			}
		}

		// If this is meant to be the "one" side and already has a relationship, reject
		// This logic might need to be more sophisticated based on relationship direction
		if fromCount > 0 {
			return fmt.Errorf("one-to-many relationship '%s' already exists for instance %s", relationshipType, fromInstanceID)
		}

	case domain.RelationshipManyToMany:
		// Many-to-many allows multiple relationships, so no additional validation needed
		// Just check for duplicates (already done in CreateRelationship)
	}

	return nil
}

// CheckDependencies checks for dependent instances before deletion
func (s *RelationshipService) CheckDependencies(ctx context.Context, instanceID uuid.UUID) ([]*domain.RelationshipInstance, error) {
	dependencies, err := s.relationshipRepo.GetDependentInstances(ctx, instanceID)
	if err != nil {
		return nil, fmt.Errorf("failed to check dependencies: %w", err)
	}

	return dependencies, nil
}

// HandleCascadeDelete handles cascade deletion based on cascade option
func (s *RelationshipService) HandleCascadeDelete(ctx context.Context, instanceID uuid.UUID, cascadeOption domain.CascadeOption) error {
	// Get all relationships where this instance is the target (dependencies)
	dependencies, err := s.relationshipRepo.GetDependentInstances(ctx, instanceID)
	if err != nil {
		return fmt.Errorf("failed to get dependencies: %w", err)
	}

	switch cascadeOption {
	case domain.CascadeRestrict:
		if len(dependencies) > 0 {
			return fmt.Errorf("cannot delete instance %s: %d dependent relationships exist", instanceID, len(dependencies))
		}

	case domain.CascadeCascade:
		// Delete all dependent instances recursively
		for _, dep := range dependencies {
			// First handle cascade for the dependent instance
			if err := s.HandleCascadeDelete(ctx, dep.FromInstanceID, cascadeOption); err != nil {
				return fmt.Errorf("failed to cascade delete dependent instance %s: %w", dep.FromInstanceID, err)
			}

			// Delete the dependent instance
			if err := s.instanceRepo.DeleteInstance(ctx, dep.FromInstanceID); err != nil {
				return fmt.Errorf("failed to delete dependent instance %s: %w", dep.FromInstanceID, err)
			}
		}

	case domain.CascadeSetNull:
		// Remove relationships but keep the instances
		for _, dep := range dependencies {
			if err := s.relationshipRepo.DeleteRelationship(ctx, dep.ID); err != nil {
				return fmt.Errorf("failed to remove relationship %s: %w", dep.ID, err)
			}
		}
	}

	// Delete all relationships where this instance is involved
	if err := s.relationshipRepo.DeleteRelationshipsByInstance(ctx, instanceID); err != nil {
		return fmt.Errorf("failed to delete instance relationships: %w", err)
	}

	s.logger.WithFields(logrus.Fields{
		"instance_id":    instanceID,
		"cascade_option": cascadeOption,
		"dependencies":   len(dependencies),
	}).Info("Cascade delete handled successfully")

	return nil
}

// GetRelationshipsByType retrieves relationships of a specific type for an instance
func (s *RelationshipService) GetRelationshipsByType(ctx context.Context, instanceID uuid.UUID, relationshipType string) ([]*domain.RelationshipInstance, error) {
	// Validate that instance exists
	instance, err := s.instanceRepo.GetInstance(ctx, instanceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get instance: %w", err)
	}
	if instance == nil {
		return nil, fmt.Errorf("instance not found: %s", instanceID)
	}

	relationships, err := s.relationshipRepo.GetRelationshipsByType(ctx, instanceID, relationshipType)
	if err != nil {
		return nil, fmt.Errorf("failed to get relationships by type: %w", err)
	}

	return relationships, nil
}

// GetRelationshipsByName retrieves relationships by name for an instance
func (s *RelationshipService) GetRelationshipsByName(ctx context.Context, instanceID uuid.UUID, relationshipName string) ([]*domain.RelationshipInstance, error) {
	// Validate that instance exists
	instance, err := s.instanceRepo.GetInstance(ctx, instanceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get instance: %w", err)
	}
	if instance == nil {
		return nil, fmt.Errorf("instance not found: %s", instanceID)
	}

	relationships, err := s.relationshipRepo.GetRelationshipsByName(ctx, instanceID, relationshipName)
	if err != nil {
		return nil, fmt.Errorf("failed to get relationships by name: %w", err)
	}

	return relationships, nil
}

// CreateRelationshipsBatch creates multiple relationships in a batch
func (s *RelationshipService) CreateRelationshipsBatch(ctx context.Context, relationships []*domain.RelationshipInstance) error {
	if len(relationships) == 0 {
		return nil
	}

	// Validate all relationships first
	for i, rel := range relationships {
		if err := s.ValidateRelationship(ctx, rel.FromInstanceID, rel.ToInstanceID, rel.RelationshipType); err != nil {
			return fmt.Errorf("relationship validation failed at index %d: %w", i, err)
		}

		// Check for duplicates
		exists, err := s.relationshipRepo.CheckRelationshipExists(ctx, rel.FromInstanceID, rel.ToInstanceID, rel.RelationshipType)
		if err != nil {
			return fmt.Errorf("failed to check relationship existence at index %d: %w", i, err)
		}
		if exists {
			return fmt.Errorf("relationship already exists at index %d between instances %s and %s", i, rel.FromInstanceID, rel.ToInstanceID)
		}
	}

	// Create all relationships in batch
	if err := s.relationshipRepo.BatchCreateRelationships(ctx, relationships); err != nil {
		return fmt.Errorf("failed to create relationships batch: %w", err)
	}

	s.logger.WithField("count", len(relationships)).Info("Batch relationships created successfully")

	return nil
}
