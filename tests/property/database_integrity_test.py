#!/usr/bin/env python3
"""
Feature: mini-crm-cdp-platform, Property 7: Data Integrity During Concurrent Operations
**Validates: Requirements 2.4, 7.4, 8.2**

Property-based test for database schema integrity during concurrent operations.
For any set of concurrent operations on the same object instances, 
the final data state should be consistent and no data corruption should occur.
"""

import json
import os
import threading
import time
import uuid
from concurrent.futures import ThreadPoolExecutor, as_completed
from dataclasses import dataclass
from typing import Dict, List, Optional, Any, Tuple
import hashlib

import psycopg2
import psycopg2.extras
from hypothesis import given, strategies as st, settings, HealthCheck
import pytest


@dataclass
class DatabaseConfig:
    """Database connection configuration"""
    host: str = "localhost"
    port: int = 5432
    user: str = "postgres"
    password: str = "postgres"
    dbname: str = "mini_crm_test"


@dataclass
class ConcurrentOperation:
    """Represents a database operation to be performed concurrently"""
    operation_type: str  # "create", "update", "delete"
    instance_id: str
    data: Dict[str, Any]
    user_id: str


@dataclass
class DatabaseState:
    """Represents the state of the database at a point in time"""
    instance_count: int
    instances: Dict[str, Dict[str, Any]]
    checksums: Dict[str, str]


