#!/bin/bash

# Comprehensive Audit Logging Setup Script
# Sets up InfluxDB, Kafka, and audit event streaming pipeline for Mini CRM/CDP

set -e

echo "=========================================="
echo "Mini CRM/CDP Audit Logging Setup"
echo "=========================================="
echo ""

# Color codes for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

print_header() {
    echo -e "${BLUE}=== $1 ===${NC}"
}

# Check if Docker and Docker Compose are available
check_prerequisites() {
    print_header "Checking Prerequisites"
    
    if ! command -v docker &> /dev/null; then
        print_error "Docker is not installed or not in PATH"
        exit 1
    fi
    
    if ! command -v docker-compose &> /dev/null; then
        print_error "Docker Compose is not installed or not in PATH"
        exit 1
    fi
    
    print_status "Docker and Docker Compose are available"
}

# Start the infrastructure services
start_infrastructure() {
    print_header "Starting Infrastructure Services"
    
    print_status "Starting PostgreSQL, Redis, and Elasticsearch..."
    docker-compose up -d postgres-primary postgres-replica1 postgres-replica2 pgbouncer
    docker-compose up -d redis-node-1 redis-node-2 redis-node-3 redis-node-4 redis-node-5 redis-node-6
    docker-compose up -d redis-cluster-setup redis-sentinel-1 redis-sentinel-2 redis-sentinel-3
    docker-compose up -d elasticsearch-node-1 elasticsearch-node-2 elasticsearch-node-3 kibana
    
    print_status "Waiting for services to be healthy..."
    sleep 30
    
    # Check service health
    check_service_health "postgres-primary" "PostgreSQL Primary"
    check_service_health "redis-node-1" "Redis Cluster"
    check_service_health "elasticsearch-node-1" "Elasticsearch"
}

# Start Kafka and related services
start_kafka_services() {
    print_header "Starting Kafka Services"
    
    print_status "Starting Zookeeper and Kafka..."
    docker-compose up -d zookeeper
    sleep 10
    docker-compose up -d kafka
    sleep 20
    
    print_status "Starting Kafka Connect..."
    docker-compose up -d kafka-connect
    sleep 15
    
    check_service_health "kafka" "Kafka"
    check_service_health "kafka-connect" "Kafka Connect"
}

# Start InfluxDB
start_influxdb() {
    print_header "Starting InfluxDB"
    
    print_status "Starting InfluxDB..."
    docker-compose up -d influxdb
    sleep 20
    
    check_service_health "influxdb" "InfluxDB"
}

# Start Logstash with updated configuration
start_logstash() {
    print_header "Starting Logstash"
    
    print_status "Starting Logstash with Kafka and InfluxDB integration..."
    docker-compose up -d logstash
    sleep 15
    
    check_service_health "logstash" "Logstash"
}

# Check service health
check_service_health() {
    local service_name=$1
    local display_name=$2
    
    print_status "Checking health of ${display_name}..."
    
    local max_attempts=12
    local attempt=1
    
    while [ $attempt -le $max_attempts ]; do
        if docker-compose ps ${service_name} | grep -q "healthy\|Up"; then
            print_status "${display_name} is healthy"
            return 0
        fi
        
        print_warning "${display_name} not ready yet (attempt ${attempt}/${max_attempts})"
        sleep 10
        ((attempt++))
    done
    
    print_error "${display_name} failed to become healthy"
    return 1
}

# Initialize Kafka topics
initialize_kafka_topics() {
    print_header "Initializing Kafka Topics"
    
    print_status "Creating audit logging topics..."
    chmod +x ./init_kafka_topics.sh
    ./init_kafka_topics.sh
    
    print_status "Kafka topics created successfully"
}

# Initialize InfluxDB
initialize_influxdb() {
    print_header "Initializing InfluxDB"
    
    print_status "Setting up InfluxDB databases and retention policies..."
    chmod +x ./init_influxdb.sh
    ./init_influxdb.sh
    
    print_status "InfluxDB initialized successfully"
}

# Configure Kafka Connect
configure_kafka_connect() {
    print_header "Configuring Kafka Connect"
    
    print_status "Installing InfluxDB connector..."
    
    # Wait for Kafka Connect to be fully ready
    sleep 30
    
    # Check if connector is already installed
    if curl -s http://localhost:8083/connector-plugins | grep -q "InfluxDBSinkConnector"; then
        print_status "InfluxDB connector already installed"
    else
        print_warning "InfluxDB connector not found. Installing..."
        
        # Install InfluxDB connector (this would typically be done in the Dockerfile)
        docker-compose exec kafka-connect confluent-hub install --no-prompt confluentinc/kafka-connect-influxdb:latest
        
        # Restart Kafka Connect to load the new connector
        docker-compose restart kafka-connect
        sleep 30
    fi
    
    print_status "Creating InfluxDB sink connector..."
    
    # Create the InfluxDB sink connector
    curl -X POST http://localhost:8083/connectors \
        -H "Content-Type: application/json" \
        -d @./config/kafka-connect/influxdb-sink-connector.json
    
    print_status "Kafka Connect configured successfully"
}

