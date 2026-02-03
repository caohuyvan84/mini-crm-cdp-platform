package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"object-management-service/internal/domain"
)

// InstanceHandler handles HTTP requests for object instances
type InstanceHandler struct {
	instanceService domain.ObjectInstanceService
	logger          *logrus.Logger
}

// NewInstanceHandler creates a new instance handler
func NewInstanceHandler(instanceService domain.ObjectInstanceService, logger *logrus.Logger) *InstanceHandler {
	return &InstanceHandler{
		instanceService: instanceService,
		logger:          logger,
	}
}

// CreateInstanceRequest represents the request body for creating an instance
type CreateInstanceRequest struct {
	Data map[string]interface{} `json:"data" binding:"required"`
}

// UpdateInstanceRequest represents the request body for updating an instance
type UpdateInstanceRequest struct {
	Data map[string]interface{} `json:"data" binding:"required"`
}

// BatchCreateRequest represents the request body for batch creating instances
type BatchCreateRequest struct {
	Instances []map[string]interface{} `json:"instances" binding:"required,min=1"`
}

// BatchUpdateRequest represents the request body for batch updating instances
type BatchUpdateRequest struct {
	Updates []struct {
		ID   string                 `json:"id" binding:"required"`
		Data map[string]interface{} `json:"data" binding:"required"`
	} `json:"updates" binding:"required,min=1"`
}

// BatchDeleteRequest represents the request body for batch deleting instances
type BatchDeleteRequest struct {
	IDs []string `json:"ids" binding:"required,min=1"`
}

// ListInstancesResponse represents the response for listing instances
type ListInstancesResponse struct {
	Instances  []*domain.ObjectInstance `json:"instances"`
	Total      int64                    `json:"total"`
	Page       int                      `json:"page"`
	PageSize   int                      `json:"pageSize"`
	TotalPages int                      `json:"totalPages"`
}

// CreateInstance creates a new object instance
func (h *InstanceHandler) CreateInstance(c *gin.Context) {
	objectType := c.Param("objectType")
	if objectType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Object type is required"})
		return
	}

	var req CreateInstanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Warn("Invalid create instance request")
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

	// Create instance
	instance, err := h.instanceService.CreateInstance(c.Request.Context(), objectType, req.Data, createdBy)
	if err != nil {
		h.logger.WithError(err).WithFields(logrus.Fields{
			"object_type": objectType,
			"user_id":     userID,
		}).Error("Failed to create instance")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to create instance",
			"details": err.Error(),
		})
		return
	}

	h.logger.WithFields(logrus.Fields{
		"instance_id": instance.ID,
		"object_type": objectType,
		"user_id":     userID,
	}).Info("Instance created via API")

	c.JSON(http.StatusCreated, instance)
}

// GetInstance retrieves an instance by ID
func (h *InstanceHandler) GetInstance(c *gin.Context) {
	idStr := c.Param("id")
	if idStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Instance ID is required"})
		return
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid instance ID format"})
		return
	}

	instance, err := h.instanceService.GetInstance(c.Request.Context(), id)
	if err != nil {
		h.logger.WithError(err).WithField("instance_id", id).Error("Failed to get instance")
		if err.Error() == "instance not found: "+id.String() {
			c.JSON(http.StatusNotFound, gin.H{"error": "Instance not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Failed to get instance",
				"details": err.Error(),
			})
		}
		return
	}

	c.JSON(http.StatusOK, instance)
}

// UpdateInstance updates an existing instance
func (h *InstanceHandler) UpdateInstance(c *gin.Context) {
	idStr := c.Param("id")
	if idStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Instance ID is required"})
		return
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid instance ID format"})
		return
	}

	var req UpdateInstanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Warn("Invalid update instance request")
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

	// Update instance
	instance, err := h.instanceService.UpdateInstance(c.Request.Context(), id, req.Data, updatedBy)
	if err != nil {
		h.logger.WithError(err).WithFields(logrus.Fields{
			"instance_id": id,
			"user_id":     userID,
		}).Error("Failed to update instance")
		if err.Error() == "instance not found: "+id.String() {
			c.JSON(http.StatusNotFound, gin.H{"error": "Instance not found"})
		} else {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Failed to update instance",
				"details": err.Error(),
			})
		}
		return
	}

	h.logger.WithFields(logrus.Fields{
		"instance_id": id,
		"user_id":     userID,
	}).Info("Instance updated via API")

	c.JSON(http.StatusOK, instance)
}

// DeleteInstance deletes an instance
func (h *InstanceHandler) DeleteInstance(c *gin.Context) {
	idStr := c.Param("id")
	if idStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Instance ID is required"})
		return
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid instance ID format"})
		return
	}

	// Get user ID from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	err = h.instanceService.DeleteInstance(c.Request.Context(), id)
	if err != nil {
		h.logger.WithError(err).WithFields(logrus.Fields{
			"instance_id": id,
			"user_id":     userID,
		}).Error("Failed to delete instance")
		if err.Error() == "instance not found: "+id.String() {
			c.JSON(http.StatusNotFound, gin.H{"error": "Instance not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Failed to delete instance",
				"details": err.Error(),
			})
		}
		return
	}

	h.logger.WithFields(logrus.Fields{
		"instance_id": id,
		"user_id":     userID,
	}).Info("Instance deleted via API")

	c.JSON(http.StatusNoContent, nil)
}

