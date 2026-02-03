# Advanced Search and Filtering Implementation

This document describes the advanced search and filtering functionality implemented for the Object Management Service as part of task 4.9.

## Overview

The advanced search functionality provides:

1. **Elasticsearch Integration** - High-performance search with complex filtering
2. **Full-Text Search** - Search across all fields of object instances
3. **Advanced Filtering** - Complex filters with AND/OR logic
4. **Sorting and Pagination** - Efficient handling of large datasets
5. **Fallback Support** - PostgreSQL-based search when Elasticsearch is unavailable

## Architecture

### Components

1. **ElasticsearchClient** (`internal/infrastructure/search/elasticsearch.go`)
   - Handles Elasticsearch connections and operations
   - Implements the SearchService interface
   - Provides index management and document operations

2. **InstanceRepository** (`internal/repository/instance_repository.go`)
   - Enhanced with Elasticsearch integration
   - Automatic indexing on create/update/delete operations
   - Fallback to PostgreSQL when Elasticsearch is unavailable

3. **InstanceService** (`internal/service/instance_service.go`)
   - Business logic for search operations
   - Validation and error handling
   - New FullTextSearch method

4. **InstanceHandler** (`internal/handlers/instance_handler.go`)
   - New full-text search endpoint
   - Enhanced search endpoint with advanced filtering

## API Endpoints

### 1. Advanced Search
```
POST /v1/objects/{objectType}/instances/search
```

**Request Body:**
```json
{
  "filters": [
    {
      "field": "status",
      "operator": "eq",
      "value": "active"
    },
    {
      "field": "age",
      "operator": "gte",
      "value": 18
    }
  ],
  "logic": "AND",
  "sortBy": "created_at",
  "sortOrder": "DESC",
  "page": 1,
  "pageSize": 50
}
```

**Supported Operators:**
- `eq`, `equals` - Exact match
- `ne`, `not_equals` - Not equal
- `contains` - Contains substring
- `starts_with` - Starts with
- `ends_with` - Ends with
- `gt`, `greater_than` - Greater than
- `gte`, `greater_than_equals` - Greater than or equal
- `lt`, `less_than` - Less than
- `lte`, `less_than_equals` - Less than or equal
- `is_null` - Field is null
- `is_not_null` - Field is not null

### 2. Full-Text Search
```
POST /v1/objects/{objectType}/instances/full-text-search
```

**Request Body:**
```json
{
  "searchText": "john doe",
  "page": 1,
  "pageSize": 20
}
```

## Configuration

### Elasticsearch Configuration

Add to environment variables:
```bash
ELASTICSEARCH_ADDRESSES=http://localhost:9200,http://elasticsearch2:9200
ELASTICSEARCH_USERNAME=elastic
ELASTICSEARCH_PASSWORD=password
ELASTICSEARCH_ENABLED=true
```

### Index Management

Elasticsearch indexes are automatically created when object schemas are defined. Index names follow the pattern: `crm_objects_{object_type}`

Example: `crm_objects_contact`, `crm_objects_lead`

## Features

### 1. Automatic Indexing

When object instances are created, updated, or deleted, they are automatically indexed in Elasticsearch:

```go
// Create instance
instance, err := instanceService.CreateInstance(ctx, "contact", data, userID)
// Automatically indexed in Elasticsearch

// Update instance  
instance, err := instanceService.UpdateInstance(ctx, instanceID, newData, userID)
// Automatically re-indexed in Elasticsearch

// Delete instance
err := instanceService.DeleteInstance(ctx, instanceID)
// Automatically removed from Elasticsearch
```

### 2. Complex Filtering

Support for complex queries with multiple filters and logic operators:

```json
{
  "filters": [
    {
      "field": "department",
      "operator": "eq", 
      "value": "sales"
    },
    {
      "field": "salary",
      "operator": "gte",
      "value": 50000
    }
  ],
  "logic": "AND"
}
```

### 3. Full-Text Search

Search across all fields with relevance scoring:

```json
{
  "searchText": "john marketing manager",
  "page": 1,
  "pageSize": 10
}
```

### 4. Fallback Mechanism

If Elasticsearch is unavailable, the system automatically falls back to PostgreSQL-based search:

- Advanced filtering using JSONB operators
- Full-text search using PostgreSQL's text search capabilities
- Maintains API compatibility

### 5. Performance Optimizations

- **Connection Pooling**: Efficient Elasticsearch connection management
- **Batch Operations**: Bulk indexing for better performance
- **Caching**: Query result caching with Redis
- **Indexing Strategy**: Optimized field mappings based on data types

## Field Mappings

Elasticsearch field mappings are automatically generated based on object schema field types:

| Schema Field Type | Elasticsearch Mapping |
|------------------|----------------------|
| `text` | `text` with `keyword` sub-field |
| `number` | `double` |
| `date`, `datetime` | `date` |
| `boolean` | `boolean` |
| `dropdown` | `keyword` |

## Error Handling

The implementation includes comprehensive error handling:

1. **Connection Failures**: Graceful fallback to PostgreSQL
2. **Index Errors**: Logged but don't fail the main operation
3. **Query Errors**: Detailed error messages with validation
4. **Timeout Handling**: Configurable timeouts for search operations

## Testing

The implementation includes comprehensive tests:

1. **Unit Tests**: Test individual components and methods
2. **Integration Tests**: Test full search workflows
3. **Mock Services**: Test without external dependencies

Run tests:
```bash
go test ./internal/infrastructure/search/
go test ./internal/service/
```

## Monitoring and Observability

The implementation includes structured logging for:

- Search query execution times
- Elasticsearch connection status
- Index operations (create, update, delete)
- Fallback operations
- Error conditions

Log entries include correlation IDs for distributed tracing.

## Security Considerations

1. **Input Validation**: All search parameters are validated
2. **Query Sanitization**: Protection against injection attacks
3. **Access Control**: Integration with RBAC system
4. **Audit Logging**: All search operations are logged

## Performance Characteristics

Expected performance metrics:

- **Simple Queries**: < 50ms response time
- **Complex Queries**: < 200ms response time
- **Full-Text Search**: < 100ms response time
- **Concurrent Users**: Supports 1000+ concurrent searches
- **Index Size**: Efficient storage with compression

## Future Enhancements

Potential improvements for future versions:

1. **Aggregations**: Support for faceted search and analytics
2. **Highlighting**: Search result highlighting
3. **Autocomplete**: Real-time search suggestions
4. **Geospatial Search**: Location-based filtering
5. **Machine Learning**: Relevance tuning and personalization