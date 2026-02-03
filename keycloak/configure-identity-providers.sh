#!/bin/bash

# External Identity Providers Configuration Script
# This script configures LDAP, SAML, and OAuth identity providers for Keycloak

set -e

# Configuration variables
KEYCLOAK_HOST="localhost"
KEYCLOAK_PORT="8080"
KEYCLOAK_ADMIN_USER="admin"
KEYCLOAK_ADMIN_PASSWORD="keycloak_admin_password_change_me"
CRM_REALM="crm"

# Colors for output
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

print_step() {
    echo -e "${BLUE}[STEP]${NC} $1"
}

# Function to get admin access token
get_admin_token() {
    local response=$(curl -s -X POST \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/realms/master/protocol/openid-connect/token" \
        -H "Content-Type: application/x-www-form-urlencoded" \
        -d "username=$KEYCLOAK_ADMIN_USER" \
        -d "password=$KEYCLOAK_ADMIN_PASSWORD" \
        -d "grant_type=password" \
        -d "client_id=admin-cli")
    
    echo "$response" | grep -o '"access_token":"[^"]*' | cut -d'"' -f4
}

# Function to wait for Keycloak to be ready
wait_for_keycloak() {
    local max_attempts=30
    local attempt=1
    
    print_status "Waiting for Keycloak to be ready..."
    
    while [ $attempt -le $max_attempts ]; do
        if curl -f -s "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/health/ready" > /dev/null 2>&1; then
            print_status "Keycloak is ready!"
            return 0
        fi
        
        echo "Attempt $attempt/$max_attempts: Keycloak not ready yet..."
        sleep 5
        attempt=$((attempt + 1))
    done
    
    print_error "Keycloak failed to start within expected time"
    return 1
}

# Function to configure LDAP identity provider
configure_ldap_provider() {
    print_step "Configuring LDAP identity provider..."
    
    local admin_token=$1
    local config_file="identity-providers/ldap-config.json"
    
    if [ ! -f "$config_file" ]; then
        print_error "LDAP configuration file not found: $config_file"
        return 1
    fi
    
    # Create LDAP user federation
    local response=$(curl -s -X POST \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/realms/$CRM_REALM/components" \
        -H "Authorization: Bearer $admin_token" \
        -H "Content-Type: application/json" \
        -d @"$config_file")
    
    if [ $? -eq 0 ]; then
        print_status "✅ LDAP identity provider configured successfully"
        
        # Configure LDAP mappers
        configure_ldap_mappers "$admin_token"
    else
        print_error "❌ Failed to configure LDAP identity provider"
        return 1
    fi
}

# Function to configure LDAP mappers
configure_ldap_mappers() {
    print_step "Configuring LDAP attribute mappers..."
    
    local admin_token=$1
    local mappers_file="identity-providers/ldap-mappers.json"
    
    if [ ! -f "$mappers_file" ]; then
        print_error "LDAP mappers configuration file not found: $mappers_file"
        return 1
    fi
    
    # Get LDAP component ID
    local ldap_id=$(curl -s \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/realms/$CRM_REALM/components" \
        -H "Authorization: Bearer $admin_token" | \
        grep -o '"id":"[^"]*"[^}]*"providerId":"ldap"' | \
        head -1 | grep -o '"id":"[^"]*' | cut -d'"' -f4)
    
    if [ -z "$ldap_id" ]; then
        print_error "LDAP component not found"
        return 1
    fi
    
    # Configure each mapper
    local mappers=$(cat "$mappers_file")
    echo "$mappers" | jq -c '.[]' | while read mapper; do
        local mapper_name=$(echo "$mapper" | jq -r '.name')
        print_status "Configuring mapper: $mapper_name"
        
        # Add parent ID to mapper configuration
        local mapper_config=$(echo "$mapper" | jq --arg parent_id "$ldap_id" '. + {parentId: $parent_id}')
        
        curl -s -X POST \
            "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/realms/$CRM_REALM/components" \
            -H "Authorization: Bearer $admin_token" \
            -H "Content-Type: application/json" \
            -d "$mapper_config" > /dev/null
    done
    
    print_status "✅ LDAP mappers configured successfully"
}

# Function to configure SAML identity provider
configure_saml_provider() {
    print_step "Configuring SAML identity provider..."
    
    local admin_token=$1
    local config_file="identity-providers/saml-config.json"
    
    if [ ! -f "$config_file" ]; then
        print_error "SAML configuration file not found: $config_file"
        return 1
    fi
    
    local response=$(curl -s -X POST \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/realms/$CRM_REALM/identity-provider/instances" \
        -H "Authorization: Bearer $admin_token" \
        -H "Content-Type: application/json" \
        -d @"$config_file")
    
    if [ $? -eq 0 ]; then
        print_status "✅ SAML identity provider configured successfully"
    else
        print_error "❌ Failed to configure SAML identity provider"
        return 1
    fi
}

# Function to configure Google OAuth provider
configure_google_oauth() {
    print_step "Configuring Google OAuth identity provider..."
    
    local admin_token=$1
    local config_file="identity-providers/google-oauth-config.json"
    
    if [ ! -f "$config_file" ]; then
        print_error "Google OAuth configuration file not found: $config_file"
        return 1
    fi
    
    local response=$(curl -s -X POST \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/realms/$CRM_REALM/identity-provider/instances" \
        -H "Authorization: Bearer $admin_token" \
        -H "Content-Type: application/json" \
        -d @"$config_file")
    
    if [ $? -eq 0 ]; then
        print_status "✅ Google OAuth provider configured successfully"
    else
        print_error "❌ Failed to configure Google OAuth provider"
        return 1
    fi
}

# Function to configure Microsoft OAuth provider
configure_microsoft_oauth() {
    print_step "Configuring Microsoft OAuth identity provider..."
    
    local admin_token=$1
    local config_file="identity-providers/microsoft-oauth-config.json"
    
    if [ ! -f "$config_file" ]; then
        print_error "Microsoft OAuth configuration file not found: $config_file"
        return 1
    fi
    
    local response=$(curl -s -X POST \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/realms/$CRM_REALM/identity-provider/instances" \
        -H "Authorization: Bearer $admin_token" \
        -H "Content-Type: application/json" \
        -d @"$config_file")
    
    if [ $? -eq 0 ]; then
        print_status "✅ Microsoft OAuth provider configured successfully"
    else
        print_error "❌ Failed to configure Microsoft OAuth provider"
        return 1
    fi
}

# Function to test SSO flows
test_sso_flows() {
    print_step "Testing SSO flows..."
    
    local admin_token=$1
    
    # Get configured identity providers
    local providers=$(curl -s \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/realms/$CRM_REALM/identity-provider/instances" \
        -H "Authorization: Bearer $admin_token")
    
    echo "$providers" | jq -r '.[].alias' | while read provider_alias; do
        if [ -n "$provider_alias" ]; then
            print_status "Testing provider: $provider_alias"
            
            # Test provider endpoint
            local auth_url="http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/realms/$CRM_REALM/broker/$provider_alias/login"
            local status_code=$(curl -s -o /dev/null -w "%{http_code}" "$auth_url")
            
            if [ "$status_code" = "302" ] || [ "$status_code" = "200" ]; then
                print_status "✅ Provider $provider_alias is accessible"
            else
                print_warning "⚠️  Provider $provider_alias may not be properly configured (HTTP $status_code)"
            fi
        fi
    done
}

# Function to display configuration summary
display_configuration_summary() {
    local admin_token=$1
    
    echo ""
    echo "📋 Identity Providers Configuration Summary:"
    echo "=============================================="
    
    # Get configured providers
    local providers=$(curl -s \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/realms/$CRM_REALM/identity-provider/instances" \
        -H "Authorization: Bearer $admin_token")
    
    if [ "$(echo "$providers" | jq length)" -gt 0 ]; then
        echo "$providers" | jq -r '.[] | "- \(.displayName) (\(.alias)): \(if .enabled then "Enabled" else "Disabled" end)"'
    else
        echo "No identity providers configured"
    fi
    
    echo ""
    echo "🔗 SSO Login URLs:"
    echo "$providers" | jq -r '.[] | "- \(.displayName): http://'$KEYCLOAK_HOST':'$KEYCLOAK_PORT'/realms/'$CRM_REALM'/broker/\(.alias)/login"'
    
    echo ""
    echo "📝 Configuration Notes:"
    echo "- Update client IDs and secrets in the configuration files"
    echo "- Configure LDAP connection details for your environment"
    echo "- Test each provider with actual credentials"
    echo "- Configure attribute mappings as needed"
    echo ""
}

# Main execution
main() {
    print_status "Starting external identity providers configuration..."
    
    # Check if required tools are available
    if ! command -v curl &> /dev/null; then
        print_error "curl is required but not installed"
        exit 1
    fi
    
    if ! command -v jq &> /dev/null; then
        print_error "jq is required but not installed"
        exit 1
    fi
    
    # Wait for Keycloak to be ready
    wait_for_keycloak
    
    # Get admin token
    print_status "Authenticating with Keycloak..."
    local admin_token=$(get_admin_token)
    
    if [ -z "$admin_token" ] || [ "$admin_token" = "null" ]; then
        print_error "Failed to get admin token"
        exit 1
    fi
    
    print_status "Authentication successful"
    
    # Configure identity providers
    configure_ldap_provider "$admin_token" || print_warning "LDAP configuration failed"
    configure_saml_provider "$admin_token" || print_warning "SAML configuration failed"
    configure_google_oauth "$admin_token" || print_warning "Google OAuth configuration failed"
    configure_microsoft_oauth "$admin_token" || print_warning "Microsoft OAuth configuration failed"
    
    # Test SSO flows
    test_sso_flows "$admin_token"
    
    # Display summary
    display_configuration_summary "$admin_token"
    
    print_status "External identity providers configuration completed! 🎉"
}

# Change to script directory
cd "$(dirname "$0")"

# Run main function
main "$@"