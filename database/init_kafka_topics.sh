#!/bin/bash

# Kafka Topics Initialization Script for Mini CRM/CDP Audit Logging
# Creates necessary topics for audit event streaming

set -e

echo "Starting Kafka topics initialization for audit logging..."

# Configuration variables
KAFKA_BROKER="localhost:9092"
REPLICATION_FACTOR=1
PARTITIONS=3
RETENTION_MS=604800000  # 7 days in milliseconds
CLEANUP_POLICY="delete"

# Wait for Kafka to be ready
echo "Waiting for Kafka to be ready..."
until kafka-broker-api-versions --bootstrap-server ${KAFKA_BROKER} > /dev/null 2>&1; do
    echo "Kafka is not ready yet. Waiting..."
    sleep 5
done

echo "Kafka is ready. Creating topics..."

# Function to create topic if it doesn't exist
create_topic() {
    local topic_name=$1
    local partitions=$2
    local replication_factor=$3
    local retention_ms=$4
    local cleanup_policy=$5
    local description=$6
    
    echo "Creating topic: ${topic_name}"
    
    kafka-topics --bootstrap-server ${KAFKA_BROKER} \
        --create \
        --if-not-exists \
        --topic ${topic_name} \
        --partitions ${partitions} \
        --replication-factor ${replication_factor} \
        --config retention.ms=${retention_ms} \
        --config cleanup.policy=${cleanup_policy} \
        --config compression.type=lz4 \
        --config min.insync.replicas=1
    
    echo "Topic ${topic_name} created successfully: ${description}"
}

# Create audit event topics
echo "Creating audit event topics..."

# Main audit events topic
create_topic "audit-events" 6 ${REPLICATION_FACTOR} 2592000000 "delete" \
    "Main audit events stream (30 days retention)"

# Schema change events (longer retention for compliance)
create_topic "schema-changes" 3 ${REPLICATION_FACTOR} 31536000000 "delete" \
    "Schema modification events (1 year retention)"

# User activity events
create_topic "user-activities" 6 ${REPLICATION_FACTOR} 2592000000 "delete" \
    "User authentication and authorization events (30 days retention)"

# System events (performance, errors, etc.)
create_topic "system-events" 3 ${REPLICATION_FACTOR} 604800000 "delete" \
    "System performance and error events (7 days retention)"

# Security events (high priority, longer retention)
create_topic "security-events" 3 ${REPLICATION_FACTOR} 7776000000 "delete" \
    "Security-related events (90 days retention)"

# Data modification events (CRUD operations)
create_topic "data-modifications" 6 ${REPLICATION_FACTOR} 2592000000 "delete" \
    "Data CRUD operation events (30 days retention)"

# API access logs
create_topic "api-access-logs" 6 ${REPLICATION_FACTOR} 604800000 "delete" \
    "API access and request logs (7 days retention)"

# Configuration change events
create_topic "config-changes" 3 ${REPLICATION_FACTOR} 31536000000 "delete" \
    "System configuration changes (1 year retention)"

echo "Creating Kafka Connect topics..."

# Kafka Connect internal topics (if not using default names)
create_topic "mini-crm-connect-configs" 1 ${REPLICATION_FACTOR} -1 "compact" \
    "Kafka Connect configuration storage"

create_topic "mini-crm-connect-offsets" 25 ${REPLICATION_FACTOR} -1 "compact" \
    "Kafka Connect offset storage"

create_topic "mini-crm-connect-status" 5 ${REPLICATION_FACTOR} -1 "compact" \
    "Kafka Connect status storage"

echo "Setting up topic configurations for optimal performance..."

# Configure topics for high throughput and low latency
configure_topic() {
    local topic_name=$1
    
    echo "Configuring topic: ${topic_name}"
    
    kafka-configs --bootstrap-server ${KAFKA_BROKER} \
        --entity-type topics \
        --entity-name ${topic_name} \
        --alter \
        --add-config segment.ms=86400000,segment.bytes=1073741824,flush.ms=10000,flush.messages=10000
}

# Configure high-throughput topics
configure_topic "audit-events"
configure_topic "user-activities"
configure_topic "data-modifications"
configure_topic "api-access-logs"

