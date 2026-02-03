# InfluxDB Audit Logging Setup

This document describes the InfluxDB audit logging implementation for the Mini CRM/CDP No-Code Platform, providing comprehensive audit trail capabilities for compliance and security monitoring.

## Overview

The audit logging system uses InfluxDB as a time-series database optimized for high-throughput audit event ingestion and long-term retention. The system integrates with Kafka for event streaming and provides comprehensive audit capabilities including:

- **Immutable Audit Logs**: All audit events are stored immutably in InfluxDB
- **Compliance Retention**: 7-year retention policy for regulatory compliance
- **High Performance**: Optimized for high-throughput event ingestion
- **Real-time Processing**: Kafka-based event streaming for real-time audit processing
- **Advanced Querying**: Flux query language for complex audit analysis

## Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Application   │───▶│      Kafka      │───▶│    InfluxDB     │
│    Services     │    │   (Event Bus)   │    │ (Audit Storage) │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                              │
                              ▼
                       ┌─────────────────┐
                       │    Logstash     │
                       │  (Processing)   │
                       └─────────────────┘
```

## Components

### 1. InfluxDB Configuration

- **Version**: InfluxDB 2.7
- **Organization**: mini-crm
- **Primary Bucket**: audit-logs
- **Retention Buckets**:
  - `audit-logs-7y`: 7-year retention for compliance
  - `performance-metrics`: 1-year retention for performance data
  - `debug-logs`: 90-day retention for debug information

### 2. Kafka Topics

| Topic | Partitions | Retention | Purpose |
|-------|------------|-----------|---------|
| `audit-events` | 6 | 30 days | Main audit event stream |
| `schema-changes` | 3 | 1 year | Schema modification events |
| `user-activities` | 6 | 30 days | Authentication/authorization events |
| `security-events` | 3 | 90 days | Security-related events |
| `data-modifications` | 6 | 30 days | CRUD operation events |
| `api-access-logs` | 6 | 7 days | API access logs |
| `config-changes` | 3 | 1 year | Configuration changes |

### 3. Data Schema

#### Audit Event Structure

```json
{
  "event_timestamp": 1640995200000,
  "user_id": "user-123",
  "action": "create_object_instance",
  "resource_type": "contact",
  "resource_id": "contact-456",
  "audit_category": "create",
  "risk_level": "medium",
  "ip_address": "192.168.1.100",
  "user_agent": "Mozilla/5.0...",
  "session_id": "session-789",
  "correlation_id": "req-abc123",
  "service_name": "object-management-service",
  "endpoint": "/api/v1/objects/contact/instances",
  "response_code": 201,
  "duration_ms": 45,
  "old_values": null,
  "new_values": {
    "name": "John Doe",
    "email": "john.doe@example.com"
  }
}
```

#### InfluxDB Schema

**Tags** (Indexed for fast queries):
- `user_id`: User identifier
- `action`: Action performed
- `resource_type`: Type of resource
- `audit_category`: Event category (create, read, update, delete, authentication, authorization)
- `risk_level`: Risk level (low, medium, high)
- `ip_address`: Client IP address
- `session_id`: Session identifier

**Fields** (Data storage):
- `resource_id`: Specific resource identifier
- `user_agent`: Client user agent
- `correlation_id`: Request correlation ID
- `old_values`: Previous values (JSON)
- `new_values`: New values (JSON)
- `request_id`: Request identifier
- `service_name`: Service name
- `endpoint`: API endpoint
- `response_code`: HTTP response code
- `duration_ms`: Request duration
- `error_message`: Error message (if applicable)

## Setup Instructions

### 1. Prerequisites

- Docker and Docker Compose
- Python 3.8+ (for validation scripts)
- InfluxDB CLI (optional, for manual operations)

### 2. Installation

1. **Start the infrastructure**:
   ```bash
   cd database
   chmod +x setup_audit_logging.sh
   ./setup_audit_logging.sh
   ```

2. **Verify the setup**:
   ```bash
   python3 validate_influxdb_setup.py
   ```

### 3. Manual Setup (Alternative)

If you prefer manual setup:

1. **Start services**:
   ```bash
   docker-compose up -d zookeeper kafka influxdb
   ```

2. **Initialize Kafka topics**:
   ```bash
   chmod +x init_kafka_topics.sh
   ./init_kafka_topics.sh
   ```

3. **Initialize InfluxDB**:
   ```bash
   chmod +x init_influxdb.sh
   ./init_influxdb.sh
   ```

4. **Start Logstash**:
   ```bash
   docker-compose up -d logstash
   ```

## Configuration

### Environment Variables

```bash
# InfluxDB Configuration
INFLUXDB_URL=http://localhost:8086
INFLUXDB_ORG=mini-crm
INFLUXDB_BUCKET=audit-logs
INFLUXDB_TOKEN=mini-crm-audit-token-change-me