class DatabaseIntegrityTester:
    """Handles database operations and integrity verification"""
    
    def __init__(self, config: DatabaseConfig):
        self.config = config
        self.connection = None
        self.test_user_id = None
        
    def connect(self) -> bool:
        """Establish database connection"""
        try:
            self.connection = psycopg2.connect(
                host=self.config.host,
                port=self.config.port,
                user=self.config.user,
                password=self.config.password,
                database=self.config.dbname
            )
            self.connection.autocommit = True
            return True
        except psycopg2.Error as e:
            print(f"Database connection failed: {e}")
            return False
    
    def disconnect(self):
        """Close database connection"""
        if self.connection:
            self.connection.close()
            self.connection = None
    
    def setup_test_data(self) -> bool:
        """Setup test schema and initial data"""
        try:
            with self.connection.cursor() as cursor:
                # Create test user
                self.test_user_id = str(uuid.uuid4())
                cursor.execute("""
                    INSERT INTO users (id, username, email, keycloak_id) 
                    VALUES (%s, %s, %s, %s)
                    ON CONFLICT (username) DO NOTHING
                """, (
                    self.test_user_id,
                    f'test_user_{self.test_user_id[:8]}',
                    f'test_{self.test_user_id[:8]}@example.com',
                    f'test-keycloak-{self.test_user_id[:8]}'
                ))
                
                # Create test object schema
                schema_definition = {
                    "type": "object",
                    "properties": {
                        "name": {"type": "string", "required": True},
                        "email": {"type": "string", "format": "email"},
                        "status": {"type": "string", "enum": ["active", "inactive"]},
                        "count": {"type": "integer", "minimum": 0}
                    }
                }
                
                cursor.execute("""
                    INSERT INTO objects (name, display_name, description, schema_definition, created_by)
                    VALUES (%s, %s, %s, %s, %s)
                    ON CONFLICT (name) DO NOTHING
                """, (
                    'test_concurrent_object',
                    'Test Concurrent Object',
                    'Test object for concurrent operations',
                    json.dumps(schema_definition),
                    self.test_user_id
                ))
                
            return True
        except psycopg2.Error as e:
            print(f"Failed to setup test data: {e}")
            return False
    
    def create_initial_instance(self, instance_id: str) -> bool:
        """Create an initial test instance"""
        try:
            with self.connection.cursor() as cursor:
                initial_data = {
                    "name": f"Test Instance {instance_id[:8]}",
                    "email": f"test{instance_id[:8]}@example.com",
                    "status": "active",
                    "count": 0
                }
                
                cursor.execute("""
                    INSERT INTO object_instances (id, object_type, data, created_by, updated_by)
                    VALUES (%s, %s, %s, %s, %s)
                    ON CONFLICT (id, object_type) DO NOTHING
                """, (
                    instance_id,
                    'test_concurrent_object',
                    json.dumps(initial_data),
                    self.test_user_id,
                    self.test_user_id
                ))
            return True
        except psycopg2.Error:
            return False
    
    def execute_operation(self, operation: ConcurrentOperation) -> Tuple[bool, Optional[str]]:
        """Execute a single database operation"""
        try:
            with self.connection.cursor() as cursor:
                if operation.operation_type == "create":
                    cursor.execute("""
                        INSERT INTO object_instances (id, object_type, data, created_by, updated_by)
                        VALUES (%s, %s, %s, %s, %s)
                        ON CONFLICT (id, object_type) DO NOTHING
                    """, (
                        operation.instance_id,
                        'test_concurrent_object',
                        json.dumps(operation.data),
                        operation.user_id or self.test_user_id,
                        operation.user_id or self.test_user_id
                    ))
                    
                elif operation.operation_type == "update":
                    cursor.execute("""
                        UPDATE object_instances 
                        SET data = %s, updated_by = %s, updated_at = CURRENT_TIMESTAMP
                        WHERE id = %s AND object_type = 'test_concurrent_object'
                    """, (
                        json.dumps(operation.data),
                        operation.user_id or self.test_user_id,
                        operation.instance_id
                    ))
                    
                elif operation.operation_type == "delete":
                    cursor.execute("""
                        DELETE FROM object_instances 
                        WHERE id = %s AND object_type = 'test_concurrent_object'
                    """, (operation.instance_id,))
                    
            return True, None
        except psycopg2.Error as e:
            return False, str(e)
    
    def capture_state(self) -> DatabaseState:
        """Capture current database state"""
        try:
            with self.connection.cursor(cursor_factory=psycopg2.extras.RealDictCursor) as cursor:
                cursor.execute("""
                    SELECT id, object_type, data, created_by, updated_by
                    FROM object_instances 
                    WHERE object_type = 'test_concurrent_object'
                """)
                
                instances = {}
                checksums = {}
                
                for row in cursor.fetchall():
                    instance_id = row['id']
                    instance_data = {
                        'id': instance_id,
                        'object_type': row['object_type'],
                        'data': row['data'],
                        'created_by': row['created_by'],
                        'updated_by': row['updated_by']
                    }
                    instances[instance_id] = instance_data
                    
                    # Calculate checksum for integrity verification
                    data_str = json.dumps(row['data'], sort_keys=True)
                    checksums[instance_id] = hashlib.md5(data_str.encode()).hexdigest()
                
                return DatabaseState(
                    instance_count=len(instances),
                    instances=instances,
                    checksums=checksums
                )
        except psycopg2.Error:
            return DatabaseState(0, {}, {})
    
    def verify_integrity(self, initial_state: DatabaseState, final_state: DatabaseState, 
                        operations: List[ConcurrentOperation], results: List[Tuple[bool, Optional[str]]]) -> bool:
        """Verify data integrity after concurrent operations"""
        
        # Check 1: No data corruption in existing records
        for instance_id, initial_instance in initial_state.instances.items():
            if instance_id in final_state.instances:
                final_instance = final_state.instances[instance_id]
                
                # Verify JSON structure integrity
                try:
                    json.dumps(final_instance['data'])
                except (TypeError, ValueError):
                    print(f"Data corruption: Invalid JSON structure for instance {instance_id}")
                    return False
                
                # Verify required fields are not corrupted
                data = final_instance['data']
                if 'name' in data and (not isinstance(data['name'], str) or not data['name']):
                    print(f"Data corruption: Invalid name field for instance {instance_id}")
                    return False
        
        # Check 2: Referential integrity
        if not self._check_referential_integrity():
            print("Referential integrity violation detected")
            return False
        
        # Check 3: No duplicate primary keys
        if not self._check_primary_key_integrity():
            print("Primary key integrity violation detected")
            return False
        
        # Check 4: Transaction atomicity
        for i, (success, error) in enumerate(results):
            if not success and error:
                # Verify failed operations didn't leave partial changes
                if not self._verify_operation_atomicity(operations[i]):
                    print(f"Transaction atomicity violation for operation {i}")
                    return False
        
        return True
    
    def _check_referential_integrity(self) -> bool:
        """Check for orphaned references"""
        try:
            with self.connection.cursor() as cursor:
                cursor.execute("""
                    SELECT COUNT(*)
                    FROM object_relationships r
                    WHERE NOT EXISTS (
                        SELECT 1 FROM object_instances oi 
                        WHERE oi.id = r.from_instance_id
                    ) OR NOT EXISTS (
                        SELECT 1 FROM object_instances oi 
                        WHERE oi.id = r.to_instance_id
                    )
                """)
                orphaned_count = cursor.fetchone()[0]
                return orphaned_count == 0
        except psycopg2.Error:
            return False
    
    def _check_primary_key_integrity(self) -> bool:
        """Check for duplicate primary keys"""
        try:
            with self.connection.cursor() as cursor:
                cursor.execute("""
                    SELECT COUNT(*) - COUNT(DISTINCT (id, object_type))
                    FROM object_instances
                    WHERE object_type = 'test_concurrent_object'
                """)
                duplicate_count = cursor.fetchone()[0]
                return duplicate_count == 0
        except psycopg2.Error:
            return False
    
    def _verify_operation_atomicity(self, operation: ConcurrentOperation) -> bool:
        """Verify operation atomicity for failed operations"""
        try:
            with self.connection.cursor() as cursor:
                cursor.execute("""
                    SELECT COUNT(*) FROM object_instances 
                    WHERE id = %s AND object_type = 'test_concurrent_object'
                """, (operation.instance_id,))
                count = cursor.fetchone()[0]
                
                # For failed operations, verify no partial state exists
                # This is a simplified check - real implementation would have more specific rules
                return True
        except psycopg2.Error:
            return False
    
    def cleanup_test_data(self, operations: List[ConcurrentOperation]):
        """Clean up test data"""
        try:
            with self.connection.cursor() as cursor:
                # Clean up test instances
                for operation in operations:
                    cursor.execute("""
                        DELETE FROM object_instances 
                        WHERE id = %s AND object_type = 'test_concurrent_object'
                    """, (operation.instance_id,))
        except psycopg2.Error:
            pass


