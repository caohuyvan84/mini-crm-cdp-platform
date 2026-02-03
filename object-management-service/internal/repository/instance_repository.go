package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sirupsen/logrus"

	"object-management-service/internal/domain"
)

// SearchService defines the interface for search operations
type SearchService interface {
	IndexInstance(ctx context.Context, instance *domain.ObjectInstance) error
	DeleteInstance(ctx context.Context, objectType string, instanceID string) error
	SearchInstances(ctx context.Context, query *domain.SearchQuery) (*domain.SearchResult, error)
	FullTextSearch(ctx context.Context, objectType, searchText string, page, pageSize int) (*domain.SearchResult, error)
}

// InstanceRepository implements the ObjectInstanceRepository interface
type InstanceRepository struct {
	db            *pgxpool.Pool
	searchService SearchService
	logger        *logrus.Logger
}

// NewInstanceRepository creates a new instance repository
func NewInstanceRepository(db *pgxpool.Pool, searchService SearchService, logger *logrus.Logger) *InstanceRepository {
	return &InstanceRepository{
		db:            db,
		searchService: searchService,
		logger:        logger,
	}
}

// CreateInstance creates a new object instance
func (r *InstanceRepository) CreateInstance(ctx context.Context, instance *domain.ObjectInstance) error {
	// Generate ID if not provided
	if instance.ID == uuid.Nil {
		instance.ID = uuid.New()
	}

	// Set timestamps
	now := time.Now().UTC()
	instance.CreatedAt = now
	instance.UpdatedAt = now

	// Marshal data to JSON
	dataJSON, err := json.Marshal(instance.Data)
	if err != nil {
		return fmt.Errorf("failed to marshal instance data: %w", err)
	}

	query := `
		INSERT INTO object_instances (id, object_type, data, created_at, updated_at, created_by, updated_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err = r.db.Exec(ctx, query,
		instance.ID,
		instance.ObjectType,
		dataJSON,
		instance.CreatedAt,
		instance.UpdatedAt,
		instance.CreatedBy,
		instance.UpdatedBy,
	)

	if err != nil {
		r.logger.WithError(err).WithFields(logrus.Fields{
			"instance_id": instance.ID,
			"object_type": instance.ObjectType,
		}).Error("Failed to create instance")
		return fmt.Errorf("failed to create instance: %w", err)
	}

	// Index in Elasticsearch for search
	if r.searchService != nil {
		if err := r.searchService.IndexInstance(ctx, instance); err != nil {
			r.logger.WithError(err).WithField("instance_id", instance.ID).Warn("Failed to index instance in Elasticsearch")
			// Don't fail the operation if search indexing fails
		}
	}

	r.logger.WithFields(logrus.Fields{
		"instance_id": instance.ID,
		"object_type": instance.ObjectType,
	}).Info("Instance created successfully")

	return nil
}

// GetInstance retrieves an instance by ID
func (r *InstanceRepository) GetInstance(ctx context.Context, id uuid.UUID) (*domain.ObjectInstance, error) {
	query := `
		SELECT id, object_type, data, created_at, updated_at, created_by, updated_by
		FROM object_instances
		WHERE id = $1
	`

	row := r.db.QueryRow(ctx, query, id)
	return r.scanInstance(row)
}

// UpdateInstance updates an existing instance
func (r *InstanceRepository) UpdateInstance(ctx context.Context, instance *domain.ObjectInstance) error {
	// Set update timestamp
	instance.UpdatedAt = time.Now().UTC()

	// Marshal data to JSON
	dataJSON, err := json.Marshal(instance.Data)
	if err != nil {
		return fmt.Errorf("failed to marshal instance data: %w", err)
	}

	query := `
		UPDATE object_instances 
		SET data = $1, updated_at = $2, updated_by = $3
		WHERE id = $4
	`

	result, err := r.db.Exec(ctx, query,
		dataJSON,
		instance.UpdatedAt,
		instance.UpdatedBy,
		instance.ID,
	)

	if err != nil {
		r.logger.WithError(err).WithField("instance_id", instance.ID).Error("Failed to update instance")
		return fmt.Errorf("failed to update instance: %w", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("instance not found: %s", instance.ID)
	}

	// Update in Elasticsearch for search
	if r.searchService != nil {
		if err := r.searchService.IndexInstance(ctx, instance); err != nil {
			r.logger.WithError(err).WithField("instance_id", instance.ID).Warn("Failed to update instance in Elasticsearch")
			// Don't fail the operation if search indexing fails
		}
	}

	r.logger.WithField("instance_id", instance.ID).Info("Instance updated successfully")
	return nil
}

// DeleteInstance soft deletes an instance
func (r *InstanceRepository) DeleteInstance(ctx context.Context, id uuid.UUID) error {
	// Get the instance first to know the object type for Elasticsearch
	var objectType string
	getQuery := `SELECT object_type FROM object_instances WHERE id = $1`
	err := r.db.QueryRow(ctx, getQuery, id).Scan(&objectType)
	if err != nil && err != pgx.ErrNoRows {
		r.logger.WithError(err).WithField("instance_id", id).Error("Failed to get instance for deletion")
		return fmt.Errorf("failed to get instance for deletion: %w", err)
	}

	// For now, we'll do a hard delete. In production, you might want soft delete
	query := `DELETE FROM object_instances WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		r.logger.WithError(err).WithField("instance_id", id).Error("Failed to delete instance")
		return fmt.Errorf("failed to delete instance: %w", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("instance not found: %s", id)
	}

	// Remove from Elasticsearch
	if r.searchService != nil && objectType != "" {
		if err := r.searchService.DeleteInstance(ctx, objectType, id.String()); err != nil {
			r.logger.WithError(err).WithField("instance_id", id).Warn("Failed to delete instance from Elasticsearch")
			// Don't fail the operation if search deletion fails
		}
	}

	r.logger.WithField("instance_id", id).Info("Instance deleted successfully")
	return nil
}