# Kafka Configuration
KAFKA_BOOTSTRAP_SERVERS=localhost:9092
KAFKA_AUDIT_TOPIC=audit-events

# Retention Policies
AUDIT_RETENTION_YEARS=7
PERFORMANCE_RETENTION_YEARS=1
DEBUG_RETENTION_DAYS=90
```

### API Tokens

The setup creates three types of tokens:

1. **Audit Service Token**: Write access to audit buckets
2. **Monitoring Service Token**: Write access to performance metrics
3. **Read-Only Analytics Token**: Read access for reporting

Tokens are saved to `/tmp/influxdb_tokens.env` after setup.

## Usage

### Publishing Audit Events

#### Via Kafka (Recommended)

```python
from kafka import KafkaProducer
import json

producer = KafkaProducer(
    bootstrap_servers=['localhost:9092'],
    value_serializer=lambda v: json.dumps(v).encode('utf-8')
)

audit_event = {
    "event_timestamp": int(time.time() * 1000),
    "user_id": "user-123",
    "action": "create_object_instance",
    "resource_type": "contact",
    "resource_id": "contact-456",
    "audit_category": "create",
    "risk_level": "medium",
    # ... other fields
}

producer.send('audit-events', audit_event)
```

#### Direct to InfluxDB

```python
from influxdb_client import InfluxDBClient, Point, WritePrecision

client = InfluxDBClient(
    url="http://localhost:8086",
    token="your-audit-token",
    org="mini-crm"
)

point = Point("audit_events") \
    .tag("user_id", "user-123") \
    .tag("action", "create_object_instance") \
    .tag("resource_type", "contact") \
    .field("resource_id", "contact-456") \
    .field("duration_ms", 45) \
    .time(datetime.utcnow(), WritePrecision.NS)

write_api = client.write_api()
write_api.write(bucket="audit-logs", org="mini-crm", record=point)
```

### Querying Audit Events

#### Basic Query

```flux
from(bucket: "audit-logs")
    |> range(start: -24h)
    |> filter(fn: (r) => r._measurement == "audit_events")
    |> filter(fn: (r) => r.user_id == "user-123")
```

#### Aggregation Query

```flux
from(bucket: "audit-logs")
    |> range(start: -7d)
    |> filter(fn: (r) => r._measurement == "audit_events")
    |> group(columns: ["audit_category"])
    |> aggregateWindow(every: 1h, fn: count)
```

#### Security Analysis

```flux
from(bucket: "audit-logs")
    |> range(start: -1h)
    |> filter(fn: (r) => r._measurement == "audit_events")
    |> filter(fn: (r) => r.risk_level == "high")
    |> group(columns: ["user_id", "action"])
    |> count()
