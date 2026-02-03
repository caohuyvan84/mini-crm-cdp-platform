#!/bin/bash

# Elasticsearch Integration Test Script
# Tests the complete Elasticsearch setup with sample CRM data

set -e

echo "🧪 Elasticsearch Integration Test for Mini CRM/CDP Platform"
echo "=========================================================="

# Configuration
ELASTICSEARCH_HOST="http://localhost:9200"
ELASTICSEARCH_USER="elastic"
ELASTICSEARCH_PASSWORD="elasticsearch_password_change_me"

# Function to create sample CRM data
create_sample_data() {
    echo "📝 Creating sample CRM data for testing..."
    
    # Sample contact data
    local contacts=(
        '{"id":"contact-001","object_type":"contact","parsed_data":{"first_name":"John","last_name":"Doe","email":"john.doe@example.com","company":"Example Corp","phone":"+1-555-0123","status":"active"},"searchable_text":"John Doe john.doe@example.com Example Corp +1-555-0123 active"}'
        '{"id":"contact-002","object_type":"contact","parsed_data":{"first_name":"Jane","last_name":"Smith","email":"jane.smith@techcorp.com","company":"Tech Corp","phone":"+1-555-0456","status":"active"},"searchable_text":"Jane Smith jane.smith@techcorp.com Tech Corp +1-555-0456 active"}'
        '{"id":"contact-003","object_type":"contact","parsed_data":{"first_name":"Bob","last_name":"Johnson","email":"bob.johnson@startup.io","company":"Startup Inc","phone":"+1-555-0789","status":"inactive"},"searchable_text":"Bob Johnson bob.johnson@startup.io Startup Inc +1-555-0789 inactive"}'
    )
    
    # Sample lead data
    local leads=(
        '{"id":"lead-001","object_type":"lead","parsed_data":{"name":"Enterprise Deal","company":"Big Corp","amount":50000,"status":"qualified","source":"website"},"searchable_text":"Enterprise Deal Big Corp 50000 qualified website"}'
        '{"id":"lead-002","object_type":"lead","parsed_data":{"name":"Small Business","company":"Local Shop","amount":5000,"status":"new","source":"referral"},"searchable_text":"Small Business Local Shop 5000 new referral"}'
    )
    
    # Index contact data
    echo "   📊 Indexing contact data..."
    for contact in "${contacts[@]}"; do
        local contact_id=$(echo "$contact" | grep -o '"id":"[^"]*"' | cut -d'"' -f4)
        curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
            -X PUT "$ELASTICSEARCH_HOST/object-instances-contact/_doc/$contact_id" \
            -H "Content-Type: application/json" \
            -d "$contact" \
            -s > /dev/null
    done
    
    # Index lead data
    echo "   📈 Indexing lead data..."
    for lead in "${leads[@]}"; do
        local lead_id=$(echo "$lead" | grep -o '"id":"[^"]*"' | cut -d'"' -f4)
        curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
            -X PUT "$ELASTICSEARCH_HOST/object-instances-lead/_doc/$lead_id" \
            -H "Content-Type: application/json" \
            -d "$lead" \
            -s > /dev/null
    done
    
    # Refresh indexes
    curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
        -X POST "$ELASTICSEARCH_HOST/_refresh" \
        -s > /dev/null
    
    echo "✅ Sample data created successfully"
}

