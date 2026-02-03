# Mini CRM/CDP Platform Database Setup

This directory contains the complete database infrastructure setup for the Mini CRM/CDP No-Code Platform, including PostgreSQL with JSONB support and Redis cluster for high-performance caching.

## Features

### PostgreSQL Database
- **JSONB Support**: Dynamic object storage with flexible schema
- **Partitioned Tables**: Object instances partitioned by type for performance
- **Optimized Indexes**: GIN indexes for JSONB queries and relationship lookups
- **Connection Pooling**: PgBouncer configuration for optimal connection management
- **Read Replicas**: Master-slave replication setup for read scaling
- **Monitoring**: Built-in functions for connection and replication monitoring

### Redis Cluster
- **High Availability**: 6-node cluster (3 masters + 3 replicas)
- **Automatic Failover**: Redis Sentinel for fault tolerance
- **Connection Pooling**: Optimized connection management
- **Cache Expiration**: Configurable TTL policies for different data types
- **Session Storage**: Secure session management and user preferences
- **Query Caching**: Performance optimization for frequent database queries

## Quick Start

### Option 1: Docker Compose (Recommended for Development)

```bash
# Start the complete database stack (PostgreSQL + Redis)
cd database
docker-compose up -d

# Initialize PostgreSQL database
./init_database.sh --docker

# Initialize Redis cluster
./init_redis_cluster.sh

# Validate setup
python3 validate_redis_cluster.py
./test_redis_setup.sh

# Check status
docker-compose ps
```

This will start:
- **PostgreSQL**: Primary (5432), Read Replica 1 (5433), Read Replica 2 (5434)
- **PgBouncer**: Connection Pooler (6432)
- **Redis Cluster**: 6 nodes (7001-7006) + 3 Sentinels (26379-26381)

### Option 2: Manual Setup

```bash
# Ensure PostgreSQL 15+ and Redis 7+ are installed
# Create database and user
createdb mini_crm_cdp
createuser crm_user

# Run initialization scripts
cd database
./init_database.sh
./init_redis_cluster.sh
```

## Redis Cluster Configuration

### Architecture
- **6-node cluster**: 3 masters (7001-7003) + 3 replicas (7004-7006)
- **Redis Sentinel**: 3 instances (26379-26381) for automatic failover
- **Data distribution**: 16384 hash slots across master nodes
- **Replication**: Each master has one replica for high availability

### Cache Types and Expiration Policies

#### Session Storage (`sess:` prefix)
- **Default TTL**: 1 hour (3600 seconds)
- **Max TTL**: 24 hours (86400 seconds)
- **Sliding expiration**: Enabled for active sessions
- **Use case**: User authentication tokens, session data

#### Query Cache (`qc:` prefix)
- **Object schemas**: 1 hour (3600 seconds)
- **Object instances**: 10 minutes (600 seconds)
- **User permissions**: 30 minutes (1800 seconds)
- **UI layouts**: 2 hours (7200 seconds)
- **Use case**: Database query results, computed data

#### User Preferences (`pref:` prefix)
- **Default TTL**: 24 hours (86400 seconds)
- **Max TTL**: 7 days (604800 seconds)
- **Use case**: UI preferences, personal settings

#### Rate Limiting (`rl:` prefix)
- **Window size**: 60 seconds
- **Max requests**: 1000 per window
- **Use case**: API throttling, abuse prevention

### Connection Configuration
```json
{
  "connectionPool": {
    "maxConnections": 100,
    "minConnections": 10,
    "connectionTimeout": 5000,
    "commandTimeout": 3000,
    "retryAttempts": 3
  }
}
```

For detailed Redis configuration, see [REDIS_CLUSTER_README.md](REDIS_CLUSTER_README.md).

## Database Schema

### Core Tables

1. **objects**: Stores dynamic object schema definitions
   - Supports versioning and schema evolution
   - JSONB schema_definition for flexible field types

2. **object_instances**: Stores actual data instances
   - Partitioned by object_type for performance
   - JSONB data field for dynamic attributes
   - Audit fields (created_by, updated_by, timestamps)

3. **object_relationships**: Manages relationships between instances
   - Supports one-to-one, one-to-many, many-to-many
   - Referential integrity enforcement
   - Metadata field for relationship properties

