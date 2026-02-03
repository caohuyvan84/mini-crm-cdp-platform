package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sirupsen/logrus"

	"object-management-service/internal/domain"
)

// RelationshipRepository implements the RelationshipRepository interface
type RelationshipRepository struct {
	db     *pgxpool.Pool
	logger *logrus.Logger
}

// NewRelationshipRepository creates a new relationship repository
func NewRelationshipRepository(db *pgxpool.Pool, logger *logrus.Logger) *RelationshipRepository {
	return &RelationshipRepository{
		db:     db,
		logger: logger,
	}
}

// CreateRelationship creates a new relationship between object instances
func (r *RelationshipRepository) CreateRelationship(ctx context.Context, relationship *domain.RelationshipInstance) error {
	// Generate ID if not provided
	if relationship.ID == uuid.Nil {
		relationship.ID = uuid.New()
	}

	// Set timestamp
	relationship.CreatedAt = time.Now().UTC()

	query := `
		INSERT INTO object_relationships (id, from_instance_id, to_instance_id, relationship_type, relationship_name, created_at, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := r.db.Exec(ctx, query,
		relationship.ID,
		relationship.FromInstanceID,
		relationship.ToInstanceID,
		relationship.RelationshipType,
		relationship.RelationshipName,
		relationship.CreatedAt,
		relationship.CreatedBy,
	)

	if err != nil {
		r.logger.WithError(err).WithFields(logrus.Fields{
			"relationship_id":   relationship.ID,
			"from_instance_id":  relationship.FromInstanceID,
			"to_instance_id":    relationship.ToInstanceID,
			"relationship_type": relationship.RelationshipType,
		}).Error("Failed to create relationship")
		return fmt.Errorf("failed to create relationship: %w", err)
	}

	r.logger.WithFields(logrus.Fields{
		"relationship_id":   relationship.ID,
		"from_instance_id":  relationship.FromInstanceID,
		"to_instance_id":    relationship.ToInstanceID,
		"relationship_type": relationship.RelationshipType,
	}).Info("Relationship created successfully")

	return nil
}

// GetRelationship retrieves a relationship by ID
func (r *RelationshipRepository) GetRelationship(ctx context.Context, id uuid.UUID) (*domain.RelationshipInstance, error) {
	query := `
		SELECT id, from_instance_id, to_instance_id, relationship_type, relationship_name, created_at, created_by
		FROM object_relationships
		WHERE id = $1
	`

	row := r.db.QueryRow(ctx, query, id)
	return r.scanRelationship(row)
}

// DeleteRelationship deletes a relationship
func (r *RelationshipRepository) DeleteRelationship(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM object_relationships WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		r.logger.WithError(err).WithField("relationship_id", id).Error("Failed to delete relationship")
		return fmt.Errorf("failed to delete relationship: %w", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("relationship not found: %s", id)
	}

	r.logger.WithField("relationship_id", id).Info("Relationship deleted successfully")
	return nil
}

// GetInstanceRelationships retrieves all relationships for an instance
func (r *RelationshipRepository) GetInstanceRelationships(ctx context.Context, instanceID uuid.UUID) ([]*domain.RelationshipInstance, error) {
	query := `
		SELECT id, from_instance_id, to_instance_id, relationship_type, relationship_name, created_at, created_by
		FROM object_relationships
		WHERE from_instance_id = $1 OR to_instance_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, instanceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get instance relationships: %w", err)
	}
	defer rows.Close()

	var relationships []*domain.RelationshipInstance
	for rows.Next() {
		relationship, err := r.scanRelationship(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan relationship: %w", err)
		}
		relationships = append(relationships, relationship)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating relationships: %w", err)
	}

	return relationships, nil
}

// GetRelationshipsByType retrieves relationships of a specific type for an instance
func (r *RelationshipRepository) GetRelationshipsByType(ctx context.Context, instanceID uuid.UUID, relationshipType string) ([]*domain.RelationshipInstance, error) {
	query := `
		SELECT id, from_instance_id, to_instance_id, relationship_type, relationship_name, created_at, created_by
		FROM object_relationships
		WHERE (from_instance_id = $1 OR to_instance_id = $1) AND relationship_type = $2
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, instanceID, relationshipType)
	if err != nil {
		return nil, fmt.Errorf("failed to get relationships by type: %w", err)
	}
	defer rows.Close()

	var relationships []*domain.RelationshipInstance
	for rows.Next() {
		relationship, err := r.scanRelationship(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan relationship: %w", err)
		}
		relationships = append(relationships, relationship)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating relationships: %w", err)
	}

	return relationships, nil
}

// CheckRelationshipExists checks if a relationship already exists between two instances
func (r *RelationshipRepository) CheckRelationshipExists(ctx context.Context, fromID, toID uuid.UUID, relationshipType string) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1 FROM object_relationships 
			WHERE from_instance_id = $1 AND to_instance_id = $2 AND relationship_type = $3
		)
	`

	var exists bool
	err := r.db.QueryRow(ctx, query, fromID, toID, relationshipType).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check relationship existence: %w", err)
	}

	return exists, nil
}