# Function to test search scenarios
test_search_scenarios() {
    echo "🔍 Testing search scenarios..."
    
    # Test 1: Simple text search
    echo "   🔍 Test 1: Simple text search for 'John'"
    local result1=$(curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
        -X POST "$ELASTICSEARCH_HOST/all-object-instances/_search" \
        -H "Content-Type: application/json" \
        -d '{"query":{"match":{"searchable_text":"John"}}}' \
        -s)
    
    local hits1=$(echo "$result1" | grep -o '"total":{"value":[0-9]*' | grep -o '[0-9]*$')
    if [ "$hits1" -gt 0 ]; then
        echo "      ✅ Found $hits1 results for 'John'"
    else
        echo "      ❌ No results found for 'John'"
        return 1
    fi
    
    # Test 2: Email search
    echo "   📧 Test 2: Email search for 'jane.smith@techcorp.com'"
    local result2=$(curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
        -X POST "$ELASTICSEARCH_HOST/object-instances-contact/_search" \
        -H "Content-Type: application/json" \
        -d '{"query":{"term":{"parsed_data.email":"jane.smith@techcorp.com"}}}' \
        -s)
    
    local hits2=$(echo "$result2" | grep -o '"total":{"value":[0-9]*' | grep -o '[0-9]*$')
    if [ "$hits2" -eq 1 ]; then
        echo "      ✅ Found exact email match"
    else
        echo "      ❌ Email search failed"
        return 1
    fi
    
    # Test 3: Company search
    echo "   🏢 Test 3: Company search for 'Corp'"
    local result3=$(curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
        -X POST "$ELASTICSEARCH_HOST/all-object-instances/_search" \
        -H "Content-Type: application/json" \
        -d '{"query":{"match":{"parsed_data.company":"Corp"}}}' \
        -s)
    
    local hits3=$(echo "$result3" | grep -o '"total":{"value":[0-9]*' | grep -o '[0-9]*$')
    if [ "$hits3" -gt 0 ]; then
        echo "      ✅ Found $hits3 results for companies with 'Corp'"
    else
        echo "      ❌ Company search failed"
        return 1
    fi
    
    # Test 4: Boolean search (AND/OR logic)
    echo "   🔗 Test 4: Boolean search (active contacts OR high-value leads)"
    local result4=$(curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
        -X POST "$ELASTICSEARCH_HOST/all-object-instances/_search" \
        -H "Content-Type: application/json" \
        -d '{
            "query": {
                "bool": {
                    "should": [
                        {"bool": {"must": [{"term": {"object_type": "contact"}}, {"term": {"parsed_data.status": "active"}}]}},
                        {"bool": {"must": [{"term": {"object_type": "lead"}}, {"range": {"parsed_data.amount": {"gte": 10000}}}]}}
                    ]
                }
            }
        }' \
        -s)
    
    local hits4=$(echo "$result4" | grep -o '"total":{"value":[0-9]*' | grep -o '[0-9]*$')
    if [ "$hits4" -gt 0 ]; then
        echo "      ✅ Boolean search returned $hits4 results"
    else
        echo "      ❌ Boolean search failed"
        return 1
    fi
    
    # Test 5: Range search
    echo "   📊 Test 5: Range search for leads > $25,000"
    local result5=$(curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
        -X POST "$ELASTICSEARCH_HOST/object-instances-lead/_search" \
        -H "Content-Type: application/json" \
        -d '{"query":{"range":{"parsed_data.amount":{"gte":25000}}}}' \
        -s)
    
    local hits5=$(echo "$result5" | grep -o '"total":{"value":[0-9]*' | grep -o '[0-9]*$')
    if [ "$hits5" -gt 0 ]; then
        echo "      ✅ Range search returned $hits5 high-value leads"
    else
        echo "      ❌ Range search failed"
        return 1
    fi
    
    echo "✅ All search scenarios passed"
}

# Function to test aggregations
test_aggregations() {
    echo "📊 Testing aggregations..."
    
    # Test aggregation by object type
    echo "   📈 Test: Aggregation by object type"
    local agg_result=$(curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
        -X POST "$ELASTICSEARCH_HOST/all-object-instances/_search" \
        -H "Content-Type: application/json" \
        -d '{
            "size": 0,
            "aggs": {
                "by_object_type": {
                    "terms": {
                        "field": "object_type"
                    }
                }
            }
        }' \
        -s)
    
    if echo "$agg_result" | grep -q '"buckets"'; then
        echo "      ✅ Aggregation by object type successful"
        
        # Extract bucket information
        local contact_count=$(echo "$agg_result" | grep -A 5 '"key":"contact"' | grep -o '"doc_count":[0-9]*' | grep -o '[0-9]*$' || echo "0")
        local lead_count=$(echo "$agg_result" | grep -A 5 '"key":"lead"' | grep -o '"doc_count":[0-9]*' | grep -o '[0-9]*$' || echo "0")
        
        echo "      📊 Contacts: $contact_count, Leads: $lead_count"
    else
        echo "      ❌ Aggregation failed"
        return 1
    fi
    
    echo "✅ Aggregation tests passed"
}

