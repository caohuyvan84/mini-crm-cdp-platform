#!/bin/bash

# Keycloak Validation Script for Mini CRM/CDP Platform
# This script validates the Keycloak setup and configuration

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

# Function to test basic connectivity
test_basic_connectivity() {
    print_test "Testing basic Keycloak connectivity..."
    
    local status_code=$(curl -s -o /dev/null -w "%{http_code}" \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/")
    
    if [ "$status_code" = "200" ]; then
        print_status "✅ Keycloak is accessible"
        return 0
    else
        print_error "❌ Keycloak is not accessible (HTTP $status_code)"
        return 1
    fi
}

# Function to test admin console
test_admin_console() {
    print_test "Testing Keycloak admin console..."
    
    local status_code=$(curl -s -o /dev/null -w "%{http_code}" \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/")
    
    if [ "$status_code" = "200" ]; then
        print_status "✅ Admin console is accessible"
        return 0
    else
        print_error "❌ Admin console is not accessible (HTTP $status_code)"
        return 1
    fi
}

# Function to test admin authentication
test_admin_authentication() {
    print_test "Testing admin authentication..."
    
    local token=$(get_admin_token)
    
    if [ -n "$token" ] && [ "$token" != "null" ]; then
        print_status "✅ Admin authentication successful"
        echo "$token"
        return 0
    else
        print_error "❌ Admin authentication failed"
        return 1
    fi
}

# Function to test CRM realm
test_crm_realm() {
    print_test "Testing CRM realm configuration..."
    
    local admin_token=$1
    
    if [ -z "$admin_token" ]; then
        print_error "❌ No admin token provided"
        return 1
    fi
    
    local realm_response=$(curl -s \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/realms/$CRM_REALM" \
        -H "Authorization: Bearer $admin_token")
    
    local realm_name=$(echo "$realm_response" | grep -o '"realm":"[^"]*' | cut -d'"' -f4)
    
    if [ "$realm_name" = "$CRM_REALM" ]; then
        print_status "✅ CRM realm exists and is accessible"
        return 0
    else
        print_error "❌ CRM realm not found or not accessible"
        return 1
    fi
}

# Function to test CRM realm endpoints
test_crm_realm_endpoints() {
    print_test "Testing CRM realm OpenID Connect endpoints..."
    
    # Test realm info endpoint
    local realm_status=$(curl -s -o /dev/null -w "%{http_code}" \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/realms/$CRM_REALM")
    
    if [ "$realm_status" = "200" ]; then
        print_status "✅ CRM realm info endpoint is accessible"
    else
        print_error "❌ CRM realm info endpoint is not accessible (HTTP $realm_status)"
        return 1
    fi
    
    # Test OpenID Connect configuration endpoint
    local oidc_status=$(curl -s -o /dev/null -w "%{http_code}" \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/realms/$CRM_REALM/.well-known/openid_configuration")
    
    if [ "$oidc_status" = "200" ]; then
        print_status "✅ OpenID Connect configuration endpoint is accessible"
    else
        print_error "❌ OpenID Connect configuration endpoint is not accessible (HTTP $oidc_status)"
        return 1
    fi
    
    return 0
}

# Function to test CRM clients
test_crm_clients() {
    print_test "Testing CRM realm clients..."
    
    local admin_token=$1
    
    if [ -z "$admin_token" ]; then
        print_error "❌ No admin token provided"
        return 1
    fi
    
    local clients_response=$(curl -s \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/realms/$CRM_REALM/clients" \
        -H "Authorization: Bearer $admin_token")
    
    # Check for crm-api client
    if echo "$clients_response" | grep -q '"clientId":"crm-api"'; then
        print_status "✅ CRM API client exists"
    else
        print_error "❌ CRM API client not found"
        return 1
    fi
    
    # Check for crm-web client
    if echo "$clients_response" | grep -q '"clientId":"crm-web"'; then
        print_status "✅ CRM Web client exists"
    else
        print_error "❌ CRM Web client not found"
        return 1
    fi
    
    return 0
}

# Function to test CRM users
test_crm_users() {
    print_test "Testing CRM realm users..."
    
    local admin_token=$1
    
    if [ -z "$admin_token" ]; then
        print_error "❌ No admin token provided"
        return 1
    fi
    
    local users_response=$(curl -s \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/realms/$CRM_REALM/users" \
        -H "Authorization: Bearer $admin_token")
    
    # Check for test users
    local user_count=$(echo "$users_response" | grep -o '"username":"[^"]*' | wc -l)
    
    if [ "$user_count" -ge 3 ]; then
        print_status "✅ CRM realm has test users configured ($user_count users found)"
    else
        print_warning "⚠️  Expected at least 3 test users, found $user_count"
    fi
    
    return 0
}

# Function to test brute force protection
test_brute_force_protection() {
    print_test "Testing brute force protection configuration..."
    
    local admin_token=$1
    
    if [ -z "$admin_token" ]; then
        print_error "❌ No admin token provided"
        return 1
    fi
    
    local realm_response=$(curl -s \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/realms/$CRM_REALM" \
        -H "Authorization: Bearer $admin_token")
    
    if echo "$realm_response" | grep -q '"bruteForceProtected":true'; then
        print_status "✅ Brute force protection is enabled"
    else
        print_error "❌ Brute force protection is not enabled"
        return 1
    fi
    
    return 0
}

# Function to test password policy
test_password_policy() {
    print_test "Testing password policy configuration..."
    
    local admin_token=$1
    
    if [ -z "$admin_token" ]; then
        print_error "❌ No admin token provided"
        return 1
    fi
    
    local realm_response=$(curl -s \
        "http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/realms/$CRM_REALM" \
        -H "Authorization: Bearer $admin_token")
    
    if echo "$realm_response" | grep -q '"passwordPolicy"'; then
        print_status "✅ Password policy is configured"
    else
        print_warning "⚠️  Password policy may not be configured"
    fi
    
    return 0
}

# Function to display test results summary
display_test_summary() {
    local total_tests=$1
    local passed_tests=$2
    local failed_tests=$((total_tests - passed_tests))
    
    echo ""
    echo "📊 Test Results Summary:"
    echo "----------------------------------------"
    echo "Total Tests: $total_tests"
    echo "Passed: $passed_tests"
    echo "Failed: $failed_tests"
    echo ""
    
    if [ $failed_tests -eq 0 ]; then
        print_status "🎉 All tests passed! Keycloak is properly configured."
    else
        print_error "❌ $failed_tests test(s) failed. Please check the configuration."
    fi
}

# Main validation function
main() {
    echo "🔍 Starting Keycloak validation for Mini CRM/CDP Platform..."
    echo ""
    
    local total_tests=8
    local passed_tests=0
    
    # Test basic connectivity
    if test_basic_connectivity; then
        passed_tests=$((passed_tests + 1))
    fi
    
    # Test admin console
    if test_admin_console; then
        passed_tests=$((passed_tests + 1))
    fi
    
    # Test admin authentication and get token
    local admin_token
    if admin_token=$(test_admin_authentication); then
        passed_tests=$((passed_tests + 1))
        
        # Test CRM realm
        if test_crm_realm "$admin_token"; then
            passed_tests=$((passed_tests + 1))
        fi
        
        # Test CRM realm endpoints
        if test_crm_realm_endpoints; then
            passed_tests=$((passed_tests + 1))
        fi
        
        # Test CRM clients
        if test_crm_clients "$admin_token"; then
            passed_tests=$((passed_tests + 1))
        fi
        
        # Test CRM users
        if test_crm_users "$admin_token"; then
            passed_tests=$((passed_tests + 1))
        fi
        
        # Test brute force protection
        if test_brute_force_protection "$admin_token"; then
            passed_tests=$((passed_tests + 1))
        fi
        
        # Test password policy (optional)
        test_password_policy "$admin_token"
    fi
    
    # Display summary
    display_test_summary $total_tests $passed_tests
    
    echo ""
    echo "🔗 Useful URLs:"
    echo "- Admin Console: http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/admin/"
    echo "- CRM Realm: http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/realms/$CRM_REALM"
    echo "- OpenID Config: http://$KEYCLOAK_HOST:$KEYCLOAK_PORT/realms/$CRM_REALM/.well-known/openid_configuration"
    echo ""
}

# Run main function
main "$@"