echo "Creating consumer groups for different services..."

# Pre-create consumer groups to avoid auto-creation delays
create_consumer_group() {
    local group_id=$1
    local topic=$2
    local description=$3
    
    echo "Creating consumer group: ${group_id} for topic: ${topic}"
    
    # Create a temporary consumer to initialize the group
    timeout 5s kafka-console-consumer \
        --bootstrap-server ${KAFKA_BROKER} \
        --topic ${topic} \
        --group ${group_id} \
        --from-beginning \
        --max-messages 0 > /dev/null 2>&1 || true
    
    echo "Consumer group ${group_id} created: ${description}"
}

# Create consumer groups for different services
create_consumer_group "logstash-audit-consumer" "audit-events" "Logstash audit event processor"
create_consumer_group "influxdb-sink-consumer" "audit-events" "InfluxDB sink connector"
create_consumer_group "security-monitor-consumer" "security-events" "Security monitoring service"
create_consumer_group "analytics-consumer" "audit-events" "Analytics and reporting service"
create_consumer_group "compliance-consumer" "schema-changes" "Compliance monitoring service"

echo "Setting up topic monitoring and alerting..."

# Create monitoring topic for Kafka metrics
create_topic "kafka-metrics" 3 ${REPLICATION_FACTOR} 604800000 "delete" \
    "Kafka cluster metrics and monitoring data"

echo "Verifying topic creation..."

# List all topics to verify creation
echo "Created topics:"
kafka-topics --bootstrap-server ${KAFKA_BROKER} --list | grep -E "(audit|schema|user|system|security|data|api|config|connect|kafka)"

echo "Topic details:"
for topic in audit-events schema-changes user-activities system-events security-events data-modifications api-access-logs config-changes; do
    echo "=== Topic: ${topic} ==="
    kafka-topics --bootstrap-server ${KAFKA_BROKER} --describe --topic ${topic}
    echo ""
done

echo "Creating sample audit event for testing..."

# Create a sample audit event to test the pipeline
cat > /tmp/sample_audit_event.json << 'EOF'
{
    "event_timestamp": 1640995200000,
    "user_id": "test-user-123",
    "action": "create_object_instance",
    "resource_type": "contact",
    "resource_id": "contact-456",
    "audit_category": "create",
    "risk_level": "medium",
    "ip_address": "192.168.1.100",
    "user_agent": "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)",
    "session_id": "session-789",
    "correlation_id": "req-abc123",
    "service_name": "object-management-service",
    "endpoint": "/api/v1/objects/contact/instances",
    "response_code": 201,
    "duration_ms": 45,
    "old_values": null,
    "new_values": {
        "name": "John Doe",
        "email": "john.doe@example.com",
        "phone": "+1-555-0123"
    }
}
EOF

echo "Publishing sample audit event to test the pipeline..."
kafka-console-producer --bootstrap-server ${KAFKA_BROKER} --topic audit-events < /tmp/sample_audit_event.json

echo "Kafka topics initialization completed successfully!"
echo ""
echo "=== Topic Summary ==="
echo "Audit Topics:"
echo "  - audit-events (6 partitions, 30 days retention)"
echo "  - schema-changes (3 partitions, 1 year retention)"
echo "  - user-activities (6 partitions, 30 days retention)"
echo "  - system-events (3 partitions, 7 days retention)"
echo "  - security-events (3 partitions, 90 days retention)"
echo "  - data-modifications (6 partitions, 30 days retention)"
echo "  - api-access-logs (6 partitions, 7 days retention)"
echo "  - config-changes (3 partitions, 1 year retention)"
echo ""
echo "Consumer Groups:"
echo "  - logstash-audit-consumer"
echo "  - influxdb-sink-consumer"
echo "  - security-monitor-consumer"
echo "  - analytics-consumer"
echo "  - compliance-consumer"
echo ""
echo "=== Next Steps ==="
echo "1. Configure Kafka Connect with InfluxDB sink connector"
echo "2. Start Logstash with Kafka input configuration"
echo "3. Set up monitoring for topic lag and throughput"
echo "4. Configure alerting for failed message processing"
echo ""
echo "Kafka is ready for audit event streaming!"