4. **users**: Basic user management
   - Integration with Keycloak via keycloak_id
   - Audit trail support

### Partitioning Strategy

Object instances are hash-partitioned by object_type:
```sql
-- 4 partitions for balanced distribution
object_instances_p0, object_instances_p1, object_instances_p2, object_instances_p3
```

### Optimized Indexes

#### JSONB Performance Indexes
- `idx_object_instances_data_gin`: Full JSONB GIN index
- `idx_object_instances_email`: Email field optimization
- `idx_object_instances_phone`: Phone field optimization
- `idx_object_instances_status`: Status field optimization

#### Relationship Indexes
- `idx_relationships_from_to_type`: Composite relationship queries
- `idx_relationships_from_instance`: Forward relationship lookups
- `idx_relationships_to_instance`: Reverse relationship lookups

#### Full-Text Search
- `idx_object_instances_text_search`: Full-text search across all JSONB data

## Connection Configuration

### PgBouncer Settings
- **Pool Mode**: Transaction-level pooling
- **Max Connections**: 1000 client connections
- **Pool Size**: 25 connections per database
- **Connection Limits**: 50 max database connections

### Read Replica Configuration
- **Streaming Replication**: Real-time data synchronization
- **Hot Standby**: Read-only queries on replicas
- **Automatic Failover**: Manual promotion support

## Monitoring

### Connection Health
```sql
-- Check connection pool status
SELECT * FROM connection_stats;

-- Monitor connection pool health
SELECT * FROM check_connection_pool_health();
```

### Replication Status
```sql
-- Check replication lag
SELECT * FROM replication_status;

-- Monitor replica performance
SELECT * FROM check_replication_lag();
```

## Performance Tuning

### PostgreSQL Configuration
Key settings in `config/postgresql.conf`:
- `shared_buffers = 256MB`: Memory for caching
- `work_mem = 4MB`: Memory for sorting operations
- `effective_cache_size = 1GB`: OS cache estimate
- `random_page_cost = 1.1`: SSD-optimized settings

### JSONB Query Optimization
```sql
-- Use GIN indexes for JSONB queries
SELECT * FROM object_instances 
WHERE data @> '{"status": "active"}';

-- Use specific path indexes for better performance
SELECT * FROM object_instances 
WHERE data->>'email' = 'user@example.com';
```

## Security

### User Roles
- `crm_user`: Full read/write access to application data
- `crm_readonly`: Read-only access for reporting and replicas
- `replicator`: Replication-only user for streaming replication

### Connection Security
- Password authentication (change default passwords)
- SSL support (configure in production)
- Connection limits and rate limiting via PgBouncer

## Backup and Recovery

### Continuous Archiving
WAL archiving is configured for point-in-time recovery:
```bash
# Archive location
/var/lib/postgresql/wal_archive/
```

### Backup Strategy
```bash
# Full backup
pg_basebackup -D /backup/full -Ft -z -P

# Incremental backup using WAL-E or similar tools
```

## Troubleshooting

### Common Issues

1. **Connection Pool Exhaustion**
   ```sql
   SELECT * FROM check_connection_pool_health();
   ```

2. **Replication Lag**
   ```sql
   SELECT * FROM replication_status WHERE health_status != 'HEALTHY';
   ```

3. **JSONB Query Performance**
   ```sql
   -- Check if GIN indexes are being used
   EXPLAIN (ANALYZE, BUFFERS) 
   SELECT * FROM object_instances WHERE data @> '{"status": "active"}';
   ```

### Log Locations
- PostgreSQL logs: `/var/log/postgresql/`
- Docker logs: `docker-compose logs postgres-primary`

## Migration and Schema Evolution

The system supports schema evolution through versioning:
1. Object schemas are versioned
2. Data migration scripts can be added to `migrations/`
3. Backward compatibility is maintained through JSONB flexibility

## Production Considerations

1. **Change default passwords** in all configuration files
2. **Enable SSL** for secure connections
3. **Configure proper backup strategy**
4. **Set up monitoring and alerting**
5. **Tune PostgreSQL settings** based on hardware
6. **Implement proper firewall rules**
7. **Regular maintenance** (VACUUM, ANALYZE, index maintenance)

## File Structure

