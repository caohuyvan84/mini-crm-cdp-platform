package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"object-management-service/internal/domain"
)

// RelationshipHandler handles HTTP requests for object relationships
type RelationshipHandler struct {
	relationshipService domain.RelationshipService
	logger              *logrus.Logger
}

// NewRelationshipHandler creates a new relationship handler
func NewRelationshipHandler(relationshipService domain.RelationshipService, logger *logrus.Logger) *RelationshipHandler {
	return &RelationshipHandler{
		relationshipService: relationshipService,
		logger:              logger,
	}
}

// CreateRelationshipRequest represents the request body for creating a relationship
type CreateRelationshipRequest struct {
	FromInstanceID   string `json:"fromInstanceId" binding:"required"`
	ToInstanceID     string `json:"toInstanceId" binding:"required"`
	RelationshipType string `json:"relationshipType" binding:"required"`
	RelationshipName string `json:"relationshipName" binding:"required"`
}

// BatchCreateRelationshipsRequest represents the request body for batch creating relationships
type BatchCreateRelationshipsRequest struct {
	Relationships []CreateRelationshipRequest `json:"relationships" binding:"required,min=1"`
}

// CreateRelationship creates a new relationship between object instances
func (h *RelationshipHandler) CreateRelationship(c *gin.Context) {
	var req CreateRelationshipRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Warn("Invalid create relationship request")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"details": err.Error(),
		})
		return
	}

	// Parse UUIDs
	fromInstanceID, err := uuid.Parse(req.FromInstanceID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid fromInstanceId format"})
		return
	}

	toInstanceID, err := uuid.Parse(req.ToInstanceID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid toInstanceId format"})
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

	// Create relationship
	relationship, err := h.relationshipService.CreateRelationship(
		c.Request.Context(),
		fromInstanceID,
		toInstanceID,
		req.RelationshipType,
		req.RelationshipName,
		createdBy,
	)
	if err != nil {
		h.logger.WithError(err).WithFields(logrus.Fields{
			"from_instance_id":  req.FromInstanceID,
			"to_instance_id":    req.ToInstanceID,
			"relationship_type": req.RelationshipType,
			"user_id":           userID,
		}).Error("Failed to create relationship")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to create relationship",
			"details": err.Error(),
		})
		return
	}

	h.logger.WithFields(logrus.Fields{
		"relationship_id":   relationship.ID,
		"from_instance_id":  fromInstanceID,
		"to_instance_id":    toInstanceID,
		"relationship_type": req.RelationshipType,
		"user_id":           userID,
	}).Info("Relationship created via API")

	c.JSON(http.StatusCreated, relationship)
}

// GetInstanceRelationships retrieves all relationships for an instance
func (h *RelationshipHandler) GetInstanceRelationships(c *gin.Context) {
	instanceIDStr := c.Param("instanceId")
	if instanceIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Instance ID is required"})
		return
	}

	instanceID, err := uuid.Parse(instanceIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid instance ID format"})
		return
	}

	relationships, err := h.relationshipService.GetInstanceRelationships(c.Request.Context(), instanceID)
	if err != nil {
		h.logger.WithError(err).WithField("instance_id", instanceID).Error("Failed to get instance relationships")
		if err.Error() == fmt.Sprintf("instance not found: %s", instanceID) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Instance not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Failed to get instance relationships",
				"details": err.Error(),
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"relationships": relationships,
		"count":         len(relationships),
	})
}

// GetRelationshipsByType retrieves relationships of a specific type for an instance
func (h *RelationshipHandler) GetRelationshipsByType(c *gin.Context) {
	instanceIDStr := c.Param("instanceId")
	if instanceIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Instance ID is required"})
		return
	}

	relationshipType := c.Param("type")
	if relationshipType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Relationship type is required"})
		return
	}

	instanceID, err := uuid.Parse(instanceIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid instance ID format"})
		return
	}

	relationships, err := h.relationshipService.GetRelationshipsByType(c.Request.Context(), instanceID, relationshipType)
	if err != nil {
		h.logger.WithError(err).WithFields(logrus.Fields{
			"instance_id":       instanceID,
			"relationship_type": relationshipType,
		}).Error("Failed to get relationships by type")
		if err.Error() == fmt.Sprintf("instance not found: %s", instanceID) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Instance not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Failed to get relationships by type",
				"details": err.Error(),
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"relationships": relationships,
		"count":         len(relationships),
		"type":          relationshipType,
	})
}

