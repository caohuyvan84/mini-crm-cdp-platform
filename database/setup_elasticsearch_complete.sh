#!/bin/bash

# Mini CRM/CDP Platform - Complete Elasticsearch Setup Script
# Orchestrates the entire Elasticsearch cluster setup with PostgreSQL synchronization

set -e

echo "🚀 Starting Complete Elasticsearch Setup for Mini CRM/CDP Platform"
echo "=================================================================="

# Configuration
SCRIPT_DIR="$(dirname "$0")"
COMPOSE_FILE="$SCRIPT_DIR/docker-compose.yml"

# Function to check if a service is healthy
check_service_health() {
    local service_name=$1
    local max_attempts=30
    local attempt=1
    
    echo "⏳ Waiting for $service_name to be healthy..."
    
    while [ $attempt -le $max_attempts ]; do
        if docker-compose -f "$COMPOSE_FILE" ps "$service_name" | grep -q "healthy"; then
            echo "✅ $service_name is healthy"
            return 0
        fi
        
        echo "   Attempt $attempt/$max_attempts - waiting for $service_name..."
        sleep 10
        attempt=$((attempt + 1))
    done
    
    echo "❌ $service_name failed to become healthy after $max_attempts attempts"
    return 1
}

# Function to build custom Logstash image
build_logstash_image() {
    echo "🔨 Building custom Logstash image with PostgreSQL JDBC driver..."
    
    cd "$SCRIPT_DIR"
    docker build -f Dockerfile.logstash -t mini-crm-logstash:latest .
    
    if [ $? -eq 0 ]; then
        echo "✅ Custom Logstash image built successfully"
    else
        echo "❌ Failed to build custom Logstash image"
        exit 1
    fi
}

# Function to start services in order
start_services() {
    echo "🚀 Starting services in dependency order..."
    
    # Start PostgreSQL first
    echo "📊 Starting PostgreSQL services..."
    docker-compose -f "$COMPOSE_FILE" up -d postgres-primary
    check_service_health "postgres-primary"
    
    # Start PostgreSQL replicas
    docker-compose -f "$COMPOSE_FILE" up -d postgres-replica1 postgres-replica2
    
    # Start PgBouncer
    docker-compose -f "$COMPOSE_FILE" up -d pgbouncer
    
    # Start Elasticsearch cluster
    echo "🔍 Starting Elasticsearch cluster..."
    docker-compose -f "$COMPOSE_FILE" up -d elasticsearch-node-1 elasticsearch-node-2 elasticsearch-node-3
    check_service_health "elasticsearch-node-1"
    check_service_health "elasticsearch-node-2"
    check_service_health "elasticsearch-node-3"
    
    # Start Kibana
    echo "📊 Starting Kibana..."
    docker-compose -f "$COMPOSE_FILE" up -d kibana
    check_service_health "kibana"
    
    # Start Logstash
    echo "🔄 Starting Logstash..."
    docker-compose -f "$COMPOSE_FILE" up -d logstash
    check_service_health "logstash"
    
    echo "✅ All services started successfully"
}

# Function to initialize Elasticsearch
initialize_elasticsearch() {
    echo "⚙️  Initializing Elasticsearch configuration..."
    
    # Make sure the initialization script is executable
    chmod +x "$SCRIPT_DIR/init_elasticsearch.sh"
    
    # Run the initialization script
    "$SCRIPT_DIR/init_elasticsearch.sh"
    
    if [ $? -eq 0 ]; then
        echo "✅ Elasticsearch initialization completed"
    else
        echo "❌ Elasticsearch initialization failed"
        exit 1
    fi
}

# Function to validate the setup
validate_setup() {
    echo "🔍 Validating Elasticsearch setup..."
    
    # Try simple validation first (no dependencies required)
    if [ -f "$SCRIPT_DIR/validate_elasticsearch_simple.sh" ]; then
        echo "   Running simple validation..."
        chmod +x "$SCRIPT_DIR/validate_elasticsearch_simple.sh"
        "$SCRIPT_DIR/validate_elasticsearch_simple.sh"
    fi
    
    # Try comprehensive Python validation if dependencies are available
    if command -v python3 &> /dev/null; then
        echo "   Checking Python dependencies..."
        if python3 -c "import requests" 2>/dev/null; then
            echo "   Running comprehensive validation..."
            python3 "$SCRIPT_DIR/validate_elasticsearch_setup.py"
        else
            echo "   ⚠️  Python 'requests' module not found"
            echo "   Install with: pip3 install -r requirements.txt"
            echo "   Using simple validation instead"
        fi
    elif command -v python &> /dev/null; then
        if python -c "import requests" 2>/dev/null; then
            echo "   Running comprehensive validation..."
            python "$SCRIPT_DIR/validate_elasticsearch_setup.py"
        else
            echo "   ⚠️  Python 'requests' module not found"
            echo "   Install with: pip install -r requirements.txt"
            echo "   Using simple validation instead"
        fi
    else
        echo "   ⚠️  Python not found, using simple validation only"
    fi
}

# Function to display connection information
display_connection_info() {
    echo ""
    echo "🎉 Elasticsearch Setup Complete!"
    echo "================================"
    echo ""
    echo "📊 Service Endpoints:"
    echo "   Elasticsearch API: http://localhost:9200"
    echo "   Kibana Dashboard:  http://localhost:5601"
    echo "   Logstash API:      http://localhost:9600"
    echo ""
    echo "🔐 Credentials:"
    echo "   Username: elastic"
    echo "   Password: elasticsearch_password_change_me"
    echo ""
    echo "📋 Available Indexes:"
    echo "   - object-schemas"
    echo "   - object-relationships"
    echo "   - object-instances-contact"
    echo "   - object-instances-lead"
    echo "   - object-instances-opportunity"
    echo "   - object-instances-account"
    echo "   - object-instances-ticket"
    echo ""
    echo "🔍 Search Aliases:"
    echo "   - all-object-instances (searches across all object instance indexes)"
    echo ""
    echo "📝 Next Steps:"
    echo "   1. Configure your application to use Elasticsearch for search"
    echo "   2. Monitor cluster health via Kibana"
    echo "   3. Test search functionality with sample data"
    echo "   4. Set up monitoring and alerting"
}

# Main execution flow
main() {
    echo "Starting setup process..."
    
    # Check if Docker and Docker Compose are available
    if ! command -v docker &> /dev/null; then
        echo "❌ Docker is not installed or not in PATH"
        exit 1
    fi
    
    if ! command -v docker-compose &> /dev/null; then
        echo "❌ Docker Compose is not installed or not in PATH"
        exit 1
    fi
    
    # Build custom Logstash image
    build_logstash_image
    
    # Start services
    start_services
    
    # Wait a bit for services to fully initialize
    echo "⏳ Waiting for services to fully initialize..."
    sleep 30
    
    # Initialize Elasticsearch
    initialize_elasticsearch
    
    # Validate setup
    validate_setup
    
    # Display connection information
    display_connection_info
    
    echo ""
    echo "✅ Complete Elasticsearch setup finished successfully!"
}

# Handle script interruption
trap 'echo "❌ Setup interrupted"; exit 1' INT TERM

# Run main function
main "$@"