# Validate the setup
validate_setup() {
    print_header "Validating Setup"
    
    print_status "Checking service connectivity..."
    
    # Check InfluxDB
    if curl -f http://localhost:8086/ping > /dev/null 2>&1; then
        print_status "InfluxDB is accessible"
    else
        print_error "InfluxDB is not accessible"
        return 1
    fi
    
    # Check Kafka
    if docker-compose exec kafka kafka-broker-api-versions --bootstrap-server localhost:29092 > /dev/null 2>&1; then
        print_status "Kafka is accessible"
    else
        print_error "Kafka is not accessible"
        return 1
    fi
    
    # Check Kafka Connect
    if curl -f http://localhost:8083/connectors > /dev/null 2>&1; then
        print_status "Kafka Connect is accessible"
    else
        print_error "Kafka Connect is not accessible"
        return 1
    fi
    
    # Check Logstash
    if curl -f http://localhost:9600/_node/stats > /dev/null 2>&1; then
        print_status "Logstash is accessible"
    else
        print_error "Logstash is not accessible"
        return 1
    fi
    
    print_status "All services are accessible"
}

# Test the audit pipeline
test_audit_pipeline() {
    print_header "Testing Audit Pipeline"
    
    print_status "Publishing test audit event to Kafka..."
    
    # Create test audit event
    cat > /tmp/test_audit_event.json << 'EOF'
{
    "event_timestamp": 1640995200000,
    "user_id": "test-user-setup",
    "action": "setup_test",
    "resource_type": "system",
    "resource_id": "audit-pipeline",
    "audit_category": "create",
    "risk_level": "low",
    "ip_address": "127.0.0.1",
    "user_agent": "Setup Script",
    "session_id": "setup-session",
    "correlation_id": "setup-test-123",
    "service_name": "setup-script",
    "endpoint": "/setup/test",
    "response_code": 200,
    "duration_ms": 10,
    "old_values": null,
    "new_values": {
        "status": "pipeline_test",
        "timestamp": "2024-01-01T00:00:00Z"
    }
}
EOF
    
    # Publish to Kafka
    docker-compose exec kafka kafka-console-producer \
        --bootstrap-server localhost:29092 \
        --topic audit-events < /tmp/test_audit_event.json
    
    print_status "Test event published to Kafka"
    
    # Wait for processing
    sleep 10
    
    print_status "Checking if event was processed by InfluxDB..."
    
    # Query InfluxDB to verify the event was stored
    # Note: This would require InfluxDB CLI to be available in the container
    print_status "Test audit event should appear in InfluxDB audit-logs bucket"
    print_status "You can verify this using the InfluxDB UI at http://localhost:8086"
}

# Generate configuration summary
generate_summary() {
    print_header "Setup Summary"
    
    echo ""
    echo "🎉 Audit Logging Setup Complete!"
    echo ""
    echo "Services Running:"
    echo "  📊 InfluxDB:      http://localhost:8086"
    echo "  🔄 Kafka:        localhost:9092"
    echo "  🔗 Kafka Connect: http://localhost:8083"
    echo "  📋 Logstash:     http://localhost:9600"
    echo "  🔍 Kibana:       http://localhost:5601"
    echo ""
    echo "Audit Topics Created:"
    echo "  • audit-events (main audit stream)"
    echo "  • schema-changes (schema modifications)"
    echo "  • user-activities (authentication/authorization)"
    echo "  • security-events (security-related events)"
    echo "  • data-modifications (CRUD operations)"
    echo "  • api-access-logs (API access logs)"
    echo ""
    echo "InfluxDB Buckets:"
    echo "  • audit-logs (default bucket)"
    echo "  • audit-logs-7y (7-year retention)"
    echo "  • performance-metrics (1-year retention)"
    echo "  • debug-logs (90-day retention)"
    echo ""
    echo "Next Steps:"
    echo "  1. Configure your applications to publish audit events to Kafka"
    echo "  2. Set up Grafana dashboards for audit log visualization"
    echo "  3. Configure alerting rules for security events"
    echo "  4. Review and adjust retention policies as needed"
    echo ""
    echo "Configuration files:"
    echo "  • InfluxDB tokens: /tmp/influxdb_tokens.env"
    echo "  • Kafka topics: Use 'docker-compose exec kafka kafka-topics --list'"
    echo ""
    print_status "Setup completed successfully!"
}

# Main execution flow
main() {
    print_header "Starting Audit Logging Setup"
    
    # Change to the database directory
    cd "$(dirname "$0")"
    
    check_prerequisites
    start_infrastructure
    start_kafka_services
    start_influxdb
    initialize_kafka_topics
    initialize_influxdb
    start_logstash
    configure_kafka_connect
    validate_setup
    test_audit_pipeline
    generate_summary
}

# Handle script interruption
trap 'print_error "Setup interrupted"; exit 1' INT TERM

# Run main function
main "$@"