-- Test script to verify database schema functionality
-- This script tests the core functionality of the Mini CRM/CDP database schema

-- Test 1: Verify extensions are available
SELECT 
    extname as extension_name,
    extversion as version
FROM pg_extension 
WHERE extname IN ('uuid-ossp', 'pg_trgm', 'btree_gin');

-- Test 2: Verify all tables exist
SELECT 
    table_name,
    table_type
FROM information_schema.tables 
WHERE table_schema = 'public' 
ORDER BY table_name;

-- Test 3: Verify partitions exist for object_instances
SELECT 
    schemaname,
    tablename,
    partitionname
FROM pg_partitions 
WHERE tablename = 'object_instances';

-- Alternative partition check for PostgreSQL 10+
SELECT 
    schemaname,
    tablename as parent_table,
    partitionname as partition_name
FROM pg_tables 
WHERE tablename LIKE 'object_instances_p%';

-- Test 4: Verify indexes exist
SELECT 
    indexname,
    tablename,
    indexdef
FROM pg_indexes 
WHERE schemaname = 'public' 
ORDER BY tablename, indexname;

-- Test 5: Test JSONB functionality with sample data
-- Insert test user
INSERT INTO users (username, email, keycloak_id) 
VALUES ('test_user', 'test@example.com', 'test-keycloak-id')
ON CONFLICT (username) DO NOTHING;

-- Insert test object schema
INSERT INTO objects (name, display_name, description, schema_definition, created_by)
SELECT 
    'test_contact',
    'Test Contact',
    'Test contact object for validation',
    '{
        "type": "object",
        "properties": {
            "name": {"type": "string", "required": true},
            "email": {"type": "string", "format": "email"},
            "status": {"type": "string", "enum": ["active", "inactive"]}
        }
    }'::jsonb,
    u.id
FROM users u 
WHERE u.username = 'test_user'
ON CONFLICT (name) DO NOTHING;

-- Insert test object instance
INSERT INTO object_instances (object_type, data, created_by, updated_by)
SELECT 
    'test_contact',
    '{
        "name": "John Doe",
        "email": "john.doe@example.com",
        "status": "active",
        "phone": "+1-555-0123"
    }'::jsonb,
    u.id,
    u.id
FROM users u 
WHERE u.username = 'test_user';

-- Test 6: Verify JSONB queries work
SELECT 
    id,
    object_type,
    data->>'name' as contact_name,
    data->>'email' as contact_email,
    data->>'status' as status
FROM object_instances 
WHERE object_type = 'test_contact';

-- Test 7: Test JSONB index usage
EXPLAIN (ANALYZE, BUFFERS) 
SELECT * FROM object_instances 
WHERE data @> '{"status": "active"}';

-- Test 8: Test relationship functionality
INSERT INTO object_relationships (from_instance_id, to_instance_id, relationship_type, created_by)
SELECT 
    oi1.id,
    oi1.id, -- Self-reference for test
    'test_relationship',
    u.id
FROM object_instances oi1, users u
WHERE oi1.object_type = 'test_contact' 
AND u.username = 'test_user'
LIMIT 1;

-- Test 9: Verify relationship queries
SELECT 
    r.id,
    r.relationship_type,
    oi1.data->>'name' as from_contact,
    oi2.data->>'name' as to_contact
FROM object_relationships r
JOIN object_instances oi1 ON r.from_instance_id = oi1.id
JOIN object_instances oi2 ON r.to_instance_id = oi2.id
WHERE r.relationship_type = 'test_relationship';

-- Test 10: Verify monitoring functions exist
SELECT 
    proname as function_name,
    prosrc as function_source
FROM pg_proc 
WHERE proname IN ('check_connection_pool_health', 'check_replication_lag', 'update_updated_at_column');

-- Test 11: Test trigger functionality
UPDATE object_instances 
SET data = data || '{"last_updated": "test"}'::jsonb
WHERE object_type = 'test_contact';

-- Verify updated_at was automatically updated
SELECT 
    id,
    created_at,
    updated_at,
    (updated_at > created_at) as trigger_worked
FROM object_instances 
WHERE object_type = 'test_contact';

-- Cleanup test data
DELETE FROM object_relationships WHERE relationship_type = 'test_relationship';
DELETE FROM object_instances WHERE object_type = 'test_contact';
DELETE FROM objects WHERE name = 'test_contact';
DELETE FROM users WHERE username = 'test_user';

-- Final verification - show table sizes
SELECT 
    schemaname,
    tablename,
    attname as column_name,
    typename as data_type,
    attnotnull as not_null
FROM pg_stats 
JOIN pg_type ON pg_stats.atttypid = pg_type.oid
WHERE schemaname = 'public' 
AND tablename IN ('objects', 'object_instances', 'object_relationships', 'users')
ORDER BY tablename, attname;