```
database/
├── migrations/
│   ├── 001_initial_schema.sql      # Core table definitions
│   └── 002_indexes.sql             # Optimized indexes
├── config/
│   ├── postgresql.conf             # PostgreSQL configuration
│   ├── connection_pool.sql         # PgBouncer setup
│   ├── read_replicas.sql          # Replication configuration
│   ├── redis-cluster.conf         # Redis cluster base config
│   ├── redis-node-700X.conf       # Individual Redis node configs
│   ├── sentinel.conf               # Redis Sentinel configuration
│   └── redis-connection-pool.json  # Redis connection settings
├── docker-compose.yml              # Complete infrastructure stack
├── init_database.sh               # PostgreSQL initialization
├── init_redis_cluster.sh          # Redis cluster setup
├── validate_redis_cluster.py      # Redis validation script
├── test_redis_setup.sh            # Basic Redis functionality test
├── README.md                      # This file
└── REDIS_CLUSTER_README.md        # Detailed Redis documentation
```

## Elasticsearch Search Engine ⭐ **NEW**

### Overview
The Elasticsearch setup provides comprehensive search functionality for the Mini CRM/CDP platform, addressing requirements 2.3 (advanced object instance search) and 9.4 (audit log search and filtering).

### Features
- **3-node Elasticsearch cluster** for high availability and performance
- **Real-time synchronization** with PostgreSQL via Logstash
- **Advanced search** with AND/OR logic operators
- **Full-text search** across all object instance data
- **Custom analyzers** optimized for CRM data
- **Audit log search** capabilities for compliance
- **Index lifecycle management** for data retention

### Quick Start - Elasticsearch

```bash
# Complete Elasticsearch setup (recommended)
cd database
./setup_elasticsearch_complete.sh

# This script will:
# - Build custom Logstash image with PostgreSQL JDBC driver
# - Start Elasticsearch cluster (3 nodes)
# - Initialize indexes and templates
# - Set up PostgreSQL synchronization pipeline
# - Validate the configuration

# Alternative: Manual setup
docker build -f Dockerfile.logstash -t mini-crm-logstash:latest .
docker-compose up -d elasticsearch-node-1 elasticsearch-node-2 elasticsearch-node-3
docker-compose up -d kibana logstash
./init_elasticsearch.sh

# Validation
./validate_elasticsearch_simple.sh  # No dependencies required
python3 validate_elasticsearch_setup.py  # Comprehensive (requires: pip install -r requirements.txt)

# Integration testing with sample data
./test_elasticsearch_integration.sh
```

### Elasticsearch Service Endpoints

| Service | Endpoint | Credentials |
|---------|----------|-------------|
| **Elasticsearch API** | `localhost:9200` | `elastic` / `elasticsearch_password_change_me` |
| **Kibana Dashboard** | `localhost:5601` | `elastic` / `elasticsearch_password_change_me` |
| **Logstash API** | `localhost:9600` | No authentication |

### Search Capabilities

#### 1. Advanced Object Instance Search (Requirement 2.3)
```bash
# Multi-field search with AND/OR logic
curl -u elastic:elasticsearch_password_change_me \
  -X POST "localhost:9200/all-object-instances/_search" \
  -H "Content-Type: application/json" \
  -d '{
    "query": {
      "bool": {
        "must": [
          {"match": {"parsed_data.company": "Example Corp"}}
        ],
        "should": [
          {"match": {"parsed_data.status": "active"}},
          {"match": {"parsed_data.status": "pending"}}
        ]
      }
    }
  }'
```

#### 2. Full-Text Search
```bash
# Search across all object data
curl -u elastic:elasticsearch_password_change_me \
  -X POST "localhost:9200/all-object-instances/_search" \
  -H "Content-Type: application/json" \
  -d '{"query": {"match": {"searchable_text": "john doe"}}}'
```

#### 3. Audit Log Search (Requirement 9.4)
```bash
# Time-based audit queries for compliance
curl -u elastic:elasticsearch_password_change_me \
  -X POST "localhost:9200/audit-logs/_search" \
  -H "Content-Type: application/json" \
  -d '{
    "query": {
      "bool": {
        "must": [
          {"term": {"user_id": "user-123"}},
          {"range": {"timestamp": {"gte": "2024-01-01", "lte": "2024-12-31"}}}
        ]
      }
    }
  }'
```

### Index Structure