// ListInstances retrieves a paginated list of instances
func (h *InstanceHandler) ListInstances(c *gin.Context) {
	objectType := c.Param("objectType")
	if objectType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Object type is required"})
		return
	}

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

	instances, total, err := h.instanceService.ListInstances(c.Request.Context(), objectType, page, pageSize)
	if err != nil {
		h.logger.WithError(err).WithField("object_type", objectType).Error("Failed to list instances")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to list instances",
			"details": err.Error(),
		})
		return
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	response := ListInstancesResponse{
		Instances:  instances,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}

	c.JSON(http.StatusOK, response)
}

// FullTextSearchRequest represents the request body for full-text search
type FullTextSearchRequest struct {
	SearchText string `json:"searchText" binding:"required"`
	Page       int    `json:"page,omitempty"`
	PageSize   int    `json:"pageSize,omitempty"`
}

// SearchInstances performs a search query on instances
func (h *InstanceHandler) SearchInstances(c *gin.Context) {
	objectType := c.Param("objectType")
	if objectType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Object type is required"})
		return
	}

	var query domain.SearchQuery
	if err := c.ShouldBindJSON(&query); err != nil {
		h.logger.WithError(err).Warn("Invalid search request")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid search request",
			"details": err.Error(),
		})
		return
	}

	// Set object type from URL parameter
	query.ObjectType = objectType

	// Set default pagination if not provided
	if query.Page == 0 {
		query.Page = 1
	}
	if query.PageSize == 0 {
		query.PageSize = 50
	}

	result, err := h.instanceService.SearchInstances(c.Request.Context(), &query)
	if err != nil {
		h.logger.WithError(err).WithField("object_type", objectType).Error("Failed to search instances")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to search instances",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// FullTextSearch performs full-text search on instances
func (h *InstanceHandler) FullTextSearch(c *gin.Context) {
	objectType := c.Param("objectType")
	if objectType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Object type is required"})
		return
	}

	var req FullTextSearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Warn("Invalid full-text search request")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid search request",
			"details": err.Error(),
		})
		return
	}

	// Set default pagination if not provided
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 50
	}

	result, err := h.instanceService.FullTextSearch(c.Request.Context(), objectType, req.SearchText, req.Page, req.PageSize)
	if err != nil {
		h.logger.WithError(err).WithFields(logrus.Fields{
			"object_type": objectType,
			"search_text": req.SearchText,
		}).Error("Failed to perform full-text search")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to perform full-text search",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// BatchCreateInstances creates multiple instances in a batch
func (h *InstanceHandler) BatchCreateInstances(c *gin.Context) {
	objectType := c.Param("objectType")
	if objectType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Object type is required"})
		return
	}

	var req BatchCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Warn("Invalid batch create request")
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

	createdBy, err := uuid.Parse(userID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Create instances in batch
	instances, err := h.instanceService.CreateInstancesBatch(c.Request.Context(), objectType, req.Instances, createdBy)
	if err != nil {
		h.logger.WithError(err).WithFields(logrus.Fields{
			"object_type": objectType,
			"count":       len(req.Instances),
			"user_id":     userID,
		}).Error("Failed to batch create instances")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to batch create instances",
			"details": err.Error(),
		})
		return
	}

	h.logger.WithFields(logrus.Fields{
		"object_type": objectType,
		"count":       len(instances),
		"user_id":     userID,
	}).Info("Batch instances created via API")

	c.JSON(http.StatusCreated, gin.H{
		"instances": instances,
		"count":     len(instances),
	})
}

// BatchUpdateInstances updates multiple instances in a batch
func (h *InstanceHandler) BatchUpdateInstances(c *gin.Context) {
	var req BatchUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Warn("Invalid batch update request")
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

	// Convert string IDs to UUIDs
	var updates []struct {
		ID   uuid.UUID
		Data map[string]interface{}
	}

	for i, update := range req.Updates {
		id, err := uuid.Parse(update.ID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   fmt.Sprintf("Invalid ID format at index %d", i),
				"details": err.Error(),
			})
			return
		}
		updates = append(updates, struct {
			ID   uuid.UUID
			Data map[string]interface{}
		}{
			ID:   id,
			Data: update.Data,
		})
	}

	// Update instances in batch
	instances, err := h.instanceService.UpdateInstancesBatch(c.Request.Context(), updates, updatedBy)
	if err != nil {
		h.logger.WithError(err).WithFields(logrus.Fields{
			"count":   len(updates),
			"user_id": userID,
		}).Error("Failed to batch update instances")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to batch update instances",
			"details": err.Error(),
		})
		return
	}

	h.logger.WithFields(logrus.Fields{
		"count":   len(instances),
		"user_id": userID,
	}).Info("Batch instances updated via API")

	c.JSON(http.StatusOK, gin.H{
		"instances": instances,
		"count":     len(instances),
	})
}

// BatchDeleteInstances deletes multiple instances in a batch
func (h *InstanceHandler) BatchDeleteInstances(c *gin.Context) {
	var req BatchDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Warn("Invalid batch delete request")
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

	// Convert string IDs to UUIDs
	var ids []uuid.UUID
	for i, idStr := range req.IDs {
		id, err := uuid.Parse(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   fmt.Sprintf("Invalid ID format at index %d", i),
				"details": err.Error(),
			})
			return
		}
		ids = append(ids, id)
	}

	// Delete instances in batch
	err := h.instanceService.DeleteInstancesBatch(c.Request.Context(), ids)
	if err != nil {
		h.logger.WithError(err).WithFields(logrus.Fields{
			"count":   len(ids),
			"user_id": userID,
		}).Error("Failed to batch delete instances")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to batch delete instances",
			"details": err.Error(),
		})
		return
	}

	h.logger.WithFields(logrus.Fields{
		"count":   len(ids),
		"user_id": userID,
	}).Info("Batch instances deleted via API")

	c.JSON(http.StatusNoContent, nil)
}
