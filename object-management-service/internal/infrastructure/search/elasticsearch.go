package search

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"object-management-service/internal/domain"
)

// ElasticsearchClient wraps the Elasticsearch client with domain-specific methods
type ElasticsearchClient struct {
	client *elasticsearch.Client
	logger *logrus.Logger
}

// NewElasticsearchClient creates a new Elasticsearch client
func NewElasticsearchClient(addresses []string, logger *logrus.Logger) (*ElasticsearchClient, error) {
	cfg := elasticsearch.Config{
		Addresses: addresses,
	}

	client, err := elasticsearch.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create Elasticsearch client: %w", err)
	}

	// Test connection
	res, err := client.Info()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Elasticsearch: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("Elasticsearch connection error: %s", res.String())
	}

	logger.WithField("addresses", addresses).Info("Elasticsearch connection established")

	return &ElasticsearchClient{
		client: client,
		logger: logger,
	}, nil
}

// SearchService implementation methods

// IndexInstance indexes an object instance for search
func (es *ElasticsearchClient) IndexInstance(ctx context.Context, instance *domain.ObjectInstance) error {
	indexName := es.getIndexName(instance.ObjectType)

	// Prepare document for indexing
	doc := map[string]interface{}{
		"id":          instance.ID.String(),
		"object_type": instance.ObjectType,
		"created_at":  instance.CreatedAt,
		"updated_at":  instance.UpdatedAt,
		"created_by":  instance.CreatedBy.String(),
		"updated_by":  instance.UpdatedBy.String(),
	}

	// Add all data fields to the document
	for key, value := range instance.Data {
		doc[key] = value
	}

	// Convert to JSON
	docJSON, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("failed to marshal document: %w", err)
	}

	// Index the document
	req := esapi.IndexRequest{
		Index:      indexName,
		DocumentID: instance.ID.String(),
		Body:       bytes.NewReader(docJSON),
		Refresh:    "true",
	}

	res, err := req.Do(ctx, es.client)
	if err != nil {
		return fmt.Errorf("failed to index document: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("Elasticsearch indexing error: %s", res.String())
	}

	es.logger.WithFields(logrus.Fields{
		"instance_id": instance.ID,
		"object_type": instance.ObjectType,
		"index":       indexName,
	}).Debug("Instance indexed successfully")

	return nil
}

