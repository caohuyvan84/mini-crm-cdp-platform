-- Optimized indexes for JSONB queries and relationships
-- Mini CRM/CDP Platform Database Indexes

-- Objects table indexes
CREATE INDEX CONCURRENTLY idx_objects_name ON objects (name);
CREATE INDEX CONCURRENTLY idx_objects_active ON objects (is_active) WHERE is_active = true;
CREATE INDEX CONCURRENTLY idx_objects_created_at ON objects (created_at DESC);
CREATE INDEX CONCURRENTLY idx_objects_schema_gin ON objects USING GIN (schema_definition);

-- Object instances indexes for performance
-- Primary indexes for common queries
CREATE INDEX CONCURRENTLY idx_object_instances_type_created 
    ON object_instances (object_type, created_at DESC);

CREATE INDEX CONCURRENTLY idx_object_instances_type_updated 
    ON object_instances (object_type, updated_at DESC);

CREATE INDEX CONCURRENTLY idx_object_instances_created_by 
    ON object_instances (created_by);

CREATE INDEX CONCURRENTLY idx_object_instances_updated_by 
    ON object_instances (updated_by);

-- JSONB GIN indexes for dynamic field queries
CREATE INDEX CONCURRENTLY idx_object_instances_data_gin 
    ON object_instances USING GIN (data);

-- Specific JSONB path indexes for common search patterns
-- These will be created based on common field patterns in BFSI domain
CREATE INDEX CONCURRENTLY idx_object_instances_email 
    ON object_instances USING GIN ((data->>'email')) 
    WHERE data ? 'email';

CREATE INDEX CONCURRENTLY idx_object_instances_phone 
    ON object_instances USING GIN ((data->>'phone')) 
    WHERE data ? 'phone';

CREATE INDEX CONCURRENTLY idx_object_instances_status 
    ON object_instances USING GIN ((data->>'status')) 
    WHERE data ? 'status';

CREATE INDEX CONCURRENTLY idx_object_instances_customer_id 
    ON object_instances USING GIN ((data->>'customer_id')) 
    WHERE data ? 'customer_id';

-- Composite indexes for complex queries
CREATE INDEX CONCURRENTLY idx_object_instances_type_status 
    ON object_instances (object_type, (data->>'status')) 
    WHERE data ? 'status';

-- Full-text search indexes for JSONB text fields
CREATE INDEX CONCURRENTLY idx_object_instances_text_search 
    ON object_instances USING GIN (to_tsvector('english', data::text));

-- Object relationships indexes
CREATE INDEX CONCURRENTLY idx_relationships_from_instance 
    ON object_relationships (from_instance_id);

CREATE INDEX CONCURRENTLY idx_relationships_to_instance 
    ON object_relationships (to_instance_id);

CREATE INDEX CONCURRENTLY idx_relationships_type 
    ON object_relationships (relationship_type);

-- Composite indexes for relationship queries
CREATE INDEX CONCURRENTLY idx_relationships_from_to_type 
    ON object_relationships (from_instance_id, to_instance_id, relationship_type);

CREATE INDEX CONCURRENTLY idx_relationships_from_type 
    ON object_relationships (from_instance_id, relationship_type);

CREATE INDEX CONCURRENTLY idx_relationships_to_type 
    ON object_relationships (to_instance_id, relationship_type);

CREATE INDEX CONCURRENTLY idx_relationships_created_at 
    ON object_relationships (created_at DESC);

CREATE INDEX CONCURRENTLY idx_relationships_metadata_gin 
    ON object_relationships USING GIN (metadata);

-- Users table indexes
CREATE INDEX CONCURRENTLY idx_users_username ON users (username);
CREATE INDEX CONCURRENTLY idx_users_email ON users (email);
CREATE INDEX CONCURRENTLY idx_users_keycloak_id ON users (keycloak_id) WHERE keycloak_id IS NOT NULL;
CREATE INDEX CONCURRENTLY idx_users_active ON users (is_active) WHERE is_active = true;
CREATE INDEX CONCURRENTLY idx_users_created_at ON users (created_at DESC);

-- Partial indexes for performance optimization
-- Index only active objects
CREATE INDEX CONCURRENTLY idx_objects_active_name 
    ON objects (name) WHERE is_active = true;

-- Index only active users
CREATE INDEX CONCURRENTLY idx_users_active_username 
    ON users (username) WHERE is_active = true;