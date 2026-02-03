#!/bin/bash

# Simple Elasticsearch Validation Script
# Tests basic Elasticsearch functionality without Python dependencies

set -e

echo "🔍 Simple Elasticsearch Validation"
echo "=================================="

# Configuration
ELASTICSEARCH_HOST="http://localhost:9200"
ELASTICSEARCH_USER="elastic"
ELASTICSEARCH_PASSWORD="elasticsearch_password_change_me"

# Function to test Elasticsearch connection
test_connection() {
    echo "🔌 Testing Elasticsearch connection..."
    
    if curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
        -f "$ELASTICSEARCH_HOST" > /dev/null 2>&1; then
        echo "✅ Connection successful"
        return 0
    else
        echo "❌ Connection failed - Elasticsearch may not be running"
        return 1
    fi
}

# Function to check cluster health
check_cluster_health() {
    echo "🏥 Checking cluster health..."
    
    local health_response
    health_response=$(curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
        -s "$ELASTICSEARCH_HOST/_cluster/health")
    
    local status
    status=$(echo "$health_response" | grep -o '"status":"[^"]*"' | cut -d'"' -f4)
    
    echo "   Cluster Status: $status"
    
    if [ "$status" = "green" ] || [ "$status" = "yellow" ]; then
        echo "✅ Cluster health check passed"
        return 0
    else
        echo "❌ Cluster health check failed"
        return 1
    fi
}

# Function to check indexes
check_indexes() {
    echo "📊 Checking indexes..."
    
    local indexes_response
    indexes_response=$(curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
        -s "$ELASTICSEARCH_HOST/_cat/indices?format=json")
    
    local required_indexes=(
        "object-schemas"
        "object-relationships"
        "object-instances-contact"
    )
    
    local all_exist=true
    for index in "${required_indexes[@]}"; do
        if echo "$indexes_response" | grep -q "\"index\":\"$index\""; then
            echo "   ✅ $index"
        else
            echo "   ❌ $index (missing)"
            all_exist=false
        fi
    done
    
    if [ "$all_exist" = true ]; then
        echo "✅ Index check passed"
        return 0
    else
        echo "❌ Some indexes are missing"
        return 1
    fi
}

# Function to test basic search
test_search() {
    echo "🔍 Testing basic search functionality..."
    
    # Create a test document
    local test_doc='{
        "id": "test-001",
        "object_type": "contact",
        "parsed_data": {
            "name": "Test User",
            "email": "test@example.com"
        },
        "searchable_text": "Test User test@example.com"
    }'
    
    # Index test document
    echo "   📝 Creating test document..."
    if curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
        -X PUT "$ELASTICSEARCH_HOST/object-instances-contact/_doc/test-001" \
        -H "Content-Type: application/json" \
        -d "$test_doc" \
        -s > /dev/null; then
        echo "   ✅ Test document created"
    else
        echo "   ❌ Failed to create test document"
        return 1
    fi
    
    # Wait for indexing
    sleep 2
    
    # Refresh index
    curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
        -X POST "$ELASTICSEARCH_HOST/object-instances-contact/_refresh" \
        -s > /dev/null
    
    # Test search
    echo "   🔍 Testing search query..."
    local search_query='{"query":{"match":{"searchable_text":"Test"}}}'
    local search_response
    search_response=$(curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
        -X POST "$ELASTICSEARCH_HOST/object-instances-contact/_search" \
        -H "Content-Type: application/json" \
        -d "$search_query" \
        -s)
    
    if echo "$search_response" | grep -q '"total":{"value":[1-9]'; then
        echo "   ✅ Search test passed"
        
        # Clean up test document
        curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
            -X DELETE "$ELASTICSEARCH_HOST/object-instances-contact/_doc/test-001" \
            -s > /dev/null
        echo "   🧹 Test document cleaned up"
        
        return 0
    else
        echo "   ❌ Search test failed"
        return 1
    fi
}

# Function to check services status
check_services() {
    echo "🐳 Checking Docker services..."
    
    local services=(
        "mini-crm-elasticsearch-node-1"
        "mini-crm-kibana"
        "mini-crm-logstash"
    )
    
    local all_running=true
    for service in "${services[@]}"; do
        if docker ps --format "table {{.Names}}" | grep -q "$service"; then
            echo "   ✅ $service"
        else
            echo "   ❌ $service (not running)"
            all_running=false
        fi
    done
    
    if [ "$all_running" = true ]; then
        echo "✅ All services are running"
        return 0
    else
        echo "❌ Some services are not running"
        return 1
    fi
}

# Main validation function
main() {
    local tests=(
        "check_services"
        "test_connection"
        "check_cluster_health"
        "check_indexes"
        "test_search"
    )
    
    local passed=0
    local total=${#tests[@]}
    
    for test in "${tests[@]}"; do
        echo ""
        if $test; then
            ((passed++))
        fi
    done
    
    echo ""
    echo "=================================="
    echo "📊 Validation Summary"
    echo "=================================="
    echo "Passed: $passed/$total tests"
    
    if [ $passed -eq $total ]; then
        echo "🎉 All validation tests passed!"
        echo ""
        echo "📊 Elasticsearch is ready for use:"
        echo "   API: $ELASTICSEARCH_HOST"
        echo "   Kibana: http://localhost:5601"
        echo "   Username: $ELASTICSEARCH_USER"
        echo ""
        return 0
    else
        echo "⚠️  Some validation tests failed."
        echo "   Please check the configuration and try again."
        echo ""
        return 1
    fi
}

# Run validation
main "$@"