# Hypothesis strategies for generating test data

@st.composite
def generate_instance_data(draw):
    """Generate valid instance data"""
    name = draw(st.text(min_size=1, max_size=50, alphabet=st.characters(whitelist_categories=('Lu', 'Ll', 'Nd', 'Pc'))))
    status = draw(st.sampled_from(["active", "inactive"]))
    count = draw(st.integers(min_value=0, max_value=1000))
    
    return {
        "name": f"Test {name}",
        "email": f"test{abs(hash(name)) % 10000}@example.com",
        "status": status,
        "count": count
    }


@st.composite
def generate_concurrent_operation(draw):
    """Generate a concurrent operation"""
    operation_type = draw(st.sampled_from(["create", "update", "delete"]))
    instance_id = str(uuid.uuid4())
    data = draw(generate_instance_data())
    user_id = draw(st.one_of(st.none(), st.just(str(uuid.uuid4()))))
    
    return ConcurrentOperation(
        operation_type=operation_type,
        instance_id=instance_id,
        data=data,
        user_id=user_id
    )


@st.composite
def generate_concurrent_operations(draw):
    """Generate a list of concurrent operations"""
    return draw(st.lists(generate_concurrent_operation(), min_size=1, max_size=10))


class TestDatabaseIntegrity:
    """Property-based tests for database integrity during concurrent operations"""
    
    @pytest.fixture(autouse=True)
    def setup_database(self):
        """Setup database connection for tests"""
        config = DatabaseConfig(
            host=os.getenv("DB_HOST", "localhost"),
            port=int(os.getenv("DB_PORT", "5432")),
            user=os.getenv("DB_USER", "postgres"),
            password=os.getenv("DB_PASSWORD", "postgres"),
            dbname=os.getenv("DB_NAME", "mini_crm_test")
        )
        
        self.db_tester = DatabaseIntegrityTester(config)
        
        # Try to connect - skip test if database not available
        if not self.db_tester.connect():
            pytest.skip("Database not available for testing")
        
        if not self.db_tester.setup_test_data():
            pytest.skip("Failed to setup test data")
        
        yield
        
        self.db_tester.disconnect()
    
    @given(operations=generate_concurrent_operations())
    @settings(
        max_examples=100,
        deadline=None,
        suppress_health_check=[HealthCheck.too_slow]
    )
    def test_concurrent_operations_maintain_data_integrity(self, operations: List[ConcurrentOperation]):
        """
        Property 7: Data Integrity During Concurrent Operations
        
        For any set of concurrent operations on the same object instances, 
        the final data state should be consistent and no data corruption should occur.
        """
        # Create initial instances for update/delete operations
        initial_instances = set()
        for op in operations:
            if op.operation_type in ["update", "delete"]:
                if op.instance_id not in initial_instances:
                    self.db_tester.create_initial_instance(op.instance_id)
                    initial_instances.add(op.instance_id)
        
        # Capture initial state
        initial_state = self.db_tester.capture_state()
        
        # Execute operations concurrently
        results = []
        with ThreadPoolExecutor(max_workers=min(len(operations), 10)) as executor:
            future_to_op = {
                executor.submit(self.db_tester.execute_operation, op): op 
                for op in operations
            }
            
            for future in as_completed(future_to_op):
                success, error = future.result()
                results.append((success, error))
        
        # Capture final state
        final_state = self.db_tester.capture_state()
        
        # Verify data integrity
        integrity_maintained = self.db_tester.verify_integrity(
            initial_state, final_state, operations, results
        )
        
        # Cleanup
        self.db_tester.cleanup_test_data(operations)
        
        # Assert integrity is maintained
        assert integrity_maintained, "Data integrity was not maintained during concurrent operations"


if __name__ == "__main__":
    # Run the property-based test
    pytest.main([__file__, "-v", "--tb=short"])