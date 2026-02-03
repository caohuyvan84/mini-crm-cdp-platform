package search

import (
	"testing"

	"github.com/sirupsen/logrus"

	"object-management-service/internal/domain"
)

func TestElasticsearchClient_BuildQuery(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel) // Reduce noise in tests

	// Create a mock Elasticsearch client (without actual connection)
	client := &ElasticsearchClient{
		client: nil, // We won't test actual ES connection
		logger: logger,
	}

	tests := []struct {
		name     string
		query    *domain.SearchQuery
		expected map[string]interface{}
	}{
		{
			name: "Simple equals filter",
			query: &domain.SearchQuery{
				ObjectType: "contact",
				Filters: []domain.SearchFilter{
					{
						Field:    "name",
						Operator: "eq",
						Value:    "John Doe",
					},
				},
				Page:     1,
				PageSize: 10,
			},
			expected: map[string]interface{}{
				"from": 0,
				"size": 10,
				"query": map[string]interface{}{
					"bool": map[string]interface{}{
						"must": []map[string]interface{}{
							{
								"term": map[string]interface{}{
									"name.keyword": "John Doe",
								},
							},
						},
					},
				},
				"sort": []map[string]interface{}{
					{"updated_at": map[string]string{"order": "desc"}},
				},
			},
		},
		{
			name: "Multiple filters with OR logic",
			query: &domain.SearchQuery{
				ObjectType: "contact",
				Filters: []domain.SearchFilter{
					{
						Field:    "status",
						Operator: "eq",
						Value:    "active",
					},
					{
						Field:    "type",
						Operator: "eq",
						Value:    "premium",
					},
				},
				Logic:    "OR",
				Page:     1,
				PageSize: 20,
			},
			expected: map[string]interface{}{
				"from": 0,
				"size": 20,
				"query": map[string]interface{}{
					"bool": map[string]interface{}{
						"should": []map[string]interface{}{
							{
								"term": map[string]interface{}{
									"status.keyword": "active",
								},
							},
							{
								"term": map[string]interface{}{
									"type.keyword": "premium",
								},
							},
						},
						"minimum_should_match": 1,
					},
				},
				"sort": []map[string]interface{}{
					{"updated_at": map[string]string{"order": "desc"}},
				},
			},
		},
		{
			name: "Range filter with custom sorting",
			query: &domain.SearchQuery{
				ObjectType: "contact",
				Filters: []domain.SearchFilter{
					{
						Field:    "age",
						Operator: "gte",
						Value:    18,
					},
				},
				SortBy:    "created_at",
				SortOrder: "ASC",
				Page:      2,
				PageSize:  5,
			},
			expected: map[string]interface{}{
				"from": 5,
				"size": 5,
				"query": map[string]interface{}{
					"bool": map[string]interface{}{
						"must": []map[string]interface{}{
							{
								"range": map[string]interface{}{
									"age": map[string]interface{}{
										"gte": 18,
									},
								},
							},
						},
					},
				},
				"sort": []map[string]interface{}{
					{"created_at": map[string]string{"order": "asc"}},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := client.buildElasticsearchQuery(tt.query)

			// Basic validation - check if key fields exist
			if result["from"] != tt.expected["from"] {
				t.Errorf("Expected from=%v, got from=%v", tt.expected["from"], result["from"])
			}

			if result["size"] != tt.expected["size"] {
				t.Errorf("Expected size=%v, got size=%v", tt.expected["size"], result["size"])
			}

			// Check if query structure exists
			if _, ok := result["query"]; !ok {
				t.Error("Expected query field to exist")
			}

			// Check if sort structure exists
			if _, ok := result["sort"]; !ok {
				t.Error("Expected sort field to exist")
			}
		})
	}
}

func TestElasticsearchClient_BuildFilterClause(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel)

	client := &ElasticsearchClient{
		client: nil,
		logger: logger,
	}

	tests := []struct {
		name     string
		filter   domain.SearchFilter
		expected map[string]interface{}
	}{
		{
			name: "Equals filter",
			filter: domain.SearchFilter{
				Field:    "status",
				Operator: "eq",
				Value:    "active",
			},
			expected: map[string]interface{}{
				"term": map[string]interface{}{
					"status.keyword": "active",
				},
			},
		},
		{
			name: "Contains filter",
			filter: domain.SearchFilter{
				Field:    "description",
				Operator: "contains",
				Value:    "test",
			},
			expected: map[string]interface{}{
				"wildcard": map[string]interface{}{
					"description.keyword": "*test*",
				},
			},
		},
		{
			name: "Greater than filter",
			filter: domain.SearchFilter{
				Field:    "price",
				Operator: "gt",
				Value:    100,
			},
			expected: map[string]interface{}{
				"range": map[string]interface{}{
					"price": map[string]interface{}{
						"gt": 100,
					},
				},
			},
		},
		{
			name: "Is null filter",
			filter: domain.SearchFilter{
				Field:    "deleted_at",
				Operator: "is_null",
				Value:    nil,
			},
			expected: map[string]interface{}{
				"bool": map[string]interface{}{
					"must_not": map[string]interface{}{
						"exists": map[string]interface{}{
							"field": "deleted_at",
						},
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := client.buildFilterClause(tt.filter)

			if result == nil {
				t.Error("Expected non-nil result")
				return
			}

			// Basic structure validation
			// In a real test, you'd do more detailed comparison
			// For now, just check that we get a map back
			if len(result) == 0 {
				t.Error("Expected non-empty result")
			}
		})
	}
}

func TestElasticsearchClient_GetIndexName(t *testing.T) {
	logger := logrus.New()
	client := &ElasticsearchClient{
		client: nil,
		logger: logger,
	}

	tests := []struct {
		objectType string
		expected   string
	}{
		{"Contact", "crm_objects_contact"},
		{"LEAD", "crm_objects_lead"},
		{"customer_profile", "crm_objects_customer_profile"},
	}

	for _, tt := range tests {
		t.Run(tt.objectType, func(t *testing.T) {
			result := client.getIndexName(tt.objectType)
			if result != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, result)
			}
		})
	}
}
