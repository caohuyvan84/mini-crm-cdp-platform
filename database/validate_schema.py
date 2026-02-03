#!/usr/bin/env python3
"""
PostgreSQL SQL syntax validation for Mini CRM/CDP Platform
Validates SQL files for proper PostgreSQL syntax and required components
"""

import re
import os
import sys
from pathlib import Path

def validate_sql_file(filepath):
    """Validate PostgreSQL SQL file syntax"""
    print(f"Validating {filepath}...")
    
    with open(filepath, 'r') as f:
        content = f.read()
    
    errors = []
    warnings = []
    
    # Remove comments and normalize whitespace
    content_no_comments = re.sub(r'--.*$', '', content, flags=re.MULTILINE)
    
    # Check for balanced parentheses
    paren_count = content_no_comments.count('(') - content_no_comments.count(')')
    if paren_count != 0:
        errors.append(f"Unbalanced parentheses: {paren_count} extra opening parentheses")
    
    # Check for balanced quotes
    single_quotes = content_no_comments.count("'")
    if single_quotes % 2 != 0:
        errors.append("Unbalanced single quotes")
    
    # Split into statements (rough approximation)
    statements = [stmt.strip() for stmt in content_no_comments.split(';') if stmt.strip()]
    
    # Check each statement
    for i, stmt in enumerate(statements):
        stmt_upper = stmt.upper()
        
        # Skip empty statements
        if not stmt or len(stmt) < 5:
            continue
            
        # Check for common PostgreSQL statement types
        valid_starts = [
            'CREATE', 'ALTER', 'DROP', 'INSERT', 'UPDATE', 'DELETE', 'SELECT',
            'GRANT', 'REVOKE', 'DO', 'COMMENT', 'SET', 'SHOW'
        ]
        
        if not any(stmt_upper.startswith(start) for start in valid_starts):
            warnings.append(f"Statement {i+1}: Unusual statement start: {stmt[:50]}...")
    
    # File-specific validations
    filename = os.path.basename(filepath)
    
    if 'initial_schema' in filename:
        # Check for required schema elements
        if 'CREATE TABLE' not in content_no_comments.upper():
            errors.append("Schema file should contain CREATE TABLE statements")
        if 'JSONB' not in content_no_comments.upper():
            errors.append("Schema file should contain JSONB columns for dynamic objects")
        if 'PRIMARY KEY' not in content_no_comments.upper():
            errors.append("Schema file should contain PRIMARY KEY constraints")
        if 'PARTITION BY' not in content_no_comments.upper():
            warnings.append("Consider using table partitioning for large tables")
    
    elif 'indexes' in filename:
        # Check for index-specific elements
        if 'CREATE INDEX' not in content_no_comments.upper():
            errors.append("Index file should contain CREATE INDEX statements")
        if 'GIN' not in content_no_comments.upper():
            warnings.append("Consider GIN indexes for JSONB columns")
        if 'CONCURRENTLY' not in content_no_comments.upper():
            warnings.append("Consider using CONCURRENTLY for index creation in production")
    
    elif 'test_' in filename:
        # Test files are allowed to have different patterns
        pass
    
    elif filename.endswith('.sql'):
        # General SQL file checks
        if len(statements) == 0:
            warnings.append("SQL file appears to be empty or contains only comments")
    
    return errors, warnings

def main():
    """Validate all SQL files in the database directory"""
    database_dir = Path(__file__).parent
    
    sql_files = []
    for sql_file in database_dir.rglob('*.sql'):
        sql_files.append(sql_file)
    
    if not sql_files:
        print("No SQL files found to validate")
        return 1
    
    total_errors = 0
    total_warnings = 0
    
    print(f"Found {len(sql_files)} SQL files to validate\n")
    
    for sql_file in sorted(sql_files):
        errors, warnings = validate_sql_file(sql_file)
        
        if errors:
            print(f"\n❌ ERRORS in {sql_file}:")
            for error in errors:
                print(f"   • {error}")
            total_errors += len(errors)
        
        if warnings:
            print(f"\n⚠️  WARNINGS in {sql_file}:")
            for warning in warnings:
                print(f"   • {warning}")
            total_warnings += len(warnings)
        
        if not errors and not warnings:
            print(f"✅ {sql_file.name} - No issues found")
    
    print(f"\n{'='*60}")
    print(f"Validation Summary:")
    print(f"  Files checked: {len(sql_files)}")
    print(f"  Errors: {total_errors}")
    print(f"  Warnings: {total_warnings}")
    
    if total_errors == 0:
        print(f"✅ All SQL files passed validation!")
        return 0
    else:
        print(f"❌ {total_errors} errors found that need to be fixed")
        return 1

if __name__ == "__main__":
    sys.exit(main())