package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sirupsen/logrus"

	"object-management-service/internal/domain"
)

// SchemaRepository implements the ObjectSchemaRepository interface
type SchemaRepository struct {
	db     *pgxpool.Pool
	logger *logrus.Logger
}

// NewSchemaRepository creates a new schema repository
func NewSchemaRepository(db *pgxpool.Pool, logger *logrus.Logger) *SchemaRepository {
	return &SchemaRepository{
		db:     db,
		logger: logger,
	}
}

// CreateSchema creates a new object schema
func (r *SchemaRepository) CreateSchema(ctx context.Context, schema *domain.ObjectSchema) error {
	// Generate ID if not provided
	if schema.ID == uuid.Nil {
		schema.ID = uuid.New()
	}

	// Set timestamps
	now := time.Now().UTC()
	schema.CreatedAt = now
	schema.UpdatedAt = now
	schema.Version = 1
	schema.IsActive = true

	// Marshal fields and relationships to JSON
	fieldsJSON, err := json.Marshal(schema.Fields)
	if err != nil {
		return fmt.Errorf("failed to marshal fields: %w", err)
	}

	relationshipsJSON, err := json.Marshal(schema.Relationships)
	if err != nil {
		return fmt.Errorf("failed to marshal relationships: %w", err)
	}

	query := `
		INSERT INTO objects (id, name, display_name, description, fields, relationships, version, is_active, created_at, updated_at, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	_, err = r.db.Exec(ctx, query,
		schema.ID,
		schema.Name,
		schema.DisplayName,
		schema.Description,
		fieldsJSON,
		relationshipsJSON,
		schema.Version,
		schema.IsActive,
		schema.CreatedAt,
		schema.UpdatedAt,
		schema.CreatedBy,
	)

	if err != nil {
		r.logger.WithError(err).WithField("schema_name", schema.Name).Error("Failed to create schema")
		return fmt.Errorf("failed to create schema: %w", err)
	}

	r.logger.WithFields(logrus.Fields{
		"schema_id":   schema.ID,
		"schema_name": schema.Name,
	}).Info("Schema created successfully")

	return nil
}

// GetSchema retrieves a schema by name
func (r *SchemaRepository) GetSchema(ctx context.Context, name string) (*domain.ObjectSchema, error) {
	query := `
		SELECT id, name, display_name, description, fields, relationships, version, is_active, created_at, updated_at, created_by
		FROM objects
		WHERE name = $1 AND is_active = true
		ORDER BY version DESC
		LIMIT 1
	`

	row := r.db.QueryRow(ctx, query, name)
	return r.scanSchema(row)
}

// GetSchemaByID retrieves a schema by ID
func (r *SchemaRepository) GetSchemaByID(ctx context.Context, id uuid.UUID) (*domain.ObjectSchema, error) {
	query := `
		SELECT id, name, display_name, description, fields, relationships, version, is_active, created_at, updated_at, created_by
		FROM objects
		WHERE id = $1
	`

	row := r.db.QueryRow(ctx, query, id)
	return r.scanSchema(row)
}

// UpdateSchema updates an existing schema (creates a new version)
func (r *SchemaRepository) UpdateSchema(ctx context.Context, schema *domain.ObjectSchema) error {
	// Get current schema to increment version
	currentSchema, err := r.GetSchema(ctx, schema.Name)
	if err != nil {
		return fmt.Errorf("failed to get current schema: %w", err)
	}

	// Create new version
	schema.ID = uuid.New()
	schema.Version = currentSchema.Version + 1
	schema.UpdatedAt = time.Now().UTC()
	schema.IsActive = true

	// Deactivate old version
	deactivateQuery := `
		UPDATE objects 
		SET is_active = false, updated_at = $1
		WHERE name = $2 AND is_active = true
	`

	_, err = r.db.Exec(ctx, deactivateQuery, schema.UpdatedAt, schema.Name)
	if err != nil {
		return fmt.Errorf("failed to deactivate old schema version: %w", err)
	}

	// Create new version
	return r.CreateSchema(ctx, schema)
}

// DeleteSchema soft deletes a schema
func (r *SchemaRepository) DeleteSchema(ctx context.Context, name string) error {
	query := `
		UPDATE objects 
		SET is_active = false, updated_at = $1
		WHERE name = $2 AND is_active = true
	`

	result, err := r.db.Exec(ctx, query, time.Now().UTC(), name)
	if err != nil {
		return fmt.Errorf("failed to delete schema: %w", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("schema not found: %s", name)
	}

	r.logger.WithField("schema_name", name).Info("Schema deleted successfully")
	return nil
}

// ListSchemas retrieves a paginated list of schemas
func (r *SchemaRepository) ListSchemas(ctx context.Context, page, pageSize int) ([]*domain.ObjectSchema, int64, error) {
	// Calculate offset
	offset := (page - 1) * pageSize

	// Get total count
	countQuery := `
		SELECT COUNT(DISTINCT name) 
		FROM objects 
		WHERE is_active = true
	`

	var total int64
	err := r.db.QueryRow(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count schemas: %w", err)
	}

	// Get schemas (latest version of each)
	query := `
		SELECT DISTINCT ON (name) id, name, display_name, description, fields, relationships, version, is_active, created_at, updated_at, created_by
		FROM objects
		WHERE is_active = true
		ORDER BY name, version DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(ctx, query, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list schemas: %w", err)
	}
	defer rows.Close()

	var schemas []*domain.ObjectSchema
	for rows.Next() {
		schema, err := r.scanSchema(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan schema: %w", err)
		}
		schemas = append(schemas, schema)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating schemas: %w", err)
	}

	return schemas, total, nil
}

