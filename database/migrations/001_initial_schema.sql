-- Mini CRM/CDP Platform - Initial Database Schema
-- PostgreSQL with JSONB support for dynamic objects

-- Enable required extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";
CREATE EXTENSION IF NOT EXISTS "btree_gin";

-- Create database schema for objects, object_instances, and relationships tables

-- Objects table stores object definitions/schemas
CREATE TABLE objects (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) UNIQUE NOT NULL,
    display_name VARCHAR(200) NOT NULL,
    description TEXT,
    schema_definition JSONB NOT NULL,
    version INTEGER DEFAULT 1,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    created_by UUID NOT NULL
);

-- Object instances stored with flexible JSONB structure
-- Partitioned by object_type for better performance
CREATE TABLE object_instances (
    id UUID NOT NULL DEFAULT uuid_generate_v4(),
    object_type VARCHAR(100) NOT NULL,
    data JSONB NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    PRIMARY KEY (id, object_type)
) PARTITION BY HASH (object_type);

-- Create partitions for object_instances (4 partitions for hash distribution)
CREATE TABLE object_instances_p0 PARTITION OF object_instances
    FOR VALUES WITH (MODULUS 4, REMAINDER 0);

CREATE TABLE object_instances_p1 PARTITION OF object_instances
    FOR VALUES WITH (MODULUS 4, REMAINDER 1);

CREATE TABLE object_instances_p2 PARTITION OF object_instances
    FOR VALUES WITH (MODULUS 4, REMAINDER 2);

CREATE TABLE object_instances_p3 PARTITION OF object_instances
    FOR VALUES WITH (MODULUS 4, REMAINDER 3);

-- Relationships between object instances
CREATE TABLE object_relationships (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    from_instance_id UUID NOT NULL,
    to_instance_id UUID NOT NULL,
    relationship_type VARCHAR(100) NOT NULL,
    relationship_name VARCHAR(200),
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    created_by UUID NOT NULL,
    CONSTRAINT unique_relationship UNIQUE (from_instance_id, to_instance_id, relationship_type)
);

-- Users table for basic user management (will be extended by User Management Service)
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    username VARCHAR(100) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    is_active BOOLEAN DEFAULT true,
    keycloak_id VARCHAR(255) UNIQUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Add foreign key constraints
ALTER TABLE objects ADD CONSTRAINT fk_objects_created_by 
    FOREIGN KEY (created_by) REFERENCES users(id);

ALTER TABLE object_instances ADD CONSTRAINT fk_object_instances_object_type 
    FOREIGN KEY (object_type) REFERENCES objects(name) ON UPDATE CASCADE;

ALTER TABLE object_instances ADD CONSTRAINT fk_object_instances_created_by 
    FOREIGN KEY (created_by) REFERENCES users(id);

ALTER TABLE object_instances ADD CONSTRAINT fk_object_instances_updated_by 
    FOREIGN KEY (updated_by) REFERENCES users(id);

ALTER TABLE object_relationships ADD CONSTRAINT fk_relationships_created_by 
    FOREIGN KEY (created_by) REFERENCES users(id);

-- Create updated_at trigger function
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Apply updated_at triggers
CREATE TRIGGER update_objects_updated_at BEFORE UPDATE ON objects
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_object_instances_updated_at BEFORE UPDATE ON object_instances
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();