#!/bin/bash

# Property-Based Test Runner for Mini CRM/CDP Platform
# This script runs the database integrity property tests

set -e

echo "=== Mini CRM/CDP Platform - Property-Based Test Runner ==="
echo "Running Property 7: Data Integrity During Concurrent Operations"
echo

# Check if Python is installed
if ! command -v python3 &> /dev/null; then
    echo "Error: Python 3 is not installed or not in PATH"
    exit 1
fi

# Check if database is available (optional - tests will skip if not available)
echo "Checking database availability..."
if command -v psql &> /dev/null; then
    echo "PostgreSQL client found"
else
    echo "Warning: PostgreSQL client not found - tests may be skipped"
fi

# Set test environment variables
export DB_HOST=${DB_HOST:-localhost}
export DB_PORT=${DB_PORT:-5432}
export DB_USER=${DB_USER:-postgres}
export DB_PASSWORD=${DB_PASSWORD:-postgres}
export DB_NAME=${DB_NAME:-mini_crm_test}

echo "Database configuration:"
echo "  Host: $DB_HOST"
echo "  Port: $DB_PORT"
echo "  User: $DB_USER"
echo "  Database: $DB_NAME"
echo

# Install Python dependencies if needed
if [ ! -d "venv" ]; then
    echo "Creating Python virtual environment..."
    python3 -m venv venv
fi

echo "Activating virtual environment and installing dependencies..."
source venv/bin/activate
pip install -r tests/requirements.txt

# Run the property-based tests
echo "Running property-based tests..."
echo "Test configuration: Minimum 100 iterations per property"
echo

# Run with pytest
python3 -m pytest tests/property/database_integrity_test.py -v --tb=short

echo
echo "=== Property-Based Test Execution Complete ==="