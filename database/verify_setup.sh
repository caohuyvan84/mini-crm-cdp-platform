#!/bin/bash

# Mini CRM/CDP Database Setup Verification Script
# Verifies that all components are properly configured

set -e

# Configuration
DB_NAME="mini_crm_cdp"
DB_USER="crm_user"
DB_HOST="localhost"
DB_PORT="5432"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}=== Mini CRM/CDP Database Setup Verification ===${NC}"

# Function to run SQL and check result
run_sql_check() {
    local description="$1"
    local sql="$2"
    local expected_min="$3"
    
    echo -e "${YELLOW}Checking: $description${NC}"
    
    result=$(psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -t -c "$sql" 2>/dev/null | xargs)
    
    if [ -z "$result" ]; then
        echo -e "${RED}  ✗ Failed: No result returned${NC}"
        return 1
    fi
    
    if [ ! -z "$expected_min" ] && [ "$result" -lt "$expected_min" ]; then
        echo -e "${RED}  ✗ Failed: Expected at least $expected_min, got $result${NC}"
        return 1
    fi
    
    echo -e "${GREEN}  ✓ Passed: $result${NC}"
    return 0
}

# Function to check if file exists
check_file() {
    local file="$1"
    local description="$2"
    
    echo -e "${YELLOW}Checking: $description${NC}"
    
    if [ -f "$file" ]; then
        echo -e "${GREEN}  ✓ Found: $file${NC}"
        return 0
    else
        echo -e "${RED}  ✗ Missing: $file${NC}"
        return 1
    fi
}

# Verification steps
echo -e "${BLUE}1. Checking Database Files${NC}"
check_file "migrations/001_initial_schema.sql" "Initial schema migration"
check_file "migrations/002_indexes.sql" "Index creation script"
check_file "config/connection_pool.sql" "Connection pool configuration"
check_file "config/read_replicas.sql" "Read replica configuration"
check_file "config/postgresql.conf" "PostgreSQL configuration"
check_file "docker-compose.yml" "Docker Compose configuration"

echo -e "\n${BLUE}2. Checking Database Connection${NC}"
if pg_isready -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME >/dev/null 2>&1; then
    echo -e "${GREEN}  ✓ Database connection successful${NC}"
else
    echo -e "${RED}  ✗ Cannot connect to database${NC}"
    echo -e "${YELLOW}  Make sure PostgreSQL is running and accessible${NC}"
    exit 1
fi

echo -e "\n${BLUE}3. Checking Database Schema${NC}"
run_sql_check "Core tables exist" "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = 'public' AND table_name IN ('objects', 'object_instances', 'object_relationships', 'users');" 4

run_sql_check "Object instances partitions exist" "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = 'public' AND table_name LIKE 'object_instances_p%';" 4

echo -e "\n${BLUE}4. Checking Extensions${NC}"
run_sql_check "Required extensions installed" "SELECT COUNT(*) FROM pg_extension WHERE extname IN ('uuid-ossp', 'pg_trgm', 'btree_gin');" 3

echo -e "\n${BLUE}5. Checking Indexes${NC}"
run_sql_check "JSONB indexes exist" "SELECT COUNT(*) FROM pg_indexes WHERE schemaname = 'public' AND indexname LIKE '%gin%';" 1

run_sql_check "Relationship indexes exist" "SELECT COUNT(*) FROM pg_indexes WHERE schemaname = 'public' AND tablename = 'object_relationships';" 1

echo -e "\n${BLUE}6. Checking Functions${NC}"
run_sql_check "Monitoring functions exist" "SELECT COUNT(*) FROM pg_proc WHERE proname IN ('check_connection_pool_health', 'update_updated_at_column');" 2

echo -e "\n${BLUE}7. Testing JSONB Functionality${NC}"
echo -e "${YELLOW}Testing JSONB operations...${NC}"

# Test JSONB functionality
psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "
-- Quick JSONB test
SELECT 
    'JSONB Test'::text as test_name,
    '{\"name\": \"test\", \"value\": 123}'::jsonb @> '{\"name\": \"test\"}'::jsonb as jsonb_contains_works,
    '{\"name\": \"test\", \"value\": 123}'::jsonb->>'name' as jsonb_extract_works;
" >/dev/null 2>&1

if [ $? -eq 0 ]; then
    echo -e "${GREEN}  ✓ JSONB operations working${NC}"
else
    echo -e "${RED}  ✗ JSONB operations failed${NC}"
fi

echo -e "\n${BLUE}8. Checking Table Constraints${NC}"
run_sql_check "Foreign key constraints exist" "SELECT COUNT(*) FROM information_schema.table_constraints WHERE constraint_type = 'FOREIGN KEY' AND table_schema = 'public';" 1

run_sql_check "Primary key constraints exist" "SELECT COUNT(*) FROM information_schema.table_constraints WHERE constraint_type = 'PRIMARY KEY' AND table_schema = 'public';" 4

echo -e "\n${BLUE}9. Performance Check${NC}"
echo -e "${YELLOW}Checking query performance...${NC}"

# Simple performance test
start_time=$(date +%s%N)
psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "SELECT COUNT(*) FROM information_schema.columns;" >/dev/null 2>&1
end_time=$(date +%s%N)
duration=$(( (end_time - start_time) / 1000000 )) # Convert to milliseconds

if [ $duration -lt 1000 ]; then
    echo -e "${GREEN}  ✓ Query performance acceptable: ${duration}ms${NC}"
else
    echo -e "${YELLOW}  ⚠ Query performance slow: ${duration}ms${NC}"
fi

echo -e "\n${BLUE}10. Configuration Validation${NC}"

# Check if configuration files have reasonable values
if grep -q "max_connections = 200" config/postgresql.conf; then
    echo -e "${GREEN}  ✓ PostgreSQL max_connections configured${NC}"
else
    echo -e "${YELLOW}  ⚠ PostgreSQL max_connections not found in config${NC}"
fi

if grep -q "shared_buffers = 256MB" config/postgresql.conf; then
    echo -e "${GREEN}  ✓ PostgreSQL shared_buffers configured${NC}"
else
    echo -e "${YELLOW}  ⚠ PostgreSQL shared_buffers not found in config${NC}"
fi

echo -e "\n${BLUE}=== Verification Summary ===${NC}"

# Final summary
total_tables=$(psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -t -c "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = 'public';" 2>/dev/null | xargs)
total_indexes=$(psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -t -c "SELECT COUNT(*) FROM pg_indexes WHERE schemaname = 'public';" 2>/dev/null | xargs)
total_functions=$(psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -t -c "SELECT COUNT(*) FROM pg_proc WHERE pronamespace = (SELECT oid FROM pg_namespace WHERE nspname = 'public');" 2>/dev/null | xargs)

echo -e "${GREEN}Database Setup Complete!${NC}"
echo -e "  Tables created: $total_tables"
echo -e "  Indexes created: $total_indexes"  
echo -e "  Functions created: $total_functions"
echo -e ""
echo -e "${YELLOW}Connection Information:${NC}"
echo -e "  Host: $DB_HOST"
echo -e "  Port: $DB_PORT"
echo -e "  Database: $DB_NAME"
echo -e "  User: $DB_USER"
echo -e ""
echo -e "${YELLOW}Next Steps:${NC}"
echo -e "  1. Start implementing the Object Management Service (Golang)"
echo -e "  2. Configure Keycloak for authentication"
echo -e "  3. Set up API Gateway routing"
echo -e "  4. Test with sample data"

echo -e "\n${GREEN}✓ Database setup verification completed successfully!${NC}"