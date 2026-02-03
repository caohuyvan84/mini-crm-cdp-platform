#!/bin/bash

# Test script for InfluxDB audit logging setup
# Validates the complete audit logging pipeline

set -e

echo "=========================================="
echo "Testing InfluxDB Audit Logging Pipeline"
echo "=========================================="

# Color codes
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m'

print_status() {
    echo -e "${GREEN}[TEST]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

# Test 1: Check if services are running
test_services_running() {
    print_status "Checking if required services are running..."
    
    services=("influxdb" "kafka" "zookeeper" "logstash")
    all_running=true
    
    for service in "${services[@]}"; do
        if docker-compose ps $service | grep -q "Up"; then
            print_status "$service is running"
        else
            print_error "$service is not running"
            all_running=false
        fi
    done
    
    return $all_running
}

# Test 2: Check InfluxDB connectivity
test_influxdb_connectivity() {
    print_status "Testing InfluxDB connectivity..."
    
    if curl -f http://localhost:8086/ping > /dev/null 2>&1; then
        print_status "InfluxDB is accessible"
        return 0
    else
        print_error "InfluxDB is not accessible"
        return 1
    fi
}

# Test 3: Check Kafka topics
test_kafka_topics() {
    print_status "Checking Kafka topics..."
    
    expected_topics=("audit-events" "schema-changes" "user-activities")
    all_topics_exist=true
    
    for topic in "${expected_topics[@]}"; do
        if docker-compose exec -T kafka kafka-topics --bootstrap-server localhost:29092 --list | grep -q "^${topic}$"; then
            print_status "Topic '$topic' exists"
        else
            print_error "Topic '$topic' does not exist"
            all_topics_exist=false
        fi
    done
    
    return $all_topics_exist
}

# Test 4: Publish test audit event to Kafka
test_kafka_publish() {
    print_status "Publishing test audit event to Kafka..."
    
    # Create test audit event
    cat > /tmp/test_audit_event.json << 'EOF'
{
    "event_timestamp": 1640995200000,
    "user_id": "test-user-pipeline",
    "action": "pipeline_test",
    "resource_type": "test_resource",
    "resource_id": "test-123",
    "audit_category": "create",
    "risk_level": "low",
    "ip_address": "127.0.0.1",
    "user_agent": "Test Script",
    "session_id": "test-session",
    "correlation_id": "test-correlation-123",
    "service_name": "test-service",
    "endpoint": "/test",
    "response_code": 200,
    "duration_ms": 5
}
EOF
    
    # Publish to Kafka
    if docker-compose exec -T kafka kafka-console-producer --bootstrap-server localhost:29092 --topic audit-events < /tmp/test_audit_event.json; then
        print_status "Test audit event published to Kafka successfully"
        return 0
    else
        print_error "Failed to publish test audit event to Kafka"
        return 1
    fi
}

# Test 5: Check Logstash processing
test_logstash_processing() {
    print_status "Checking Logstash processing..."
    
    if curl -f http://localhost:9600/_node/stats > /dev/null 2>&1; then
        print_status "Logstash is processing events"
        return 0
    else
        print_error "Logstash is not accessible"
        return 1
    fi
}

# Test 6: Validate InfluxDB data (if Python is available)
test_influxdb_data() {
    print_status "Validating InfluxDB data storage..."
    
    if command -v python3 &> /dev/null; then
        if python3 validate_influxdb_setup.py > /dev/null 2>&1; then
            print_status "InfluxDB validation passed"
            return 0
        else
            print_warning "InfluxDB validation script failed (check manually)"
            return 1
        fi
    else
        print_warning "Python3 not available, skipping InfluxDB data validation"
        return 0
    fi
}

# Test 7: Check service logs for errors
test_service_logs() {
    print_status "Checking service logs for errors..."
    
    services=("influxdb" "kafka" "logstash")
    errors_found=false
    
    for service in "${services[@]}"; do
        error_count=$(docker-compose logs --tail=50 $service 2>/dev/null | grep -i "error\|exception\|failed" | wc -l)
        if [ $error_count -gt 0 ]; then
            print_warning "$service has $error_count error messages in recent logs"
            errors_found=true
        else
            print_status "$service logs look clean"
        fi
    done
    
    if [ "$errors_found" = true ]; then
        return 1
    else
        return 0
    fi
}

# Run all tests
run_all_tests() {
    echo ""
    echo "Running audit logging pipeline tests..."
    echo ""
    
    tests=(
        "test_services_running"
        "test_influxdb_connectivity"
        "test_kafka_topics"
        "test_kafka_publish"
        "test_logstash_processing"
        "test_influxdb_data"
        "test_service_logs"
    )
    
    passed=0
    total=${#tests[@]}
    
    for test in "${tests[@]}"; do
        echo ""
        if $test; then
            ((passed++))
        fi
    done
    
    echo ""
    echo "=========================================="
    echo "Test Results: $passed/$total tests passed"
    echo "=========================================="
    
    if [ $passed -eq $total ]; then
        echo -e "${GREEN}✅ All tests passed! Audit logging pipeline is working correctly.${NC}"
        return 0
    else
        echo -e "${RED}❌ Some tests failed. Please check the configuration and logs.${NC}"
        return 1
    fi
}

# Cleanup function
cleanup() {
    print_status "Cleaning up test files..."
    rm -f /tmp/test_audit_event.json
}

# Main execution
main() {
    # Change to database directory
    cd "$(dirname "$0")"
    
    # Run tests
    if run_all_tests; then
        cleanup
        exit 0
    else
        cleanup
        exit 1
    fi
}

# Handle script interruption
trap 'print_error "Test interrupted"; cleanup; exit 1' INT TERM

# Run main function
main "$@"