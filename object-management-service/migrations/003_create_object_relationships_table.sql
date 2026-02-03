-- Create object_relationships table for storing relationships between object instances
CREATE TABLE IF NOT EXISTS object_relationships (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    from_instance_id UUID NOT NULL,
    to_instance_id UUID NOT NULL,
    relationship_type VARCHAR(100) NOT NULL,
    relationship_name VARCHAR(100) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by UUID NOT NULL
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_object_relationships_from_instance ON object_relationships(from_instance_id);
CREATE INDEX IF NOT EXISTS idx_object_relationships_to_instance ON object_relationships(to_instance_id);
CREATE INDEX IF NOT EXISTS idx_object_relationships_type ON object_relationships(relationship_type);
CREATE INDEX IF NOT EXISTS idx_object_relationships_name ON object_relationships(relationship_name);
CREATE INDEX IF NOT EXISTS idx_object_relationships_created_at ON object_relationships(created_at);
CREATE INDEX IF NOT EXISTS idx_object_relationships_created_by ON object_relationships(created_by);

-- Composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_object_relationships_from_type ON object_relationships(from_instance_id, relationship_type);
CREATE INDEX IF NOT EXISTS idx_object_relationships_to_type ON object_relationships(to_instance_id, relationship_type);
CREATE INDEX IF NOT EXISTS idx_object_relationships_from_name ON object_relationships(from_instance_id, relationship_name);
CREATE INDEX IF NOT EXISTS idx_object_relationships_to_name ON object_relationships(to_instance_id, relationship_name);

-- Index for checking relationship existence
CREATE INDEX IF NOT EXISTS idx_object_relationships_from_to_type 
ON object_relationships(from_instance_id, to_instance_id, relationship_type);

-- Unique constraint to prevent duplicate relationships
CREATE UNIQUE INDEX IF NOT EXISTS idx_object_relationships_unique 
ON object_relationships(from_instance_id, to_instance_id, relationship_type, relationship_name);

-- Add foreign key constraints to object_instances table
ALTER TABLE object_relationships 
ADD CONSTRAINT fk_object_relationships_from_instance 
FOREIGN KEY (from_instance_id) REFERENCES object_instances(id) ON DELETE CASCADE;

ALTER TABLE object_relationships 
ADD CONSTRAINT fk_object_relationships_to_instance 
FOREIGN KEY (to_instance_id) REFERENCES object_instances(id) ON DELETE CASCADE;

-- Add check constraint to prevent self-relationships for certain types
ALTER TABLE object_relationships 
ADD CONSTRAINT chk_object_relationships_no_self_reference 
CHECK (from_instance_id != to_instance_id OR relationship_type = 'self_reference');

-- Add comments
COMMENT ON TABLE object_relationships IS 'Stores relationships between object instances with referential integrity';
COMMENT ON COLUMN object_relationships.id IS 'Unique identifier for each relationship';
COMMENT ON COLUMN object_relationships.from_instance_id IS 'Source object instance ID';
COMMENT ON COLUMN object_relationships.to_instance_id IS 'Target object instance ID';
COMMENT ON COLUMN object_relationships.relationship_type IS 'Type of relationship (one_to_one, one_to_many, many_to_many)';
COMMENT ON COLUMN object_relationships.relationship_name IS 'Name of the relationship as defined in schema';
COMMENT ON COLUMN object_relationships.created_at IS 'When this relationship was created';
COMMENT ON COLUMN object_relationships.created_by IS 'User who created this relationship';