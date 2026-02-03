-- Create object_instances table for storing object instance data
CREATE TABLE IF NOT EXISTS object_instances (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    object_type VARCHAR(100) NOT NULL,
    data JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_object_instances_object_type ON object_instances(object_type);
CREATE INDEX IF NOT EXISTS idx_object_instances_created_at ON object_instances(created_at);
CREATE INDEX IF NOT EXISTS idx_object_instances_updated_at ON object_instances(updated_at);
CREATE INDEX IF NOT EXISTS idx_object_instances_created_by ON object_instances(created_by);
CREATE INDEX IF NOT EXISTS idx_object_instances_type_created ON object_instances(object_type, created_at DESC);

-- Create GIN index for JSONB data queries
CREATE INDEX IF NOT EXISTS idx_object_instances_data_gin ON object_instances USING GIN (data);

-- Create partial indexes for common JSONB queries (examples)
-- These would be created based on actual usage patterns
CREATE INDEX IF NOT EXISTS idx_object_instances_email 
ON object_instances USING GIN ((data->>'email')) 
WHERE data ? 'email';

CREATE INDEX IF NOT EXISTS idx_object_instances_name 
ON object_instances USING GIN ((data->>'name')) 
WHERE data ? 'name';

CREATE INDEX IF NOT EXISTS idx_object_instances_status 
ON object_instances USING GIN ((data->>'status')) 
WHERE data ? 'status';

-- Add foreign key constraint to objects table (optional, for referential integrity)
-- ALTER TABLE object_instances 
-- ADD CONSTRAINT fk_object_instances_object_type 
-- FOREIGN KEY (object_type) REFERENCES objects(name);

-- Add comments
COMMENT ON TABLE object_instances IS 'Stores object instance data with flexible JSONB structure';
COMMENT ON COLUMN object_instances.id IS 'Unique identifier for each object instance';
COMMENT ON COLUMN object_instances.object_type IS 'Type of object (references objects.name)';
COMMENT ON COLUMN object_instances.data IS 'JSON data containing all field values';
COMMENT ON COLUMN object_instances.created_at IS 'When this instance was created';
COMMENT ON COLUMN object_instances.updated_at IS 'When this instance was last updated';
COMMENT ON COLUMN object_instances.created_by IS 'User who created this instance';
COMMENT ON COLUMN object_instances.updated_by IS 'User who last updated this instance';