// DeleteInstance removes an instance from the search index
func (es *ElasticsearchClient) DeleteInstance(ctx context.Context, objectType string, instanceID string) error {
	indexName := es.getIndexName(objectType)

	req := esapi.DeleteRequest{
		Index:      indexName,
		DocumentID: instanceID,
		Refresh:    "true",
	}

	res, err := req.Do(ctx, es.client)
	if err != nil {
		return fmt.Errorf("failed to delete document: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() && res.StatusCode != 404 {
		return fmt.Errorf("Elasticsearch delete error: %s", res.String())
	}

	es.logger.WithFields(logrus.Fields{
		"instance_id": instanceID,
		"object_type": objectType,
		"index":       indexName,
	}).Debug("Instance deleted from index successfully")

	return nil
}

// SearchInstances performs advanced search on object instances
func (es *ElasticsearchClient) SearchInstances(ctx context.Context, query *domain.SearchQuery) (*domain.SearchResult, error) {
	indexName := es.getIndexName(query.ObjectType)

	// Build Elasticsearch query
	esQuery := es.buildElasticsearchQuery(query)

	// Convert to JSON
	queryJSON, err := json.Marshal(esQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal query: %w", err)
	}

	// Execute search
	req := esapi.SearchRequest{
		Index: []string{indexName},
		Body:  bytes.NewReader(queryJSON),
	}

	res, err := req.Do(ctx, es.client)
	if err != nil {
		return nil, fmt.Errorf("failed to execute search: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("Elasticsearch search error: %s", res.String())
	}

	// Parse response
	var searchResponse ElasticsearchResponse
	if err := json.NewDecoder(res.Body).Decode(&searchResponse); err != nil {
		return nil, fmt.Errorf("failed to decode search response: %w", err)
	}

	// Convert to domain objects
	result := es.convertSearchResponse(&searchResponse, query)

	return result, nil
}

// FullTextSearch performs full-text search across all fields
func (es *ElasticsearchClient) FullTextSearch(ctx context.Context, objectType, searchText string, page, pageSize int) (*domain.SearchResult, error) {
	indexName := es.getIndexName(objectType)

	// Build full-text search query
	esQuery := map[string]interface{}{
		"query": map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  searchText,
				"fields": []string{"*"},
				"type":   "best_fields",
			},
		},
		"from": (page - 1) * pageSize,
		"size": pageSize,
		"sort": []map[string]interface{}{
			{"_score": map[string]string{"order": "desc"}},
			{"updated_at": map[string]string{"order": "desc"}},
		},
	}

	// Convert to JSON
	queryJSON, err := json.Marshal(esQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal query: %w", err)
	}

	// Execute search
	req := esapi.SearchRequest{
		Index: []string{indexName},
		Body:  bytes.NewReader(queryJSON),
	}

	res, err := req.Do(ctx, es.client)
	if err != nil {
		return nil, fmt.Errorf("failed to execute full-text search: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("Elasticsearch full-text search error: %s", res.String())
	}

	// Parse response
	var searchResponse ElasticsearchResponse
	if err := json.NewDecoder(res.Body).Decode(&searchResponse); err != nil {
		return nil, fmt.Errorf("failed to decode search response: %w", err)
	}

	// Convert to domain objects
	query := &domain.SearchQuery{
		ObjectType: objectType,
		Page:       page,
		PageSize:   pageSize,
	}
	result := es.convertSearchResponse(&searchResponse, query)

	return result, nil
}

// Schema and index management methods

// CreateIndex creates an index for an object type with proper mapping
func (es *ElasticsearchClient) CreateIndex(ctx context.Context, objectType string, schema *domain.ObjectSchema) error {
	indexName := es.getIndexName(objectType)

	// Build index mapping based on schema
	mapping := es.buildIndexMapping(schema)

	// Convert to JSON
	mappingJSON, err := json.Marshal(mapping)
	if err != nil {
		return fmt.Errorf("failed to marshal mapping: %w", err)
	}

	// Create index
	req := esapi.IndicesCreateRequest{
		Index: indexName,
		Body:  bytes.NewReader(mappingJSON),
	}

	res, err := req.Do(ctx, es.client)
	if err != nil {
		return fmt.Errorf("failed to create index: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() && res.StatusCode != 400 { // 400 means index already exists
		return fmt.Errorf("Elasticsearch index creation error: %s", res.String())
	}

	es.logger.WithFields(logrus.Fields{
		"object_type": objectType,
		"index":       indexName,
	}).Info("Index created successfully")

	return nil
}

// DeleteIndex deletes an index for an object type
func (es *ElasticsearchClient) DeleteIndex(ctx context.Context, objectType string) error {
	indexName := es.getIndexName(objectType)

	req := esapi.IndicesDeleteRequest{
		Index: []string{indexName},
	}

	res, err := req.Do(ctx, es.client)
	if err != nil {
		return fmt.Errorf("failed to delete index: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() && res.StatusCode != 404 { // 404 means index doesn't exist
		return fmt.Errorf("Elasticsearch index deletion error: %s", res.String())
	}

	es.logger.WithFields(logrus.Fields{
		"object_type": objectType,
		"index":       indexName,
	}).Info("Index deleted successfully")

	return nil
}

// Helper methods

func (es *ElasticsearchClient) getIndexName(objectType string) string {
	return fmt.Sprintf("crm_objects_%s", strings.ToLower(objectType))
}

func (es *ElasticsearchClient) buildElasticsearchQuery(query *domain.SearchQuery) map[string]interface{} {
	esQuery := map[string]interface{}{
		"from": (query.Page - 1) * query.PageSize,
		"size": query.PageSize,
	}

	// Build query clause
	if len(query.Filters) > 0 {
		boolQuery := map[string]interface{}{
			"bool": map[string]interface{}{},
		}

		var clauses []map[string]interface{}
		for _, filter := range query.Filters {
			clause := es.buildFilterClause(filter)
			if clause != nil {
				clauses = append(clauses, clause)
			}
		}

		if len(clauses) > 0 {
			if query.Logic == "OR" {
				boolQuery["bool"].(map[string]interface{})["should"] = clauses
				boolQuery["bool"].(map[string]interface{})["minimum_should_match"] = 1
			} else {
				boolQuery["bool"].(map[string]interface{})["must"] = clauses
			}
		}

		esQuery["query"] = boolQuery
	} else {
		esQuery["query"] = map[string]interface{}{
			"match_all": map[string]interface{}{},
		}
	}

	// Build sort clause
	if query.SortBy != "" {
		order := "asc"
		if query.SortOrder == "DESC" {
			order = "desc"
		}
		esQuery["sort"] = []map[string]interface{}{
			{query.SortBy: map[string]string{"order": order}},
		}
	} else {
		esQuery["sort"] = []map[string]interface{}{
			{"updated_at": map[string]string{"order": "desc"}},
		}
	}

	return esQuery
}

func (es *ElasticsearchClient) buildFilterClause(filter domain.SearchFilter) map[string]interface{} {
	switch filter.Operator {
	case "eq", "equals":
		return map[string]interface{}{
			"term": map[string]interface{}{
				filter.Field + ".keyword": filter.Value,
			},
		}
	case "ne", "not_equals":
		return map[string]interface{}{
			"bool": map[string]interface{}{
				"must_not": map[string]interface{}{
					"term": map[string]interface{}{
						filter.Field + ".keyword": filter.Value,
					},
				},
			},
		}
	case "contains":
		return map[string]interface{}{
			"wildcard": map[string]interface{}{
				filter.Field + ".keyword": fmt.Sprintf("*%v*", filter.Value),
			},
		}
	case "starts_with":
		return map[string]interface{}{
			"prefix": map[string]interface{}{
				filter.Field + ".keyword": filter.Value,
			},
		}
	case "ends_with":
		return map[string]interface{}{
			"wildcard": map[string]interface{}{
				filter.Field + ".keyword": fmt.Sprintf("*%v", filter.Value),
			},
		}
	case "gt", "greater_than":
		return map[string]interface{}{
			"range": map[string]interface{}{
				filter.Field: map[string]interface{}{
					"gt": filter.Value,
				},
			},
		}
	case "gte", "greater_than_equals":
		return map[string]interface{}{
			"range": map[string]interface{}{
				filter.Field: map[string]interface{}{
					"gte": filter.Value,
				},
			},
		}
	case "lt", "less_than":
		return map[string]interface{}{
			"range": map[string]interface{}{
				filter.Field: map[string]interface{}{
					"lt": filter.Value,
				},
			},
		}
	case "lte", "less_than_equals":
		return map[string]interface{}{
			"range": map[string]interface{}{
				filter.Field: map[string]interface{}{
					"lte": filter.Value,
				},
			},
		}
	case "is_null":
		return map[string]interface{}{
			"bool": map[string]interface{}{
				"must_not": map[string]interface{}{
					"exists": map[string]interface{}{
						"field": filter.Field,
					},
				},
			},
		}
	case "is_not_null":
		return map[string]interface{}{
			"exists": map[string]interface{}{
				"field": filter.Field,
			},
		}
	default:
		return nil
	}
}

func (es *ElasticsearchClient) buildIndexMapping(schema *domain.ObjectSchema) map[string]interface{} {
	properties := map[string]interface{}{
		"id":          map[string]interface{}{"type": "keyword"},
		"object_type": map[string]interface{}{"type": "keyword"},
		"created_at":  map[string]interface{}{"type": "date"},
		"updated_at":  map[string]interface{}{"type": "date"},
		"created_by":  map[string]interface{}{"type": "keyword"},
		"updated_by":  map[string]interface{}{"type": "keyword"},
	}

	// Add field mappings based on schema
	for _, field := range schema.Fields {
		fieldMapping := es.getFieldMapping(field.Type)
		properties[field.Name] = fieldMapping
	}

	return map[string]interface{}{
		"mappings": map[string]interface{}{
			"properties": properties,
		},
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
	}
}

func (es *ElasticsearchClient) getFieldMapping(fieldType domain.FieldType) map[string]interface{} {
	switch fieldType {
	case domain.FieldTypeText:
		return map[string]interface{}{
			"type": "text",
			"fields": map[string]interface{}{
				"keyword": map[string]interface{}{
					"type":         "keyword",
					"ignore_above": 256,
				},
			},
		}
	case domain.FieldTypeNumber:
		return map[string]interface{}{
			"type": "double",
		}
	case domain.FieldTypeDate, domain.FieldTypeDateTime:
		return map[string]interface{}{
			"type": "date",
		}
	case domain.FieldTypeBoolean:
		return map[string]interface{}{
			"type": "boolean",
		}
	case domain.FieldTypeDropdown:
		return map[string]interface{}{
			"type": "keyword",
		}
	default:
		return map[string]interface{}{
			"type": "text",
			"fields": map[string]interface{}{
				"keyword": map[string]interface{}{
					"type":         "keyword",
					"ignore_above": 256,
				},
			},
		}
	}
}

func (es *ElasticsearchClient) convertSearchResponse(response *ElasticsearchResponse, query *domain.SearchQuery) *domain.SearchResult {
	var instances []domain.ObjectInstance

	for _, hit := range response.Hits.Hits {
		var instance domain.ObjectInstance

		// Extract system fields
		if id, ok := hit.Source["id"].(string); ok {
			if parsedID, err := uuid.Parse(id); err == nil {
				instance.ID = parsedID
			}
		}
		if objectType, ok := hit.Source["object_type"].(string); ok {
			instance.ObjectType = objectType
		}
		if createdBy, ok := hit.Source["created_by"].(string); ok {
			if parsedID, err := uuid.Parse(createdBy); err == nil {
				instance.CreatedBy = parsedID
			}
		}
		if updatedBy, ok := hit.Source["updated_by"].(string); ok {
			if parsedID, err := uuid.Parse(updatedBy); err == nil {
				instance.UpdatedBy = parsedID
			}
		}

		// Extract data fields
		instance.Data = make(map[string]interface{})
		for key, value := range hit.Source {
			if key != "id" && key != "object_type" && key != "created_at" && key != "updated_at" && key != "created_by" && key != "updated_by" {
				instance.Data[key] = value
			}
		}

		instances = append(instances, instance)
	}

	totalPages := int((response.Hits.Total.Value + int64(query.PageSize) - 1) / int64(query.PageSize))

	return &domain.SearchResult{
		Instances:  instances,
		Total:      response.Hits.Total.Value,
		Page:       query.Page,
		PageSize:   query.PageSize,
		TotalPages: totalPages,
	}
}

// ElasticsearchResponse represents the response from Elasticsearch
type ElasticsearchResponse struct {
	Hits struct {
		Total struct {
			Value int64 `json:"value"`
		} `json:"total"`
		Hits []struct {
			Source map[string]interface{} `json:"_source"`
		} `json:"hits"`
	} `json:"hits"`
}