#### Object Instances (`object-instances-*`)
- **Dynamic mapping** for flexible object schemas
- **Custom analyzers** for CRM-specific text processing
- **Edge n-gram tokenization** for autocomplete functionality
- **Optimized for search performance** with proper field mapping

#### Available Indexes
- `object-schemas` - Object type definitions
- `object-relationships` - Relationships between instances
- `object-instances-contact` - Contact data
- `object-instances-lead` - Lead data
- `object-instances-opportunity` - Opportunity data
- `object-instances-account` - Account data
- `object-instances-ticket` - Support ticket data

#### Search Aliases
- `all-object-instances` - Searches across all object instance indexes

### PostgreSQL Synchronization

#### Automatic Data Pipeline
- **Logstash JDBC input** connects to PostgreSQL
- **Incremental synchronization** every 30 seconds for object instances
- **Schema synchronization** every 60 seconds for object definitions
- **Real-time triggers** notify Elasticsearch of changes via PostgreSQL notifications

#### Data Transformation
- **JSON parsing** of PostgreSQL JSONB fields
- **Searchable text generation** combining all text fields
- **Field mapping** optimization for search performance
- **Data enrichment** with object metadata

### Monitoring and Maintenance

#### Health Monitoring
```bash
# Cluster health
curl -u elastic:elasticsearch_password_change_me \
  "http://localhost:9200/_cluster/health?pretty"

# Index status
curl -u elastic:elasticsearch_password_change_me \
  "http://localhost:9200/_cat/indices?v"

# Logstash pipeline status
curl "http://localhost:9600/_node/stats/pipeline?pretty"
```

#### Performance Optimization
- **Index lifecycle management** for automatic data retention
- **Hot-warm-cold-delete** phases for cost optimization
- **Proper sharding strategy** (3 shards per index)
- **Memory optimization** (1GB heap per node)

### Integration with Application Services

The Object Management Service should integrate with Elasticsearch for:
- **Advanced search queries** supporting AND/OR logic (Requirement 2.3)
- **Full-text search** across all object instance data
- **Autocomplete functionality** for user interfaces
- **Audit log search** for compliance reporting (Requirement 9.4)

### Elasticsearch Files

```
database/
├── setup_elasticsearch_complete.sh    # Complete setup orchestration
├── init_elasticsearch.sh             # Elasticsearch initialization
├── validate_elasticsearch_simple.sh  # Simple validation (no deps)
├── validate_elasticsearch_setup.py   # Comprehensive validation
├── test_elasticsearch_integration.sh # Integration tests
├── Dockerfile.logstash              # Custom Logstash with JDBC
├── ELASTICSEARCH_README.md          # Detailed documentation
├── requirements.txt                 # Python dependencies
├── config/
│   ├── elasticsearch.yml           # Cluster configuration
│   ├── elasticsearch-index-templates.json # Index templates
│   ├── logstash.conf               # PostgreSQL sync pipeline
│   ├── logstash.yml                # Logstash configuration
│   └── logstash-templates/         # Logstash index templates
└── [existing PostgreSQL and Redis files]
```

For comprehensive Elasticsearch documentation, see [ELASTICSEARCH_README.md](ELASTICSEARCH_README.md).

---

## Complete Infrastructure Summary

The Mini CRM/CDP platform now includes a complete database infrastructure stack:

### ✅ **PostgreSQL** - Primary Data Store
- Dynamic object storage with JSONB
- Read replicas for scaling
- Connection pooling with PgBouncer
- Optimized indexes for performance

### ✅ **Redis Cluster** - Caching Layer
- 6-node cluster with high availability
- Session storage and query caching
- Automatic failover with Sentinel
- Performance optimization

### ✅ **Elasticsearch** - Search Engine
- Advanced search with AND/OR logic (Requirement 2.3)
- Full-text search across all data
- Real-time PostgreSQL synchronization
- Audit log search capabilities (Requirement 9.4)

### 🔄 **Data Flow**
```
Application Services
        ↓
PostgreSQL (Primary) ──→ Logstash ──→ Elasticsearch
        ↓                              ↑
Read Replicas                    Search Queries
        ↓
Redis Cluster (Cache)
```

This infrastructure provides a solid foundation for the Mini CRM/CDP No-Code Platform with enterprise-grade performance, scalability, and search capabilities.