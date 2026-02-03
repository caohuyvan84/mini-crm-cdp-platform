# Property-Based Testing for Mini CRM/CDP Platform

This directory contains property-based tests for the Mini CRM/CDP Platform, focusing on validating correctness properties that must hold across all system operations.

## Overview

Property-based testing (PBT) is used to verify universal properties that should hold true for all valid inputs and system states. Unlike unit tests that verify specific examples, property tests generate hundreds of random test cases to ensure system behavior is correct across a wide range of scenarios.

## Test Structure

### Property 7: Data Integrity During Concurrent Operations

**File**: `tests/property/database_integrity_test.py`

**Validates Requirements**: 2.4, 7.4, 8.2

**Property Statement**: For any set of concurrent operations on the same object instances, the final data state should be consistent and no data corruption should occur.

**Test Configuration**:
- Minimum 100 iterations per property test
- Concurrent operations: create, update, delete
- Integrity checks: referential integrity, primary key constraints, transaction atomicity
- Data corruption detection: JSON structure validation, field type verification

## Running the Tests

### Prerequisites

1. **Python 3.8+** with virtual environment support
2. **PostgreSQL** (optional - tests will skip if not available)
3. **Database Schema** applied (if testing with real database)

### Quick Start

```bash
# Run all property-based tests
./tests/run_property_tests.sh

# Run specific test with pytest
source venv/bin/activate
python3 -m pytest tests/property/database_integrity_test.py -v
```

### Database Setup (Optional)

If you want to run tests against a real database:

```bash
# Setup test database
./tests/setup_test_db.sh

# Set environment variables
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=mini_crm_test

# Run tests
./tests/run_property_tests.sh
```

## Test Implementation Details

### Concurrent Operation Testing

The property test generates random sets of concurrent database operations and verifies:

1. **Data Integrity**: No corruption of existing data during concurrent modifications
2. **Referential Integrity**: No orphaned references or broken relationships
3. **Primary Key Integrity**: No duplicate primary keys created
4. **Transaction Atomicity**: Failed operations don't leave partial changes

### Test Data Generation

Uses Hypothesis strategies to generate:
- Random object instance data with valid field types
- Concurrent operations (create/update/delete) with varying parameters
- User IDs and instance IDs for operation attribution

### Integrity Verification

After concurrent operations, the test verifies:
- JSON structure validity for all instance data
- Required field presence and type correctness
- Database constraint compliance
- No partial transaction effects from failed operations

## Configuration

### Environment Variables

- `DB_HOST`: Database host (default: localhost)
- `DB_PORT`: Database port (default: 5432)
- `DB_USER`: Database user (default: postgres)
- `DB_PASSWORD`: Database password (default: postgres)
- `DB_NAME`: Database name (default: mini_crm_test)

### Test Parameters

- **Max Examples**: 100 (configurable in test file)
- **Max Concurrent Operations**: 10 per test case
- **Timeout**: 300 seconds per test
- **Thread Pool Size**: Min(operations, 10) workers

## Extending the Tests

To add new property-based tests:

1. Create new test file in `tests/property/`
2. Follow the naming convention: `{feature}_test.py`
3. Use Hypothesis `@given` decorator with appropriate strategies
4. Implement property verification logic
5. Add test to the runner script

### Example Property Test Structure

```python
@given(test_data=generate_test_data())
@settings(max_examples=100, deadline=None)
def test_property_name(self, test_data):
    """Property description and validation requirements"""
    # Setup
    initial_state = capture_initial_state()
    
    # Execute operations
    results = execute_operations(test_data)
    
    # Verify property holds
    assert verify_property(initial_state, results)
```

## Troubleshooting

### Common Issues

1. **Database Connection Failed**: Ensure PostgreSQL is running and credentials are correct
2. **Import Errors**: Activate virtual environment and install dependencies
3. **Test Timeouts**: Reduce max_examples or increase deadline in test settings
4. **Permission Errors**: Ensure database user has CREATE/DROP privileges

### Debug Mode

Run tests with additional debugging:

```bash
python3 -m pytest tests/property/ -v -s --tb=long --hypothesis-show-statistics
```

## Integration with CI/CD

The property-based tests are designed to:
- Skip gracefully when database is not available
- Provide clear pass/fail status for automation
- Generate detailed failure reports with counterexamples
- Support parallel execution for faster feedback

Add to your CI pipeline:

```yaml
- name: Run Property-Based Tests
  run: |
    ./tests/run_property_tests.sh
  env:
    DB_HOST: postgres
    DB_USER: test_user
    DB_PASSWORD: test_password
```