#!/bin/bash

# Test Database Setup Script
# Creates a test database and applies the schema for property testing

set -e

DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-5432}
DB_USER=${DB_USER:-postgres}
DB_PASSWORD=${DB_PASSWORD:-postgres}
DB_NAME=${DB_NAME:-mini_crm_test}

echo "Setting up test database: $DB_NAME"

# Check if PostgreSQL is running
if ! pg_isready -h $DB_HOST -p $DB_PORT -U $DB_USER &> /dev/null; then
    echo "Warning: PostgreSQL is not running or not accessible"
    echo "Please ensure PostgreSQL is running before running property tests"
    exit 1
fi

# Create test database if it doesn't exist
echo "Creating test database if it doesn't exist..."
PGPASSWORD=$DB_PASSWORD createdb -h $DB_HOST -p $DB_PORT -U $DB_USER $DB_NAME 2>/dev/null || echo "Database $DB_NAME already exists"

# Apply schema migrations
echo "Applying database schema..."
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f database/migrations/001_initial_schema.sql
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f database/migrations/002_indexes.sql

echo "Test database setup complete!"
echo "You can now run property tests with: ./tests/run_property_tests.sh"