package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"object-management-service/internal/domain"
)

// SchemaHandler handles HTTP requests for object schemas
type SchemaHandler struct {
	schemaService domain.ObjectSchemaService
	logger        *logrus.Logger
}

// NewSchemaHandler creates a new schema handler
func NewSchemaHandler(schemaService domain.ObjectSchemaService, logger *logrus.Logger) *SchemaHandler {
	return &SchemaHandler{
		schemaService: schemaService,
		logger:        logger,
	}
}

// CreateSchemaRequest represents the request body for creating a schema
type CreateSchemaRequest struct {
	Name          string                          `json:"name" binding:"required,min=1,max=100"`
	DisplayName   string                          `json:"displayName" binding:"required,min=1,max=200"`
	Description   string                          `json:"description"`
	Fields        []domain.FieldDefinition        `json:"fields" binding:"required,min=1"`
	Relationships []domain.RelationshipDefinition `json:"relationships"`
}

// UpdateSchemaRequest represents the request body for updating a schema
type UpdateSchemaRequest struct {
	DisplayName   string                          `json:"displayName" binding:"required,min=1,max=200"`
	Description   string                          `json:"description"`
	Fields        []domain.FieldDefinition        `json:"fields" binding:"required,min=1"`
	Relationships []domain.RelationshipDefinition `json:"relationships"`
}

// ListSchemasResponse represents the response for listing schemas
type ListSchemasResponse struct {
	Schemas    []*domain.ObjectSchema `json:"schemas"`
	Total      int64                  `json:"total"`
	Page       int                    `json:"page"`
	PageSize   int                    `json:"pageSize"`
	TotalPages int                    `json:"totalPages"`
}

// CreateSchema creates a new object schema
func (h *SchemaHandler) CreateSchema(c *gin.Context) {
	var req CreateSchemaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Warn("Invalid create schema request")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"details": err.Error(),
		})
		return
	}

	// Get user ID from context (would be set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	createdBy, err := uuid.Parse(userID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Create schema object
	schema := &domain.ObjectSchema{
		Name:          req.Name,
		DisplayName:   req.DisplayName,
		Description:   req.Description,
		Fields:        req.Fields,
		Relationships: req.Relationships,
		CreatedBy:     createdBy,
	}

	// Create schema
	createdSchema, err := h.schemaService.CreateSchema(c.Request.Context(), schema)
	if err != nil {
		h.logger.WithError(err).WithField("schema_name", req.Name).Error("Failed to create schema")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to create schema",
			"details": err.Error(),
		})
		return
	}

	h.logger.WithFields(logrus.Fields{
		"schema_id":   createdSchema.ID,
		"schema_name": createdSchema.Name,
		"user_id":     userID,
	}).Info("Schema created via API")

	c.JSON(http.StatusCreated, createdSchema)
}

// GetSchema retrieves a schema by name
func (h *SchemaHandler) GetSchema(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Schema name is required"})
		return
	}

	schema, err := h.schemaService.GetSchema(c.Request.Context(), name)
	if err != nil {
		h.logger.WithError(err).WithField("schema_name", name).Error("Failed to get schema")
		if err.Error() == "schema not found: "+name {
			c.JSON(http.StatusNotFound, gin.H{"error": "Schema not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Failed to get schema",
				"details": err.Error(),
			})
		}
		return
	}

	c.JSON(http.StatusOK, schema)
}

// UpdateSchema updates an existing schema
func (h *SchemaHandler) UpdateSchema(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Schema name is required"})
		return
	}

	var req UpdateSchemaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Warn("Invalid update schema request")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"details": err.Error(),
		})
		return
	}

	// Get user ID from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	updatedBy, err := uuid.Parse(userID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Create updated schema object
	schema := &domain.ObjectSchema{
		Name:          name,
		DisplayName:   req.DisplayName,
		Description:   req.Description,
		Fields:        req.Fields,
		Relationships: req.Relationships,
		CreatedBy:     updatedBy, // This will be overridden with original creator
	}

	// Update schema
	updatedSchema, err := h.schemaService.UpdateSchema(c.Request.Context(), name, schema)
	if err != nil {
		h.logger.WithError(err).WithField("schema_name", name).Error("Failed to update schema")
		if err.Error() == "schema not found: "+name {
			c.JSON(http.StatusNotFound, gin.H{"error": "Schema not found"})
		} else {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Failed to update schema",
				"details": err.Error(),
			})
		}
		return
	}

	h.logger.WithFields(logrus.Fields{
		"schema_id":   updatedSchema.ID,
		"schema_name": updatedSchema.Name,
		"version":     updatedSchema.Version,
		"user_id":     userID,
	}).Info("Schema updated via API")

	c.JSON(http.StatusOK, updatedSchema)
}

// DeleteSchema deletes a schema
func (h *SchemaHandler) DeleteSchema(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Schema name is required"})
		return
	}

	// Get user ID from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	err := h.schemaService.DeleteSchema(c.Request.Context(), name)
	if err != nil {
		h.logger.WithError(err).WithField("schema_name", name).Error("Failed to delete schema")
		if err.Error() == "schema not found: "+name {
			c.JSON(http.StatusNotFound, gin.H{"error": "Schema not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Failed to delete schema",
				"details": err.Error(),
			})
		}
		return
	}

	h.logger.WithFields(logrus.Fields{
		"schema_name": name,
		"user_id":     userID,
	}).Info("Schema deleted via API")

	c.JSON(http.StatusNoContent, nil)
}

// ListSchemas retrieves a paginated list of schemas
func (h *SchemaHandler) ListSchemas(c *gin.Context) {
	// Parse pagination parameters
	page := 1
	pageSize := 50

	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if pageSizeStr := c.Query("pageSize"); pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 && ps <= 1000 {
			pageSize = ps
		}
	}

	schemas, total, err := h.schemaService.ListSchemas(c.Request.Context(), page, pageSize)
	if err != nil {
		h.logger.WithError(err).Error("Failed to list schemas")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to list schemas",
			"details": err.Error(),
		})
		return
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	response := ListSchemasResponse{
		Schemas:    schemas,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}

	c.JSON(http.StatusOK, response)
}

// GetSchemaVersions retrieves all versions of a schema
func (h *SchemaHandler) GetSchemaVersions(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Schema name is required"})
		return
	}

	versions, err := h.schemaService.GetSchemaVersions(c.Request.Context(), name)
	if err != nil {
		h.logger.WithError(err).WithField("schema_name", name).Error("Failed to get schema versions")
		if err.Error() == "schema not found: "+name {
			c.JSON(http.StatusNotFound, gin.H{"error": "Schema not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Failed to get schema versions",
				"details": err.Error(),
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"versions": versions,
		"total":    len(versions),
	})
}

// ValidateSchema validates a schema without creating it
func (h *SchemaHandler) ValidateSchema(c *gin.Context) {
	var req CreateSchemaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Warn("Invalid validate schema request")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"details": err.Error(),
		})
		return
	}

	// Create schema object for validation
	schema := &domain.ObjectSchema{
		Name:          req.Name,
		DisplayName:   req.DisplayName,
		Description:   req.Description,
		Fields:        req.Fields,
		Relationships: req.Relationships,
	}

	// Validate the schema (this would require access to validation service)
	// For now, we'll return a simple response indicating the schema structure is valid
	_ = schema // Use the variable to avoid compiler error

	// This would require access to the validation service directly
	// For now, we'll return a simple response
	c.JSON(http.StatusOK, gin.H{
		"valid":   true,
		"message": "Schema validation not implemented yet",
	})
}