// DeleteRelationship deletes a relationship
func (h *RelationshipHandler) DeleteRelationship(c *gin.Context) {
	relationshipIDStr := c.Param("relationshipId")
	if relationshipIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Relationship ID is required"})
		return
	}

	relationshipID, err := uuid.Parse(relationshipIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid relationship ID format"})
		return
	}

	// Get user ID from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	err = h.relationshipService.DeleteRelationship(c.Request.Context(), relationshipID)
	if err != nil {
		h.logger.WithError(err).WithFields(logrus.Fields{
			"relationship_id": relationshipID,
			"user_id":         userID,
		}).Error("Failed to delete relationship")
		if err.Error() == fmt.Sprintf("relationship not found: %s", relationshipID) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Relationship not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Failed to delete relationship",
				"details": err.Error(),
			})
		}
		return
	}

	h.logger.WithFields(logrus.Fields{
		"relationship_id": relationshipID,
		"user_id":         userID,
	}).Info("Relationship deleted via API")

	c.JSON(http.StatusNoContent, nil)
}

// CheckDependencies checks for dependent instances before deletion
func (h *RelationshipHandler) CheckDependencies(c *gin.Context) {
	instanceIDStr := c.Param("instanceId")
	if instanceIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Instance ID is required"})
		return
	}

	instanceID, err := uuid.Parse(instanceIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid instance ID format"})
		return
	}

	dependencies, err := h.relationshipService.CheckDependencies(c.Request.Context(), instanceID)
	if err != nil {
		h.logger.WithError(err).WithField("instance_id", instanceID).Error("Failed to check dependencies")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to check dependencies",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"dependencies":    dependencies,
		"count":           len(dependencies),
		"hasDependencies": len(dependencies) > 0,
	})
}

// BatchCreateRelationships creates multiple relationships in a batch
func (h *RelationshipHandler) BatchCreateRelationships(c *gin.Context) {
	var req BatchCreateRelationshipsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Warn("Invalid batch create relationships request")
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

	// Convert request to domain objects
	var relationships []*domain.RelationshipInstance
	for i, relReq := range req.Relationships {
		fromInstanceID, err := uuid.Parse(relReq.FromInstanceID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   fmt.Sprintf("Invalid fromInstanceId format at index %d", i),
				"details": err.Error(),
			})
			return
		}

		toInstanceID, err := uuid.Parse(relReq.ToInstanceID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   fmt.Sprintf("Invalid toInstanceId format at index %d", i),
				"details": err.Error(),
			})
			return
		}

		relationship := &domain.RelationshipInstance{
			FromInstanceID:   fromInstanceID,
			ToInstanceID:     toInstanceID,
			RelationshipType: relReq.RelationshipType,
			RelationshipName: relReq.RelationshipName,
			CreatedBy:        createdBy,
		}

		relationships = append(relationships, relationship)
	}

	// Create relationships in batch
	err = h.relationshipService.CreateRelationshipsBatch(c.Request.Context(), relationships)
	if err != nil {
		h.logger.WithError(err).WithFields(logrus.Fields{
			"count":   len(relationships),
			"user_id": userID,
		}).Error("Failed to batch create relationships")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to batch create relationships",
			"details": err.Error(),
		})
		return
	}

	h.logger.WithFields(logrus.Fields{
		"count":   len(relationships),
		"user_id": userID,
	}).Info("Batch relationships created via API")

	c.JSON(http.StatusCreated, gin.H{
		"relationships": relationships,
		"count":         len(relationships),
	})
}

// ValidateRelationship validates a relationship without creating it
func (h *RelationshipHandler) ValidateRelationship(c *gin.Context) {
	var req CreateRelationshipRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Warn("Invalid validate relationship request")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"details": err.Error(),
		})
		return
	}

	// Parse UUIDs
	fromInstanceID, err := uuid.Parse(req.FromInstanceID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid fromInstanceId format"})
		return
	}

	toInstanceID, err := uuid.Parse(req.ToInstanceID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid toInstanceId format"})
		return
	}

	// Validate relationship
	err = h.relationshipService.ValidateRelationship(c.Request.Context(), fromInstanceID, toInstanceID, req.RelationshipType)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"valid":   false,
			"error":   "Relationship validation failed",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"valid":   true,
		"message": "Relationship is valid",
	})
}