// GetDependentInstances retrieves all instances that depend on the given instance
func (r *RelationshipRepository) GetDependentInstances(ctx context.Context, instanceID uuid.UUID) ([]*domain.RelationshipInstance, error) {
	query := `
		SELECT id, from_instance_id, to_instance_id, relationship_type, relationship_name, created_at, created_by
		FROM object_relationships
		WHERE to_instance_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, instanceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get dependent instances: %w", err)
	}
	defer rows.Close()

	var relationships []*domain.RelationshipInstance
	for rows.Next() {
		relationship, err := r.scanRelationship(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan relationship: %w", err)
		}
		relationships = append(relationships, relationship)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating dependent relationships: %w", err)
	}

	return relationships, nil
}

// GetRelationshipsByName retrieves relationships by name for an instance
func (r *RelationshipRepository) GetRelationshipsByName(ctx context.Context, instanceID uuid.UUID, relationshipName string) ([]*domain.RelationshipInstance, error) {
	query := `
		SELECT id, from_instance_id, to_instance_id, relationship_type, relationship_name, created_at, created_by
		FROM object_relationships
		WHERE (from_instance_id = $1 OR to_instance_id = $1) AND relationship_name = $2
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, instanceID, relationshipName)
	if err != nil {
		return nil, fmt.Errorf("failed to get relationships by name: %w", err)
	}
	defer rows.Close()

	var relationships []*domain.RelationshipInstance
	for rows.Next() {
		relationship, err := r.scanRelationship(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan relationship: %w", err)
		}
		relationships = append(relationships, relationship)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating relationships: %w", err)
	}

	return relationships, nil
}

// DeleteRelationshipsByInstance deletes all relationships for an instance
func (r *RelationshipRepository) DeleteRelationshipsByInstance(ctx context.Context, instanceID uuid.UUID) error {
	query := `
		DELETE FROM object_relationships 
		WHERE from_instance_id = $1 OR to_instance_id = $1
	`

	result, err := r.db.Exec(ctx, query, instanceID)
	if err != nil {
		r.logger.WithError(err).WithField("instance_id", instanceID).Error("Failed to delete relationships by instance")
		return fmt.Errorf("failed to delete relationships by instance: %w", err)
	}

	rowsAffected := result.RowsAffected()
	r.logger.WithFields(logrus.Fields{
		"instance_id":   instanceID,
		"rows_affected": rowsAffected,
	}).Info("Relationships deleted by instance")

	return nil
}

// DeleteRelationshipsByInstanceAndType deletes relationships of a specific type for an instance
func (r *RelationshipRepository) DeleteRelationshipsByInstanceAndType(ctx context.Context, instanceID uuid.UUID, relationshipType string) error {
	query := `
		DELETE FROM object_relationships 
		WHERE (from_instance_id = $1 OR to_instance_id = $1) AND relationship_type = $2
	`

	result, err := r.db.Exec(ctx, query, instanceID, relationshipType)
	if err != nil {
		r.logger.WithError(err).WithFields(logrus.Fields{
			"instance_id":       instanceID,
			"relationship_type": relationshipType,
		}).Error("Failed to delete relationships by instance and type")
		return fmt.Errorf("failed to delete relationships by instance and type: %w", err)
	}

	rowsAffected := result.RowsAffected()
	r.logger.WithFields(logrus.Fields{
		"instance_id":       instanceID,
		"relationship_type": relationshipType,
		"rows_affected":     rowsAffected,
	}).Info("Relationships deleted by instance and type")

	return nil
}

// BatchCreateRelationships creates multiple relationships in a batch
func (r *RelationshipRepository) BatchCreateRelationships(ctx context.Context, relationships []*domain.RelationshipInstance) error {
	if len(relationships) == 0 {
		return nil
	}

	// Begin transaction
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Prepare batch insert
	batch := &pgx.Batch{}
	query := `
		INSERT INTO object_relationships (id, from_instance_id, to_instance_id, relationship_type, relationship_name, created_at, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	now := time.Now().UTC()
	for _, relationship := range relationships {
		if relationship.ID == uuid.Nil {
			relationship.ID = uuid.New()
		}
		relationship.CreatedAt = now

		batch.Queue(query,
			relationship.ID,
			relationship.FromInstanceID,
			relationship.ToInstanceID,
			relationship.RelationshipType,
			relationship.RelationshipName,
			relationship.CreatedAt,
			relationship.CreatedBy,
		)
	}

	// Execute batch
	results := tx.SendBatch(ctx, batch)
	defer results.Close()

	for i := 0; i < len(relationships); i++ {
		_, err := results.Exec()
		if err != nil {
			return fmt.Errorf("failed to execute batch relationship insert at index %d: %w", i, err)
		}
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit batch relationship insert: %w", err)
	}

	r.logger.WithField("count", len(relationships)).Info("Batch relationships created successfully")
	return nil
}

// scanRelationship scans a database row into a RelationshipInstance
func (r *RelationshipRepository) scanRelationship(row pgx.Row) (*domain.RelationshipInstance, error) {
	var relationship domain.RelationshipInstance

	err := row.Scan(
		&relationship.ID,
		&relationship.FromInstanceID,
		&relationship.ToInstanceID,
		&relationship.RelationshipType,
		&relationship.RelationshipName,
		&relationship.CreatedAt,
		&relationship.CreatedBy,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to scan relationship: %w", err)
	}

	return &relationship, nil
}
