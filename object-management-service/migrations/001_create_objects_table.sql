-- Create objects table for storing object schemas
CREATE TABLE IF NOT EXISTS objects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    display_name VARCHAR(200) NOT NULL,
    description TEXT,
    fields JSONB NOT NULL DEFAULT '[]'::jsonb,
    relationships JSONB NOT NULL DEFAULT '[]'::jsonb,
    version INTEGER NOT NULL DEFAULT 1,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by UUID NOT NULL
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_objects_name ON objects(name);
CREATE INDEX IF NOT EXISTS idx_objects_name_active ON objects(name, is_active);
CREATE INDEX IF NOT EXISTS idx_objects_name_version ON objects(name, version);
CREATE INDEX IF NOT EXISTS idx_objects_created_at ON objects(created_at);
CREATE INDEX IF NOT EXISTS idx_objects_is_active ON objects(is_active);

-- Create GIN index for JSONB fields
CREATE INDEX IF NOT EXISTS idx_objects_fields_gin ON objects USING GIN (fields);
CREATE INDEX IF NOT EXISTS idx_objects_relationships_gin ON objects USING GIN (relationships);

-- Create unique constraint for active schemas
CREATE UNIQUE INDEX IF NOT EXISTS idx_objects_name_active_unique 
ON objects(name) WHERE is_active = true;

-- Add comments
COMMENT ON TABLE objects IS 'Stores object schema definitions with versioning support';
COMMENT ON COLUMN objects.id IS 'Unique identifier for each schema version';
COMMENT ON COLUMN objects.name IS 'Object type name (e.g., Contact, Ticket)';
COMMENT ON COLUMN objects.display_name IS 'Human-readable name for the object';
COMMENT ON COLUMN objects.description IS 'Optional description of the object';
COMMENT ON COLUMN objects.fields IS 'JSON array of field definitions';
COMMENT ON COLUMN objects.relationships IS 'JSON array of relationship definitions';
COMMENT ON COLUMN objects.version IS 'Schema version number';
COMMENT ON COLUMN objects.is_active IS 'Whether this version is currently active';
COMMENT ON COLUMN objects.created_at IS 'When this schema version was created';
COMMENT ON COLUMN objects.updated_at IS 'When this schema version was last updated';
COMMENT ON COLUMN objects.created_by IS 'User who created this schema version';