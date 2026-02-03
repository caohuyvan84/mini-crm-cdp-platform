# Elasticsearch Setup for Mini CRM/CDP Platform

This document describes the Elasticsearch configuration and setup for the Mini CRM/CDP No-Code Platform, providing advanced search functionality for dynamic object instances.

## Overview

The Elasticsearch setup provides:
- **Full-text search** across all object instance data
- **Advanced filtering** with AND/OR logic operators
- **Real-time synchronization** with PostgreSQL via Logstash
- **Scalable cluster** with 3 nodes for high availability
- **Optimized indexing** for JSONB object data

## Architecture

```
PostgreSQL (Primary) ──┐
                       ├─► Logstash ──► Elasticsearch Cluster (3 nodes)
PostgreSQL (Replicas) ─┘                      │
                                               ▼
                                           Kibana Dashboard
```

## Components

### 1. Elasticsearch Cluster
- **3 nodes** for high availability and performance
- **Custom analyzers** optimized for CRM data
- **Dynamic mapping** for flexible object schemas
- **Index lifecycle management** for data retention

### 2. Logstash Pipeline
- **JDBC input** for PostgreSQL synchronization
- **Custom PostgreSQL JDBC driver** (v42.6.0)
- **Real-time data transformation** and enrichment
- **Incremental synchronization** based on timestamps

### 3. Kibana Dashboard
- **Visual interface** for Elasticsearch management
- **Index monitoring** and health checks
- **Query testing** and development tools

## Quick Start

### 1. Complete Setup (Recommended)
```bash
cd database
./setup_elasticsearch_complete.sh
```

This script will:
- Build custom Logstash image with PostgreSQL driver
- Start all services in correct order
- Initialize Elasticsearch with proper configuration
- Validate the setup

### 2. Manual Setup

#### Build Logstash Image
```bash
cd database
docker build -f Dockerfile.logstash -t mini-crm-logstash:latest .
```

#### Start Services
```bash
docker-compose up -d elasticsearch-node-1 elasticsearch-node-2 elasticsearch-node-3
docker-compose up -d kibana
docker-compose up -d logstash
```

#### Initialize Elasticsearch
```bash
./init_elasticsearch.sh
```

#### Validate Setup
```bash
python3 validate_elasticsearch_setup.py
```

## Configuration Files

### Index Templates
- `config/elasticsearch-index-templates.json` - Defines mapping templates for all indexes
- `config/logstash-templates/object-instances-template.json` - Logstash-specific template

### Logstash Configuration
- `config/logstash.conf` - Main pipeline configuration
- `config/logstash.yml` - Logstash service configuration
- `Dockerfile.logstash` - Custom image with PostgreSQL JDBC driver

### Elasticsearch Configuration
- `config/elasticsearch.yml` - Cluster and node configuration

## Indexes and Mappings

### Object Instances (`object-instances-*`)
Stores dynamic object data with optimized search capabilities:

```json
{
  "id": "uuid",
  "object_type": "contact|lead|opportunity|...",
  "object_display_name": "Contact",
  "parsed_data": {
    "email": "john@example.com",
    "name": "John Doe",
    "company": "Example Corp",
    // ... dynamic fields based on object schema
  },
  "searchable_text": "Combined text for full-text search",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

### Object Schemas (`object-schemas`)
Stores object type definitions and metadata.

### Object Relationships (`object-relationships`)
Stores relationships between object instances.

## Search Capabilities

### 1. Full-Text Search
```bash
curl -X POST "localhost:9200/all-object-instances/_search" \
  -H "Content-Type: application/json" \
  -d '{
    "query": {
      "match": {
        "searchable_text": "john doe"
      }
    }
  }'
```

### 2. Field-Specific Search
```bash
curl -X POST "localhost:9200/object-instances-contact/_search" \
  -H "Content-Type: application/json" \
  -d '{
    "query": {
      "term": {
        "parsed_data.email": "john@example.com"
      }
    }
  }'
```

### 3. Complex Filtering (AND/OR Logic)
```bash
curl -X POST "localhost:9200/all-object-instances/_search" \
  -H "Content-Type: application/json" \
  -d '{
    "query": {
      "bool": {
        "must": [
          {"match": {"parsed_data.company": "Example Corp"}},
          {"range": {"created_at": {"gte": "2024-01-01"}}}
        ],
        "should": [
          {"match": {"parsed_data.status": "active"}},
          {"match": {"parsed_data.status": "pending"}}
        ]
      }
    }
  }'
```

## PostgreSQL Synchronization

### Automatic Synchronization
Logstash automatically synchronizes data from PostgreSQL:
- **Incremental updates** every 30 seconds for object instances
- **Schema changes** every 60 seconds for object definitions
- **Relationship updates** every 30 seconds

### Manual Synchronization Trigger
PostgreSQL triggers notify Elasticsearch of changes:
```sql
-- Triggers are automatically created by init_elasticsearch.sh
-- They send notifications via pg_notify for real-time updates
```

## Monitoring and Maintenance

### Health Checks
```bash
# Cluster health
curl -u elastic:elasticsearch_password_change_me \
  "http://localhost:9200/_cluster/health?pretty"