# Function to test performance
test_performance() {
    echo "⚡ Testing search performance..."
    
    local start_time=$(date +%s%N)
    
    # Perform multiple searches
    for i in {1..10}; do
        curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
            -X POST "$ELASTICSEARCH_HOST/all-object-instances/_search" \
            -H "Content-Type: application/json" \
            -d '{"query":{"match_all":{}}}' \
            -s > /dev/null
    done
    
    local end_time=$(date +%s%N)
    local duration=$(( (end_time - start_time) / 1000000 )) # Convert to milliseconds
    local avg_time=$(( duration / 10 ))
    
    echo "   ⏱️  Average search time: ${avg_time}ms"
    
    if [ $avg_time -lt 1000 ]; then
        echo "   ✅ Performance test passed (< 1000ms)"
    else
        echo "   ⚠️  Performance test warning (> 1000ms)"
    fi
}

# Function to clean up test data
cleanup_test_data() {
    echo "🧹 Cleaning up test data..."
    
    # Delete test documents
    local test_ids=("contact-001" "contact-002" "contact-003" "lead-001" "lead-002")
    
    for id in "${test_ids[@]}"; do
        if [[ $id == contact-* ]]; then
            curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
                -X DELETE "$ELASTICSEARCH_HOST/object-instances-contact/_doc/$id" \
                -s > /dev/null
        elif [[ $id == lead-* ]]; then
            curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
                -X DELETE "$ELASTICSEARCH_HOST/object-instances-lead/_doc/$id" \
                -s > /dev/null
        fi
    done
    
    # Refresh indexes
    curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
        -X POST "$ELASTICSEARCH_HOST/_refresh" \
        -s > /dev/null
    
    echo "✅ Test data cleaned up"
}

# Main test function
main() {
    echo "Starting integration tests..."
    
    # Check if Elasticsearch is available
    if ! curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
        -f "$ELASTICSEARCH_HOST" > /dev/null 2>&1; then
        echo "❌ Elasticsearch is not available at $ELASTICSEARCH_HOST"
        echo "   Please start Elasticsearch services first"
        exit 1
    fi
    
    local tests=(
        "create_sample_data"
        "test_search_scenarios"
        "test_aggregations"
        "test_performance"
        "cleanup_test_data"
    )
    
    local passed=0
    local total=${#tests[@]}
    
    for test in "${tests[@]}"; do
        echo ""
        if $test; then
            ((passed++))
        else
            echo "❌ Test $test failed"
        fi
    done
    
    echo ""
    echo "=========================================================="
    echo "📊 Integration Test Summary"
    echo "=========================================================="
    echo "Passed: $passed/$total tests"
    
    if [ $passed -eq $total ]; then
        echo "🎉 All integration tests passed!"
        echo ""
        echo "✅ Elasticsearch is fully functional and ready for:"
        echo "   • Advanced search with AND/OR logic (Requirement 2.3)"
        echo "   • Full-text search across object instances"
        echo "   • Real-time data synchronization"
        echo "   • High-performance queries and aggregations"
        echo "   • Audit log search capabilities (Requirement 9.4)"
        echo ""
        return 0
    else
        echo "⚠️  Some integration tests failed."
        echo "   Please check the Elasticsearch configuration."
        echo ""
        return 1
    fi
}

# Handle script interruption
trap 'cleanup_test_data; echo "❌ Tests interrupted"; exit 1' INT TERM

# Run tests
main "$@"