// GetSchemaVersions retrieves all versions of a schema
func (r *SchemaRepository) GetSchemaVersions(ctx context.Context, name string) ([]*domain.ObjectSchema, error) {
	query := `
		SELECT id, name, display_name, description, fields, relationships, version, is_active, created_at, updated_at, created_by
		FROM objects
		WHERE name = $1
		ORDER BY version DESC
	`

	rows, err := r.db.Query(ctx, query, name)
	if err != nil {
		return nil, fmt.Errorf("failed to get schema versions: %w", err)
	}
	defer rows.Close()

	var schemas []*domain.ObjectSchema
	for rows.Next() {
		schema, err := r.scanSchema(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan schema: %w", err)
		}
		schemas = append(schemas, schema)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating schema versions: %w", err)
	}

	return schemas, nil
}

// GetSchemaVersion retrieves a specific version of a schema
func (r *SchemaRepository) GetSchemaVersion(ctx context.Context, name string, version int) (*domain.ObjectSchema, error) {
	query := `
		SELECT id, name, display_name, description, fields, relationships, version, is_active, created_at, updated_at, created_by
		FROM objects
		WHERE name = $1 AND version = $2
	`

	row := r.db.QueryRow(ctx, query, name, version)
	return r.scanSchema(row)
}

// scanSchema scans a database row into an ObjectSchema
func (r *SchemaRepository) scanSchema(row pgx.Row) (*domain.ObjectSchema, error) {
	var schema domain.ObjectSchema
	var fieldsJSON, relationshipsJSON []byte

	err := row.Scan(
		&schema.ID,
		&schema.Name,
		&schema.DisplayName,
		&schema.Description,
		&fieldsJSON,
		&relationshipsJSON,
		&schema.Version,
		&schema.IsActive,
		&schema.CreatedAt,
		&schema.UpdatedAt,
		&schema.CreatedBy,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to scan schema: %w", err)
	}

	// Unmarshal JSON fields
	if err := json.Unmarshal(fieldsJSON, &schema.Fields); err != nil {
		return nil, fmt.Errorf("failed to unmarshal fields: %w", err)
	}

	if err := json.Unmarshal(relationshipsJSON, &schema.Relationships); err != nil {
		return nil, fmt.Errorf("failed to unmarshal relationships: %w", err)
	}

	return &schema, nil
}
