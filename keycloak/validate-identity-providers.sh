#!/bin/bash

# Identity Providers Validation Script
# This script validates external identity provider configurations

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

print_test() {
    echo -e "${BLUE}[TEST]${NC} $1"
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

# Function to test identity provider endpoint
test_provider_endpoint() {
    local provider_alias=$1
    local provider_name=$2
    
    print_test "Testing $provider_name endpoint..."
    
    local auth_url="http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/realms/$CRM_REALM/broker/$provider_alias/login"
    local status_code=$(curl -s -o /dev/null -w "%{http_code}" "$auth_url")
    
    case $status_code in
        200|302)
            print_status "✅ $provider_name endpoint is accessible (HTTP $status_code)"
            return 0
            ;;
        404)
            print_error "❌ $provider_name not configured (HTTP $status_code)"
            return 1
            ;;
        *)
            print_warning "⚠️  $provider_name endpoint returned HTTP $status_code"
            return 1
            ;;
    esac
}

# Function to test LDAP configuration
test_ldap_configuration() {
    print_test "Testing LDAP configuration..."
    
    local admin_token=$1
    
    # Get LDAP components
    local ldap_components=$(curl -s \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/realms/$CRM_REALM/components?type=org.keycloak.storage.UserStorageProvider" \
        -H "Authorization: Bearer $admin_token")
    
    local ldap_count=$(echo "$ldap_components" | jq length 2>/dev/null || echo "0")
    
    if [ "$ldap_count" -gt 0 ]; then
        print_status "✅ LDAP user federation configured ($ldap_count provider(s))"
        
        # Test LDAP connection for each provider
        echo "$ldap_components" | jq -r '.[].id' 2>/dev/null | while read component_id; do
            if [ -n "$component_id" ]; then
                print_test "Testing LDAP connection for component: $component_id"
                
                # Test LDAP connection
                local test_result=$(curl -s -X POST \
                    "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/realms/$CRM_REALM/user-storage/$component_id/test-connection" \
                    -H "Authorization: Bearer $admin_token")
                
                if echo "$test_result" | grep -q "success" 2>/dev/null; then
                    print_status "✅ LDAP connection test successful"
                else
                    print_warning "⚠️  LDAP connection test may have failed"
                fi
            fi
        done
        
        return 0
    else
        print_warning "⚠️  No LDAP user federation configured"
        return 1
    fi
}

# Function to test SAML configuration
test_saml_configuration() {
    print_test "Testing SAML configuration..."
    
    local admin_token=$1
    
    # Get SAML identity providers
    local saml_providers=$(curl -s \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/realms/$CRM_REALM/identity-provider/instances" \
        -H "Authorization: Bearer $admin_token" | \
        jq '[.[] | select(.providerId == "saml")]' 2>/dev/null)
    
    local saml_count=$(echo "$saml_providers" | jq length 2>/dev/null || echo "0")
    
    if [ "$saml_count" -gt 0 ]; then
        print_status "✅ SAML identity provider(s) configured ($saml_count provider(s))"
        
        # Test each SAML provider
        echo "$saml_providers" | jq -r '.[].alias' 2>/dev/null | while read provider_alias; do
            if [ -n "$provider_alias" ]; then
                test_provider_endpoint "$provider_alias" "SAML ($provider_alias)"
                
                # Test SAML metadata endpoint
                local metadata_url="http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/realms/$CRM_REALM/broker/$provider_alias/endpoint/descriptor"
                local metadata_status=$(curl -s -o /dev/null -w "%{http_code}" "$metadata_url")
                
                if [ "$metadata_status" = "200" ]; then
                    print_status "✅ SAML metadata endpoint accessible"
                else
                    print_warning "⚠️  SAML metadata endpoint not accessible (HTTP $metadata_status)"
                fi
            fi
        done
        
        return 0
    else
        print_warning "⚠️  No SAML identity providers configured"
        return 1
    fi
}

# Function to test OAuth providers
test_oauth_configuration() {
    print_test "Testing OAuth providers configuration..."
    
    local admin_token=$1
    
    # Get OAuth identity providers
    local oauth_providers=$(curl -s \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/realms/$CRM_REALM/identity-provider/instances" \
        -H "Authorization: Bearer $admin_token" | \
        jq '[.[] | select(.providerId == "google" or .providerId == "microsoft")]' 2>/dev/null)
    
    local oauth_count=$(echo "$oauth_providers" | jq length 2>/dev/null || echo "0")
    
    if [ "$oauth_count" -gt 0 ]; then
        print_status "✅ OAuth identity provider(s) configured ($oauth_count provider(s))"
        
        # Test each OAuth provider
        echo "$oauth_providers" | jq -r '.[] | "\(.alias)|\(.providerId)|\(.displayName)"' 2>/dev/null | while IFS='|' read alias provider_id display_name; do
            if [ -n "$alias" ]; then
                test_provider_endpoint "$alias" "$display_name"
                
                # Check if client credentials are configured
                local config=$(echo "$oauth_providers" | jq -r ".[] | select(.alias == \"$alias\") | .config.clientId[0]" 2>/dev/null)
                
                if [ -n "$config" ] && [ "$config" != "null" ] && [ "$config" != "your-google-client-id.apps.googleusercontent.com" ] && [ "$config" != "your-microsoft-application-id" ]; then
                    print_status "✅ $display_name client credentials configured"
                else
                    print_warning "⚠️  $display_name client credentials need to be updated"
                fi
            fi
        done
        
        return 0
    else
        print_warning "⚠️  No OAuth identity providers configured"
        return 1
    fi
}

# Function to test identity provider mappers
test_identity_provider_mappers() {
    print_test "Testing identity provider mappers..."
    
    local admin_token=$1
    
    # Get all identity providers
    local providers=$(curl -s \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/realms/$CRM_REALM/identity-provider/instances" \
        -H "Authorization: Bearer $admin_token")
    
    local total_mappers=0
    
    echo "$providers" | jq -r '.[].alias' 2>/dev/null | while read provider_alias; do
        if [ -n "$provider_alias" ]; then
            local mappers=$(curl -s \
                "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/realms/$CRM_REALM/identity-provider/instances/$provider_alias/mappers" \
                -H "Authorization: Bearer $admin_token")
            
            local mapper_count=$(echo "$mappers" | jq length 2>/dev/null || echo "0")
            total_mappers=$((total_mappers + mapper_count))
            
            if [ "$mapper_count" -gt 0 ]; then
                print_status "✅ $provider_alias has $mapper_count mapper(s) configured"
            else
                print_warning "⚠️  $provider_alias has no mappers configured"
            fi
        fi
    done
    
    if [ "$total_mappers" -gt 0 ]; then
        print_status "✅ Total identity provider mappers: $total_mappers"
        return 0
    else
        print_warning "⚠️  No identity provider mappers configured"
        return 1
    fi
}

# Function to test first broker login flow
test_first_broker_login_flow() {
    print_test "Testing first broker login flow configuration..."
    
    local admin_token=$1
    
    # Get authentication flows
    local flows=$(curl -s \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/realms/$CRM_REALM/authentication/flows" \
        -H "Authorization: Bearer $admin_token")
    
    local first_broker_flow=$(echo "$flows" | jq -r '.[] | select(.alias == "first broker login") | .alias' 2>/dev/null)
    
    if [ "$first_broker_flow" = "first broker login" ]; then
        print_status "✅ First broker login flow is configured"
        return 0
    else
        print_error "❌ First broker login flow not found"
        return 1
    fi
}

# Function to display identity providers summary
display_identity_providers_summary() {
    local admin_token=$1
    
    echo ""
    echo "📋 Identity Providers Summary:"
    echo "=============================="
    
    # Get all identity providers
    local providers=$(curl -s \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/realms/$CRM_REALM/identity-provider/instances" \
        -H "Authorization: Bearer $admin_token")
    
    local provider_count=$(echo "$providers" | jq length 2>/dev/null || echo "0")
    
    if [ "$provider_count" -gt 0 ]; then
        echo "Configured Identity Providers:"
        echo "$providers" | jq -r '.[] | "- \(.displayName) (\(.providerId)): \(if .enabled then "✅ Enabled" else "❌ Disabled" end)"' 2>/dev/null
    else
        echo "No identity providers configured"
    fi
    
    # Get LDAP user federation
    local ldap_components=$(curl -s \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/realms/$CRM_REALM/components?type=org.keycloak.storage.UserStorageProvider" \
        -H "Authorization: Bearer $admin_token")
    
    local ldap_count=$(echo "$ldap_components" | jq length 2>/dev/null || echo "0")
    
    if [ "$ldap_count" -gt 0 ]; then
        echo ""
        echo "LDAP User Federation:"
        echo "$ldap_components" | jq -r '.[] | "- \(.name): \(if .config.enabled[0] == "true" then "✅ Enabled" else "❌ Disabled" end)"' 2>/dev/null
    fi
    
    echo ""
    echo "🔗 SSO Login URLs:"
    if [ "$provider_count" -gt 0 ]; then
        echo "$providers" | jq -r '.[] | "- \(.displayName): http://'$KEYCLOAK_HOST':'$KEYCLOAK_PORT'/realms/'$CRM_REALM'/broker/\(.alias)/login"' 2>/dev/null
    else
        echo "No SSO URLs available"
    fi
    
    echo ""
}

# Function to display test results summary
display_test_summary() {
    local total_tests=$1
    local passed_tests=$2
    local failed_tests=$((total_tests - passed_tests))
    
    echo ""
    echo "📊 Identity Providers Test Results:"
    echo "=================================="
    echo "Total Tests: $total_tests"
    echo "Passed: $passed_tests"
    echo "Failed: $failed_tests"
    echo ""
    
    if [ $failed_tests -eq 0 ]; then
        print_status "🎉 All identity provider tests passed!"
    else
        print_warning "⚠️  $failed_tests test(s) failed. Check configuration."
    fi
}

# Main validation function
main() {
    echo "🔍 Starting identity providers validation..."
    echo ""
    
    local total_tests=6
    local passed_tests=0
    
    # Check if required tools are available
    if ! command -v curl &> /dev/null; then
        print_error "curl is required but not installed"
        exit 1
    fi
    
    if ! command -v jq &> /dev/null; then
        print_warning "jq is not installed - some tests may not work properly"
    fi
    
    # Get admin token
    print_status "Authenticating with Keycloak..."
    local admin_token=$(get_admin_token)
    
    if [ -z "$admin_token" ] || [ "$admin_token" = "null" ]; then
        print_error "Failed to get admin token"
        exit 1
    fi
    
    print_status "Authentication successful"
    echo ""
    
    # Run tests
    if test_ldap_configuration "$admin_token"; then
        passed_tests=$((passed_tests + 1))
    fi
    
    if test_saml_configuration "$admin_token"; then
        passed_tests=$((passed_tests + 1))
    fi
    
    if test_oauth_configuration "$admin_token"; then
        passed_tests=$((passed_tests + 1))
    fi
    
    if test_identity_provider_mappers "$admin_token"; then
        passed_tests=$((passed_tests + 1))
    fi
    
    if test_first_broker_login_flow "$admin_token"; then
        passed_tests=$((passed_tests + 1))
    fi
    
    # Display summary
    display_identity_providers_summary "$admin_token"
    display_test_summary $total_tests $passed_tests
    
    echo ""
    echo "📝 Next Steps:"
    echo "- Update client credentials in configuration files"
    echo "- Test actual authentication flows with real users"
    echo "- Configure attribute mappings as needed"
    echo "- Set up monitoring for identity provider health"
    echo ""
}

# Run main function
main "$@"