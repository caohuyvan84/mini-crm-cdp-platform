#!/bin/bash

# Mini CRM/CDP Platform Database Initialization Script
# This script sets up the PostgreSQL database with JSONB support

set -e

# Configuration
DB_NAME="mini_crm_cdp"
DB_USER="crm_user"
DB_PASSWORD="crm_password_change_me"
DB_HOST="localhost"
DB_PORT="5432"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}Starting Mini CRM/CDP Database Setup...${NC}"

# Function to check if PostgreSQL is running
check_postgres() {
    echo -e "${YELLOW}Checking PostgreSQL connection...${NC}"
    if pg_isready -h $DB_HOST -p $DB_PORT -U $DB_USER; then
        echo -e "${GREEN}PostgreSQL is running and accessible${NC}"
        return 0
    else
        echo -e "${RED}PostgreSQL is not accessible${NC}"
        return 1
    fi
}

# Function to create database if it doesn't exist
create_database() {
    echo -e "${YELLOW}Creating database if it doesn't exist...${NC}"
    
    # Check if database exists
    DB_EXISTS=$(psql -h $DB_HOST -p $DB_PORT -U $DB_USER -lqt | cut -d \| -f 1 | grep -w $DB_NAME | wc -l)
    
    if [ $DB_EXISTS -eq 0 ]; then
        echo -e "${YELLOW}Creating database: $DB_NAME${NC}"
        createdb -h $DB_HOST -p $DB_PORT -U $DB_USER $DB_NAME
        echo -e "${GREEN}Database created successfully${NC}"
    else
        echo -e "${GREEN}Database already exists${NC}"
    fi
}

# Function to run SQL migrations
run_migrations() {
    echo -e "${YELLOW}Running database migrations...${NC}"
    
    # Run initial schema
    echo -e "${YELLOW}Creating initial schema...${NC}"
    psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f migrations/001_initial_schema.sql
    
    # Create indexes
    echo -e "${YELLOW}Creating optimized indexes...${NC}"
    psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f migrations/002_indexes.sql
    
    # Apply connection pool configuration
    echo -e "${YELLOW}Applying connection pool configuration...${NC}"
    psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f config/connection_pool.sql
    
    # Apply read replica configuration
    echo -e "${YELLOW}Applying read replica configuration...${NC}"
    psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f config/read_replicas.sql
    
    echo -e "${GREEN}All migrations completed successfully${NC}"
}

# Function to create sample data
create_sample_data() {
    echo -e "${YELLOW}Creating sample data...${NC}"
    
    psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME << EOF
-- Insert sample admin user
INSERT INTO users (username, email, keycloak_id) 
VALUES ('admin', 'admin@minicrm.com', 'admin-keycloak-id')
ON CONFLICT (username) DO NOTHING;

-- Insert sample object schema for Contact
INSERT INTO objects (name, display_name, description, schema_definition, created_by)
SELECT 
    'contact',
    'Contact',
    'Customer contact information',
    '{
        "type": "object",
        "properties": {
            "first_name": {"type": "string", "required": true},
            "last_name": {"type": "string", "required": true},
            "email": {"type": "string", "format": "email", "required": true},
            "phone": {"type": "string"},
            "company": {"type": "string"},
            "status": {"type": "string", "enum": ["active", "inactive", "prospect"]},
            "created_date": {"type": "string", "format": "date-time"}
        }
    }'::jsonb,
    u.id
FROM users u 
WHERE u.username = 'admin'
ON CONFLICT (name) DO NOTHING;

-- Insert sample object schema for Ticket
INSERT INTO objects (name, display_name, description, schema_definition, created_by)
SELECT 
    'ticket',
    'Support Ticket',
    'Customer support ticket tracking',
    '{
        "type": "object",
        "properties": {
            "title": {"type": "string", "required": true},
            "description": {"type": "string", "required": true},
            "priority": {"type": "string", "enum": ["low", "medium", "high", "critical"]},
            "status": {"type": "string", "enum": ["open", "in_progress", "resolved", "closed"]},
            "customer_id": {"type": "string"},
            "assigned_to": {"type": "string"},
            "created_date": {"type": "string", "format": "date-time"},
            "due_date": {"type": "string", "format": "date-time"}
        }
    }'::jsonb,
    u.id
FROM users u 
WHERE u.username = 'admin'
ON CONFLICT (name) DO NOTHING;

EOF

    echo -e "${GREEN}Sample data created successfully${NC}"
}

# Function to verify setup
verify_setup() {
    echo -e "${YELLOW}Verifying database setup...${NC}"
    
    # Check tables exist
    TABLES=$(psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -t -c "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = 'public';")
    echo -e "${GREEN}Created tables: $TABLES${NC}"
    
    # Check indexes exist
    INDEXES=$(psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -t -c "SELECT COUNT(*) FROM pg_indexes WHERE schemaname = 'public';")
    echo -e "${GREEN}Created indexes: $INDEXES${NC}"
    
    # Check sample data
    OBJECTS=$(psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -t -c "SELECT COUNT(*) FROM objects;")
    echo -e "${GREEN}Sample objects: $OBJECTS${NC}"
    
    # Test JSONB functionality
    echo -e "${YELLOW}Testing JSONB functionality...${NC}"
    psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "SELECT name, schema_definition->>'type' as schema_type FROM objects LIMIT 2;"
    
    echo -e "${GREEN}Database setup verification completed${NC}"
}

# Main execution
main() {
    echo -e "${GREEN}=== Mini CRM/CDP Database Setup ===${NC}"
    
    # Check if running with Docker Compose
    if [ "$1" = "--docker" ]; then
        echo -e "${YELLOW}Using Docker Compose setup...${NC}"
        docker-compose up -d postgres-primary
        sleep 10
        DB_HOST="localhost"
        DB_PORT="5432"
    fi
    
    # Run setup steps
    if check_postgres; then
        create_database
        run_migrations
        create_sample_data
        verify_setup
        echo -e "${GREEN}=== Database setup completed successfully! ===${NC}"
        echo -e "${YELLOW}Connection details:${NC}"
        echo -e "  Host: $DB_HOST"
        echo -e "  Port: $DB_PORT"
        echo -e "  Database: $DB_NAME"
        echo -e "  User: $DB_USER"
        echo -e "${YELLOW}PgBouncer (if using Docker): localhost:6432${NC}"
    else
        echo -e "${RED}Failed to connect to PostgreSQL. Please ensure it's running.${NC}"
        exit 1
    fi
}

# Run main function with all arguments
main "$@"