# Index status
curl -u elastic:elasticsearch_password_change_me \
  "http://localhost:9200/_cat/indices?v"

# Logstash status
curl "http://localhost:9600/_node/stats?pretty"
```

### Kibana Dashboard
Access Kibana at http://localhost:5601
- Username: `elastic`
- Password: `elasticsearch_password_change_me`

### Performance Monitoring
- **Index performance**: Monitor via Kibana Stack Monitoring
- **Query performance**: Use Elasticsearch slow query logs
- **Synchronization lag**: Monitor Logstash pipeline metrics

## Troubleshooting

### Common Issues

#### 1. Logstash JDBC Connection Failed
```bash
# Check PostgreSQL connectivity
docker-compose logs logstash

# Verify JDBC driver
docker exec mini-crm-logstash ls -la /usr/share/logstash/postgresql-42.6.0.jar
```

#### 2. Elasticsearch Cluster Red Status
```bash
# Check cluster health
curl -u elastic:elasticsearch_password_change_me \
  "http://localhost:9200/_cluster/health?pretty"

# Check node status
curl -u elastic:elasticsearch_password_change_me \
  "http://localhost:9200/_cat/nodes?v"
```

#### 3. Search Results Not Updated
```bash
# Force index refresh
curl -u elastic:elasticsearch_password_change_me \
  -X POST "http://localhost:9200/_refresh"

# Check Logstash pipeline status
curl "http://localhost:9600/_node/stats/pipeline?pretty"
```

### Log Locations
- **Elasticsearch logs**: `docker-compose logs elasticsearch-node-1`
- **Logstash logs**: `docker-compose logs logstash`
- **Kibana logs**: `docker-compose logs kibana`

## Security Considerations

### Authentication
- **Basic authentication** enabled with username/password
- **Default credentials** should be changed in production
- **API access** requires authentication for all operations

### Network Security
- **Internal network** for service communication
- **Exposed ports** only for necessary services
- **SSL/TLS** can be enabled for production deployments

### Data Protection
- **Index-level security** can be configured via X-Pack
- **Field-level security** for sensitive data
- **Audit logging** for compliance requirements

## Performance Optimization

### Index Settings
- **Sharding strategy**: 3 shards per index for balanced load
- **Replication**: 1 replica for high availability
- **Refresh interval**: 5 seconds for near real-time search

### Query Optimization
- **Custom analyzers** for CRM-specific text processing
- **Edge n-gram tokenization** for autocomplete functionality
- **Proper field mapping** for exact vs. full-text search

### Resource Allocation
- **JVM heap**: 1GB per Elasticsearch node
- **Memory lock**: Enabled to prevent swapping
- **Index buffer**: 20% of heap for indexing performance

## Integration with Application

### Search API Integration
The Object Management Service should integrate with Elasticsearch for:
- **Advanced search queries** (Requirement 2.3)
- **Filter operations** with AND/OR logic
- **Full-text search** across all object data
- **Autocomplete functionality**

### Example Integration Code (Golang)
```go
// Example Elasticsearch client integration
type SearchService struct {
    client *elasticsearch.Client
}

func (s *SearchService) SearchObjects(query string, filters map[string]interface{}) (*SearchResults, error) {
    // Implementation for advanced search with filters
    // Supporting AND/OR logic as per Requirement 2.3
}
```

## Compliance and Audit

### Audit Trail Search (Requirement 9.4)
Elasticsearch provides search capabilities for audit logs:
- **Time-based queries** for compliance reporting
- **User activity search** across all operations
- **Change tracking** with before/after states
- **Retention policy** enforcement via ILM

### Data Retention
- **Index lifecycle management** automatically manages data retention
- **Hot-warm-cold-delete** phases for cost optimization
- **Configurable retention** periods for compliance

## Backup and Recovery

### Index Snapshots
```bash
# Create snapshot repository
curl -u elastic:elasticsearch_password_change_me \
  -X PUT "localhost:9200/_snapshot/backup_repository" \
  -H "Content-Type: application/json" \
  -d '{
    "type": "fs",
    "settings": {
      "location": "/usr/share/elasticsearch/backup"
    }
  }'

# Create snapshot
curl -u elastic:elasticsearch_password_change_me \
  -X PUT "localhost:9200/_snapshot/backup_repository/snapshot_1"
```

### Disaster Recovery
- **Cross-cluster replication** for geographic redundancy
- **Automated backup** scheduling via Elasticsearch snapshots
- **Point-in-time recovery** from PostgreSQL and Elasticsearch backups

---

For additional support or questions, refer to the main project documentation or contact the development team.