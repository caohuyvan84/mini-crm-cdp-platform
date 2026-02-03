#!/bin/bash

# PostgreSQL Syntax Checker using Docker
# Validates SQL files using actual PostgreSQL parser

set -e

echo "🔍 Checking PostgreSQL SQL syntax using Docker..."

# Check if Docker is available
if ! command -v docker &> /dev/null; then
    echo "❌ Docker not found. Please install Docker to run syntax checks."
    exit 1
fi

# Create temporary container for syntax checking
CONTAINER_NAME="postgres-syntax-check"

# Start temporary PostgreSQL container
echo "🐳 Starting temporary PostgreSQL container..."
docker run --name $CONTAINER_NAME -e POSTGRES_PASSWORD=temp -d postgres:15-alpine > /dev/null 2>&1

# Wait for PostgreSQL to be ready
echo "⏳ Waiting for PostgreSQL to start..."
sleep 5

# Function to check SQL file syntax
check_sql_syntax() {
    local file="$1"
    local filename=$(basename "$file")
    
    echo "📄 Checking $filename..."
    
    # Copy file to container and check syntax
    docker cp "$file" $CONTAINER_NAME:/tmp/check.sql
    
    # Use PostgreSQL to parse the SQL (dry run)
    if docker exec $CONTAINER_NAME psql -U postgres -f /tmp/check.sql --echo-errors --single-transaction --set ON_ERROR_STOP=1 --dry-run 2>/dev/null; then
        echo "✅ $filename - Syntax OK"
        return 0
    else
        echo "❌ $filename - Syntax errors found"
        # Show the actual error
        docker exec $CONTAINER_NAME psql -U postgres -f /tmp/check.sql --echo-errors 2>&1 | head -10
        return 1
    fi
}

# Check all SQL files
error_count=0
total_files=0

for sql_file in $(find database -name "*.sql" -type f); do
    total_files=$((total_files + 1))
    if ! check_sql_syntax "$sql_file"; then
        error_count=$((error_count + 1))
    fi
done

# Cleanup
echo "🧹 Cleaning up..."
docker stop $CONTAINER_NAME > /dev/null 2>&1
docker rm $CONTAINER_NAME > /dev/null 2>&1

# Summary
echo ""
echo "📊 Syntax Check Summary:"
echo "   Files checked: $total_files"
echo "   Errors found: $error_count"

if [ $error_count -eq 0 ]; then
    echo "✅ All SQL files have valid PostgreSQL syntax!"
    exit 0
else
    echo "❌ $error_count files have syntax errors"
    exit 1
fi