// ListInstances retrieves a paginated list of instances for an object type
func (r *InstanceRepository) ListInstances(ctx context.Context, objectType string, page, pageSize int) ([]*domain.ObjectInstance, int64, error) {
	// Calculate offset
	offset := (page - 1) * pageSize

	// Get total count
	countQuery := `SELECT COUNT(*) FROM object_instances WHERE object_type = $1`
	var total int64
	err := r.db.QueryRow(ctx, countQuery, objectType).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count instances: %w", err)
	}

	// Get instances
	query := `
		SELECT id, object_type, data, created_at, updated_at, created_by, updated_by
		FROM object_instances
		WHERE object_type = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(ctx, query, objectType, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list instances: %w", err)
	}
	defer rows.Close()

	var instances []*domain.ObjectInstance
	for rows.Next() {
		instance, err := r.scanInstance(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan instance: %w", err)
		}
		instances = append(instances, instance)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating instances: %w", err)
	}

	return instances, total, nil
}

// SearchInstances performs a search query on instances
func (r *InstanceRepository) SearchInstances(ctx context.Context, query *domain.SearchQuery) (*domain.SearchResult, error) {
	// Use Elasticsearch for advanced search if available
	if r.searchService != nil {
		result, err := r.searchService.SearchInstances(ctx, query)
		if err != nil {
			r.logger.WithError(err).Warn("Elasticsearch search failed, falling back to PostgreSQL")
			// Fall back to PostgreSQL search
		} else {
			return result, nil
		}
	}

	// Fallback to PostgreSQL-based search
	return r.searchInstancesPostgreSQL(ctx, query)
}

// searchInstancesPostgreSQL performs PostgreSQL-based search (fallback)
func (r *InstanceRepository) searchInstancesPostgreSQL(ctx context.Context, query *domain.SearchQuery) (*domain.SearchResult, error) {
	// Build WHERE clause from filters
	whereClause, args := r.buildWhereClause(query)

	// Calculate offset
	offset := (query.Page - 1) * query.PageSize

	// Build ORDER BY clause
	orderBy := "created_at DESC"
	if query.SortBy != "" {
		direction := "ASC"
		if query.SortOrder == "DESC" {
			direction = "DESC"
		}
		// For JSONB fields, we need to extract the value
		if query.SortBy == "created_at" || query.SortBy == "updated_at" {
			orderBy = fmt.Sprintf("%s %s", query.SortBy, direction)
		} else {
			orderBy = fmt.Sprintf("data->>'%s' %s", query.SortBy, direction)
		}
	}

	// Count total matching records
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) 
		FROM object_instances 
		WHERE object_type = $1 %s
	`, whereClause)

	countArgs := append([]interface{}{query.ObjectType}, args...)
	var total int64
	err := r.db.QueryRow(ctx, countQuery, countArgs...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count search results: %w", err)
	}

	// Get matching instances
	searchQuery := fmt.Sprintf(`
		SELECT id, object_type, data, created_at, updated_at, created_by, updated_by
		FROM object_instances
		WHERE object_type = $1 %s
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, whereClause, orderBy, len(countArgs)+1, len(countArgs)+2)

	searchArgs := append(countArgs, query.PageSize, offset)
	rows, err := r.db.Query(ctx, searchQuery, searchArgs...)
	if err != nil {
		return nil, fmt.Errorf("failed to search instances: %w", err)
	}
	defer rows.Close()

	var instances []domain.ObjectInstance
	for rows.Next() {
		instance, err := r.scanInstance(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan instance: %w", err)
		}
		instances = append(instances, *instance)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating search results: %w", err)
	}

	totalPages := int((total + int64(query.PageSize) - 1) / int64(query.PageSize))

	return &domain.SearchResult{
		Instances:  instances,
		Total:      total,
		Page:       query.Page,
		PageSize:   query.PageSize,
		TotalPages: totalPages,
	}, nil
}

// FullTextSearch performs full-text search on instances
func (r *InstanceRepository) FullTextSearch(ctx context.Context, objectType, searchText string, page, pageSize int) (*domain.SearchResult, error) {
	// Use Elasticsearch for full-text search if available
	if r.searchService != nil {
		result, err := r.searchService.FullTextSearch(ctx, objectType, searchText, page, pageSize)
		if err != nil {
			r.logger.WithError(err).Warn("Elasticsearch full-text search failed, falling back to PostgreSQL")
			// Fall back to PostgreSQL search
		} else {
			return result, nil
		}
	}

	// Fallback to PostgreSQL-based full-text search
	return r.fullTextSearchPostgreSQL(ctx, objectType, searchText, page, pageSize)
}

// fullTextSearchPostgreSQL performs PostgreSQL-based full-text search (fallback)
func (r *InstanceRepository) fullTextSearchPostgreSQL(ctx context.Context, objectType, searchText string, page, pageSize int) (*domain.SearchResult, error) {
	// Calculate offset
	offset := (page - 1) * pageSize

	// Build full-text search query using PostgreSQL's JSONB operators
	searchPattern := fmt.Sprintf("%%%s%%", strings.ToLower(searchText))

	// Count total matching records
	countQuery := `
		SELECT COUNT(*) 
		FROM object_instances 
		WHERE object_type = $1 
		AND (
			LOWER(data::text) LIKE $2
		)
	`

	var total int64
	err := r.db.QueryRow(ctx, countQuery, objectType, searchPattern).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count full-text search results: %w", err)
	}

	// Get matching instances
	searchQuery := `
		SELECT id, object_type, data, created_at, updated_at, created_by, updated_by
		FROM object_instances
		WHERE object_type = $1 
		AND (
			LOWER(data::text) LIKE $2
		)
		ORDER BY updated_at DESC
		LIMIT $3 OFFSET $4
	`

	rows, err := r.db.Query(ctx, searchQuery, objectType, searchPattern, pageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to execute full-text search: %w", err)
	}
	defer rows.Close()

	var instances []domain.ObjectInstance
	for rows.Next() {
		instance, err := r.scanInstance(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan instance: %w", err)
		}
		instances = append(instances, *instance)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating full-text search results: %w", err)
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	return &domain.SearchResult{
		Instances:  instances,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// CountInstances returns the total count of instances for an object type
func (r *InstanceRepository) CountInstances(ctx context.Context, objectType string) (int64, error) {
	query := `SELECT COUNT(*) FROM object_instances WHERE object_type = $1`

	var count int64
	err := r.db.QueryRow(ctx, query, objectType).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count instances: %w", err)
	}

	return count, nil
}

// CreateInstancesBatch creates multiple instances in a batch
func (r *InstanceRepository) CreateInstancesBatch(ctx context.Context, instances []*domain.ObjectInstance) error {
	if len(instances) == 0 {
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
		INSERT INTO object_instances (id, object_type, data, created_at, updated_at, created_by, updated_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	now := time.Now().UTC()
	for _, instance := range instances {
		if instance.ID == uuid.Nil {
			instance.ID = uuid.New()
		}
		instance.CreatedAt = now
		instance.UpdatedAt = now

		dataJSON, err := json.Marshal(instance.Data)
		if err != nil {
			return fmt.Errorf("failed to marshal instance data: %w", err)
		}

		batch.Queue(query,
			instance.ID,
			instance.ObjectType,
			dataJSON,
			instance.CreatedAt,
			instance.UpdatedAt,
			instance.CreatedBy,
			instance.UpdatedBy,
		)
	}

	// Execute batch
	results := tx.SendBatch(ctx, batch)
	defer results.Close()

	for i := 0; i < len(instances); i++ {
		_, err := results.Exec()
		if err != nil {
			return fmt.Errorf("failed to execute batch insert at index %d: %w", i, err)
		}
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit batch insert: %w", err)
	}

	// Index all instances in Elasticsearch
	if r.searchService != nil {
		for _, instance := range instances {
			if err := r.searchService.IndexInstance(ctx, instance); err != nil {
				r.logger.WithError(err).WithField("instance_id", instance.ID).Warn("Failed to index instance in Elasticsearch")
				// Don't fail the operation if search indexing fails
			}
		}
	}

	r.logger.WithField("count", len(instances)).Info("Batch instances created successfully")
	return nil
}

// UpdateInstancesBatch updates multiple instances in a batch
func (r *InstanceRepository) UpdateInstancesBatch(ctx context.Context, instances []*domain.ObjectInstance) error {
	if len(instances) == 0 {
		return nil
	}

	// Begin transaction
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Prepare batch update
	batch := &pgx.Batch{}
	query := `
		UPDATE object_instances 
		SET data = $1, updated_at = $2, updated_by = $3
		WHERE id = $4
	`

	now := time.Now().UTC()
	for _, instance := range instances {
		instance.UpdatedAt = now

		dataJSON, err := json.Marshal(instance.Data)
		if err != nil {
			return fmt.Errorf("failed to marshal instance data: %w", err)
		}

		batch.Queue(query,
			dataJSON,
			instance.UpdatedAt,
			instance.UpdatedBy,
			instance.ID,
		)
	}

	// Execute batch
	results := tx.SendBatch(ctx, batch)
	defer results.Close()

	for i := 0; i < len(instances); i++ {
		result, err := results.Exec()
		if err != nil {
			return fmt.Errorf("failed to execute batch update at index %d: %w", i, err)
		}
		if result.RowsAffected() == 0 {
			return fmt.Errorf("instance not found at index %d: %s", i, instances[i].ID)
		}
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit batch update: %w", err)
	}

	// Update all instances in Elasticsearch
	if r.searchService != nil {
		for _, instance := range instances {
			if err := r.searchService.IndexInstance(ctx, instance); err != nil {
				r.logger.WithError(err).WithField("instance_id", instance.ID).Warn("Failed to update instance in Elasticsearch")
				// Don't fail the operation if search indexing fails
			}
		}
	}

	r.logger.WithField("count", len(instances)).Info("Batch instances updated successfully")
	return nil
}

// DeleteInstancesBatch deletes multiple instances in a batch
func (r *InstanceRepository) DeleteInstancesBatch(ctx context.Context, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}

	// Get object types for Elasticsearch deletion
	var objectTypes []string
	if r.searchService != nil {
		getQuery := `SELECT object_type FROM object_instances WHERE id = ANY($1)`
		rows, err := r.db.Query(ctx, getQuery, ids)
		if err != nil {
			r.logger.WithError(err).Warn("Failed to get object types for Elasticsearch deletion")
		} else {
			defer rows.Close()
			for rows.Next() {
				var objectType string
				if err := rows.Scan(&objectType); err == nil {
					objectTypes = append(objectTypes, objectType)
				}
			}
		}
	}

	// Begin transaction
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Prepare batch delete
	batch := &pgx.Batch{}
	query := `DELETE FROM object_instances WHERE id = $1`

	for _, id := range ids {
		batch.Queue(query, id)
	}

	// Execute batch
	results := tx.SendBatch(ctx, batch)
	defer results.Close()

	deletedCount := 0
	for i := 0; i < len(ids); i++ {
		result, err := results.Exec()
		if err != nil {
			return fmt.Errorf("failed to execute batch delete at index %d: %w", i, err)
		}
		if result.RowsAffected() > 0 {
			deletedCount++
		}
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit batch delete: %w", err)
	}

	// Remove from Elasticsearch
	if r.searchService != nil {
		for i, id := range ids {
			if i < len(objectTypes) {
				if err := r.searchService.DeleteInstance(ctx, objectTypes[i], id.String()); err != nil {
					r.logger.WithError(err).WithField("instance_id", id).Warn("Failed to delete instance from Elasticsearch")
					// Don't fail the operation if search deletion fails
				}
			}
		}
	}

	r.logger.WithFields(logrus.Fields{
		"requested": len(ids),
		"deleted":   deletedCount,
	}).Info("Batch instances deleted successfully")

	return nil
}

// buildWhereClause builds WHERE clause from search filters
func (r *InstanceRepository) buildWhereClause(query *domain.SearchQuery) (string, []interface{}) {
	if len(query.Filters) == 0 {
		return "", []interface{}{}
	}

	var conditions []string
	var args []interface{}
	argIndex := 2 // Start from 2 because $1 is object_type

	logic := "AND"
	if query.Logic == "OR" {
		logic = "OR"
	}

	for _, filter := range query.Filters {
		condition, arg := r.buildFilterCondition(filter, argIndex)
		if condition != "" {
			conditions = append(conditions, condition)
			args = append(args, arg)
			argIndex++
		}
	}

	if len(conditions) == 0 {
		return "", []interface{}{}
	}

	whereClause := fmt.Sprintf("AND (%s)", strings.Join(conditions, " "+logic+" "))
	return whereClause, args
}

// buildFilterCondition builds a single filter condition
func (r *InstanceRepository) buildFilterCondition(filter domain.SearchFilter, argIndex int) (string, interface{}) {
	switch filter.Operator {
	case "eq", "equals":
		return fmt.Sprintf("data->>'%s' = $%d", filter.Field, argIndex), filter.Value
	case "ne", "not_equals":
		return fmt.Sprintf("data->>'%s' != $%d", filter.Field, argIndex), filter.Value
	case "contains":
		return fmt.Sprintf("data->>'%s' ILIKE $%d", filter.Field, argIndex), fmt.Sprintf("%%%v%%", filter.Value)
	case "starts_with":
		return fmt.Sprintf("data->>'%s' ILIKE $%d", filter.Field, argIndex), fmt.Sprintf("%v%%", filter.Value)
	case "ends_with":
		return fmt.Sprintf("data->>'%s' ILIKE $%d", filter.Field, argIndex), fmt.Sprintf("%%%v", filter.Value)
	case "gt", "greater_than":
		return fmt.Sprintf("(data->>'%s')::numeric > $%d", filter.Field, argIndex), filter.Value
	case "gte", "greater_than_equals":
		return fmt.Sprintf("(data->>'%s')::numeric >= $%d", filter.Field, argIndex), filter.Value
	case "lt", "less_than":
		return fmt.Sprintf("(data->>'%s')::numeric < $%d", filter.Field, argIndex), filter.Value
	case "lte", "less_than_equals":
		return fmt.Sprintf("(data->>'%s')::numeric <= $%d", filter.Field, argIndex), filter.Value
	case "is_null":
		return fmt.Sprintf("data->>'%s' IS NULL", filter.Field), nil
	case "is_not_null":
		return fmt.Sprintf("data->>'%s' IS NOT NULL", filter.Field), nil
	default:
		return "", nil
	}
}

// scanInstance scans a database row into an ObjectInstance
func (r *InstanceRepository) scanInstance(row pgx.Row) (*domain.ObjectInstance, error) {
	var instance domain.ObjectInstance
	var dataJSON []byte

	err := row.Scan(
		&instance.ID,
		&instance.ObjectType,
		&dataJSON,
		&instance.CreatedAt,
		&instance.UpdatedAt,
		&instance.CreatedBy,
		&instance.UpdatedBy,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to scan instance: %w", err)
	}

	// Unmarshal JSON data
	if err := json.Unmarshal(dataJSON, &instance.Data); err != nil {
		return nil, fmt.Errorf("failed to unmarshal instance data: %w", err)
	}

	return &instance, nil
}