```

## Monitoring and Alerting

### Key Metrics to Monitor

1. **Event Ingestion Rate**: Events per second
2. **Storage Usage**: Disk space utilization
3. **Query Performance**: Query response times
4. **Error Rate**: Failed writes/queries
5. **Retention Compliance**: Data retention adherence

### Sample Alerts

1. **High-Risk Events**: Alert when >10 high-risk events in 5 minutes
2. **Failed Authentication**: Alert on multiple failed login attempts
3. **Schema Changes**: Alert on any schema modifications
4. **Storage Usage**: Alert when storage >80% full
5. **Service Health**: Alert when InfluxDB is down

### Grafana Dashboard

Create dashboards for:
- Audit event volume over time
- User activity patterns
- Security event analysis
- System performance metrics
- Compliance reporting

## Compliance Features

### Data Retention

- **7-Year Retention**: Meets financial services compliance requirements
- **Immutable Storage**: Audit logs cannot be modified after creation
- **Automatic Cleanup**: Old data automatically purged per retention policy
- **Backup Integration**: Regular backups for disaster recovery

### Security

- **Encryption at Rest**: InfluxDB data encryption
- **Access Control**: Token-based authentication and authorization
- **Audit Trail**: All access to audit logs is itself audited
- **Data Masking**: Sensitive data automatically redacted

### Reporting

- **Compliance Reports**: Pre-built reports for regulatory requirements
- **Custom Queries**: Flexible querying for specific compliance needs
- **Export Capabilities**: Data export for external audit systems
- **Real-time Monitoring**: Live compliance dashboard

## Troubleshooting

### Common Issues

1. **InfluxDB Connection Failed**
   ```bash
   # Check service status
   docker-compose ps influxdb
   
   # Check logs
   docker-compose logs influxdb
   
   # Test connectivity
   curl http://localhost:8086/ping
   ```

2. **Kafka Events Not Processed**
   ```bash
   # Check Kafka topics
   docker-compose exec kafka kafka-topics --list --bootstrap-server localhost:29092
   
   # Check consumer lag
   docker-compose exec kafka kafka-consumer-groups --bootstrap-server localhost:29092 --describe --group logstash-audit-consumer
   ```

3. **High Memory Usage**
   ```bash
   # Check InfluxDB memory usage
   docker stats mini-crm-influxdb
   
   # Adjust memory settings in docker-compose.yml
   # Increase cache sizes in influxdb.conf
   ```

### Performance Tuning

1. **Batch Size Optimization**
   - Increase Kafka batch size for higher throughput
   - Adjust InfluxDB write batch size
   - Tune Logstash flush settings

2. **Index Optimization**
   - Monitor tag cardinality
   - Use appropriate data types
   - Optimize query patterns

3. **Storage Optimization**
   - Configure compression
   - Adjust shard duration
   - Monitor disk I/O

## Maintenance

### Regular Tasks

1. **Monitor Storage Usage**
   ```bash
   # Check disk usage
   docker-compose exec influxdb du -sh /var/lib/influxdb2
   ```

2. **Backup Data**
   ```bash
   # Backup InfluxDB data
   docker-compose exec influxdb influx backup /backup/$(date +%Y%m%d)
   ```

3. **Update Retention Policies**
   ```bash
   # Update retention as needed
   influx bucket update --name audit-logs-7y --retention 8y
   ```

4. **Monitor Performance**
   ```bash
   # Check query performance
   influx query 'from(bucket:"audit-logs") |> range(start:-1h) |> count()'
   ```

### Scaling Considerations

- **Horizontal Scaling**: Add more InfluxDB nodes for increased load
- **Partitioning**: Increase Kafka partitions for higher throughput
- **Caching**: Implement query result caching for frequently accessed data
- **Archival**: Move old data to cold storage for cost optimization

## Security Best Practices

1. **Token Management**
   - Rotate tokens regularly
   - Use least-privilege access
   - Monitor token usage

2. **Network Security**
   - Use TLS for all connections
   - Implement network segmentation
   - Monitor network traffic

3. **Data Protection**
   - Encrypt sensitive fields
   - Implement data masking
   - Regular security audits

4. **Access Control**
   - Role-based access control
   - Regular access reviews
   - Audit access logs

## Support and Documentation

- **InfluxDB Documentation**: https://docs.influxdata.com/
- **Kafka Documentation**: https://kafka.apache.org/documentation/
- **Logstash Documentation**: https://www.elastic.co/guide/en/logstash/
- **Project Issues**: Create issues in the project repository
- **Community Support**: Join the project community channels