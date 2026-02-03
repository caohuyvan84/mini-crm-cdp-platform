#!/bin/bash

# Keycloak Setup Script for Mini CRM/CDP Platform
# This script sets up Keycloak with PostgreSQL backend and configures the CRM realm

set -e

echo "🚀 Starting Keycloak setup for Mini CRM/CDP Platform..."

# Configuration variables
KEYCLOAK_ADMIN_USER="admin"
KEYCLOAK_ADMIN_PASSWORD="keycloak_admin_password_change_me"
KEYCLOAK_DB_USER="keycloak"
KEYCLOAK_DB_PASSWORD="keycloak_password_change_me"
KEYCLOAK_DB_NAME="keycloak"
POSTGRES_HOST="postgres-primary"
POSTGRES_PORT="5432"
KEYCLOAK_HOST="localhost"
KEYCLOAK_PORT="8080"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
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

# Function to wait for service to be ready
wait_for_service() {
    local host=$1
    local port=$2
    local service_name=$3
    local max_attempts=30
    local attempt=1

    print_status "Waiting for $service_name to be ready at $host:$port..."
    
    while [ $attempt -le $max_attempts ]; do
        if nc -z $host $port 2>/dev/null; then
            print_status "$service_name is ready!"
            return 0
        fi
        
        echo "Attempt $attempt/$max_attempts: $service_name not ready yet..."
        sleep 5
        attempt=$((attempt + 1))
    done
    
    print_error "$service_name failed to start within expected time"
    return 1
}

# Function to wait for Keycloak to be fully ready
wait_for_keycloak() {
    local max_attempts=30
    local attempt=1
    
    print_status "Waiting for Keycloak to be fully ready..."
    
    while [ $attempt -le $max_attempts ]; do
        if curl -f -s "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/health/ready" > /dev/null 2>&1; then
            print_status "Keycloak is ready!"
            return 0
        fi
        
        echo "Attempt $attempt/$max_attempts: Keycloak not ready yet..."
        sleep 10
        attempt=$((attempt + 1))
    done
    
    print_error "Keycloak failed to start within expected time"
    return 1
}

# Function to create Keycloak database
create_keycloak_database() {
    print_status "Creating Keycloak database..."
    
    # Wait for PostgreSQL to be ready
    wait_for_service $POSTGRES_HOST $POSTGRES_PORT "PostgreSQL"
    
    # Create database and user using the migration script
    docker exec mini-crm-postgres-primary psql -U crm_user -d mini_crm_cdp -f /docker-entrypoint-initdb.d/002_keycloak_database.sql
    
    print_status "Keycloak database created successfully"
}

# Function to start Keycloak container
start_keycloak() {
    print_status "Starting Keycloak container..."
    
    # Build and start Keycloak
    cd "$(dirname "$0")"
    docker-compose -f ../database/docker-compose.yml up -d keycloak
    
    # Wait for Keycloak to be ready
    wait_for_keycloak
    
    print_status "Keycloak started successfully"
}

# Function to verify Keycloak setup
verify_keycloak_setup() {
    print_status "Verifying Keycloak setup..."
    
    # Check if admin console is accessible
    if curl -f -s "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/" > /dev/null; then
        print_status "✅ Keycloak admin console is accessible"
    else
        print_error "❌ Keycloak admin console is not accessible"
        return 1
    fi
    
    # Check if CRM realm exists
    local realm_check=$(curl -s -o /dev/null -w "%{http_code}" \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/realms/crm")
    
    if [ "$realm_check" = "200" ]; then
        print_status "✅ CRM realm is accessible"
    else
        print_warning "⚠️  CRM realm may not be fully configured yet"
    fi
    
    print_status "Keycloak setup verification completed"
}

# Function to display connection information
display_connection_info() {
    echo ""
    echo "🎉 Keycloak setup completed successfully!"
    echo ""
    echo "📋 Connection Information:"
    echo "----------------------------------------"
    echo "Keycloak Admin Console: http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/"
    echo "Admin Username: $KEYCLOAK_ADMIN_USER"
    echo "Admin Password: $KEYCLOAK_ADMIN_PASSWORD"
    echo ""
    echo "CRM Realm: http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/realms/crm"
    echo "CRM Auth URL: http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/realms/crm/protocol/openid-connect/auth"
    echo "CRM Token URL: http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/realms/crm/protocol/openid-connect/token"
    echo ""
    echo "Database Connection:"
    echo "Host: $POSTGRES_HOST:$POSTGRES_PORT"
    echo "Database: $KEYCLOAK_DB_NAME"
    echo "Username: $KEYCLOAK_DB_USER"
    echo ""
    echo "📝 Test Users (password must be changed on first login):"
    echo "- admin@company.com / admin123!"
    echo "- manager@company.com / manager123!"
    echo "- user@company.com / user123!"
    echo ""
    echo "🔧 Next Steps:"
    echo "1. Configure external identity providers (Task 2.2)"
    echo "2. Set up custom themes and branding (Task 2.3)"
    echo "3. Configure microservices to use Keycloak authentication"
    echo ""
}

# Main execution
main() {
    print_status "Starting Keycloak deployment and configuration..."
    
    # Check if Docker is running
    if ! docker info > /dev/null 2>&1; then
        print_error "Docker is not running. Please start Docker and try again."
        exit 1
    fi
    
    # Create Keycloak database
    create_keycloak_database
    
    # Start Keycloak
    start_keycloak
    
    # Verify setup
    verify_keycloak_setup
    
    # Display connection information
    display_connection_info
    
    print_status "Keycloak setup completed successfully! 🎉"
}

# Run main function
main "$@"