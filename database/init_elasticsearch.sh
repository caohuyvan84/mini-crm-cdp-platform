#!/bin/bash

# Mini CRM/CDP Platform - Elasticsearch Initialization Script
# Sets up Elasticsearch cluster with proper indexing for object instance data
# and configures PostgreSQL synchronization

set -e

echo "🔍 Initializing Elasticsearch for Mini CRM/CDP Platform..."

# Configuration
ELASTICSEARCH_HOST="http://localhost:9200"
ELASTICSEARCH_USER="elastic"
ELASTICSEARCH_PASSWORD="elasticsearch_password_change_me"
CONFIG_DIR="$(dirname "$0")/config"

# Wait for Elasticsearch to be ready
echo "⏳ Waiting for Elasticsearch cluster to be ready..."
until curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" -f "$ELASTICSEARCH_HOST/_cluster/health?wait_for_status=yellow&timeout=60s" > /dev/null 2>&1; do
    echo "Waiting for Elasticsearch..."
    sleep 5
done

echo "✅ Elasticsearch cluster is ready!"

# Function to create index template
create_index_template() {
    local template_name=$1
    local template_file=$2
    
    echo "📋 Creating index template: $template_name"
    
    if ! curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
        -X PUT "$ELASTICSEARCH_HOST/_index_template/$template_name" \
        -H "Content-Type: application/json" \
        -d "@$template_file" \
        --fail --silent --show-error; then
        echo "❌ Failed to create index template: $template_name"
        return 1
    fi
    
    echo "✅ Index template created: $template_name"
}

# Function to create index
create_index() {
    local index_name=$1
    local settings_file=$2
    
    echo "📊 Creating index: $index_name"
    
    # Check if index already exists
    if curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
        -f "$ELASTICSEARCH_HOST/$index_name" > /dev/null 2>&1; then
        echo "ℹ️  Index $index_name already exists, skipping creation"
        return 0
    fi
    
    if [ -f "$settings_file" ]; then
        curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
            -X PUT "$ELASTICSEARCH_HOST/$index_name" \
            -H "Content-Type: application/json" \
            -d "@$settings_file" \
            --fail --silent --show-error
    else
        curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
            -X PUT "$ELASTICSEARCH_HOST/$index_name" \
            --fail --silent --show-error
    fi
    
    echo "✅ Index created: $index_name"
}

# Create index templates from JSON file
echo "📋 Setting up index templates..."

# Extract and create each template from the JSON file
jq -r 'keys[]' "$CONFIG_DIR/elasticsearch-index-templates.json" | while read template_name; do
    echo "Creating template: $template_name"
    
    # Extract template configuration
    jq ".\"$template_name\"" "$CONFIG_DIR/elasticsearch-index-templates.json" > "/tmp/$template_name.json"
    
    # Create the template
    if ! curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
        -X PUT "$ELASTICSEARCH_HOST/_index_template/$template_name" \
        -H "Content-Type: application/json" \
        -d "@/tmp/$template_name.json" \
        --fail --silent --show-error; then
        echo "❌ Failed to create template: $template_name"
    else
        echo "✅ Template created: $template_name"
    fi
    
    # Clean up temp file
    rm -f "/tmp/$template_name.json"
done

# Create initial indexes
echo "📊 Creating initial indexes..."

# Create object schemas index
create_index "object-schemas" ""

# Create object relationships index  
create_index "object-relationships" ""

# Create sample object instance indexes for common CRM objects
create_index "object-instances-contact" ""
create_index "object-instances-lead" ""
create_index "object-instances-opportunity" ""
create_index "object-instances-account" ""
create_index "object-instances-ticket" ""

# Set up index lifecycle policies
echo "🔄 Setting up index lifecycle policies..."

# ILM policy for object instances (hot-warm-cold-delete)
curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
    -X PUT "$ELASTICSEARCH_HOST/_ilm/policy/object-instances-policy" \
    -H "Content-Type: application/json" \
    -d '{
        "policy": {
            "phases": {
                "hot": {
                    "actions": {
                        "rollover": {
                            "max_size": "10GB",
                            "max_age": "30d"
                        }
                    }
                },
                "warm": {
                    "min_age": "30d",
                    "actions": {
                        "allocate": {
                            "number_of_replicas": 0
                        }
                    }
                },
                "cold": {
                    "min_age": "90d",
                    "actions": {
                        "allocate": {
                            "number_of_replicas": 0
                        }
                    }
                },
                "delete": {
                    "min_age": "365d"
                }
            }
        }
    }' \
    --fail --silent --show-error

echo "✅ ILM policy created for object instances"

# Create search aliases for easier querying
echo "🔗 Setting up search aliases..."

# Alias for all object instances
curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
    -X POST "$ELASTICSEARCH_HOST/_aliases" \
    -H "Content-Type: application/json" \
    -d '{
        "actions": [
            {
                "add": {
                    "index": "object-instances-*",
                    "alias": "all-object-instances"
                }
            }
        ]
    }' \
    --fail --silent --show-error

echo "✅ Search aliases created"

# Set up PostgreSQL synchronization pipeline settings
echo "🔄 Setting up PostgreSQL synchronization pipeline..."

# Create pipeline for data transformation
curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
    -X PUT "$ELASTICSEARCH_HOST/_ingest/pipeline/object-instance-pipeline" \
    -H "Content-Type: application/json" \
    -d '{
        "description": "Pipeline for processing object instance data from PostgreSQL",
        "processors": [
            {
                "set": {
                    "field": "indexed_at",
                    "value": "{{_ingest.timestamp}}"
                }
            },
            {
                "script": {
                    "lang": "painless",
                    "source": "if (ctx.parsed_data != null) { ctx.searchable_text = ctx.parsed_data.values().stream().filter(v -> v != null).map(v -> v.toString()).collect(Collectors.joining(\" \")); }"
                }
            }
        ]
    }' \
    --fail --silent --show-error

echo "✅ Ingest pipeline created for PostgreSQL synchronization"

# Create index settings for optimal search performance
echo "⚙️  Configuring search optimization settings..."

# Update cluster settings for better search performance
curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
    -X PUT "$ELASTICSEARCH_HOST/_cluster/settings" \
    -H "Content-Type: application/json" \
    -d '{
        "persistent": {
            "search.max_buckets": 65536,
            "search.default_search_timeout": "30s",
            "indices.memory.index_buffer_size": "20%",
            "indices.memory.min_index_buffer_size": "96mb"
        }
    }' \
    --fail --silent --show-error

echo "✅ Search optimization settings configured"

# Verify cluster health
echo "🏥 Checking cluster health..."
curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
    "$ELASTICSEARCH_HOST/_cluster/health?pretty" \
    --fail --silent --show-error

# Display created indexes
echo "📋 Current indexes:"
curl -u "$ELASTICSEARCH_USER:$ELASTICSEARCH_PASSWORD" \
    "$ELASTICSEARCH_HOST/_cat/indices?v" \
    --fail --silent --show-error

# Wait for PostgreSQL to be ready and create synchronization trigger
echo "🔄 Setting up PostgreSQL synchronization triggers..."

# Wait for PostgreSQL
until pg_isready -h localhost -p 5432 -U crm_user > /dev/null 2>&1; do
    echo "Waiting for PostgreSQL..."
    sleep 5
done

# Create PostgreSQL function for Elasticsearch synchronization notification
PGPASSWORD=crm_password_change_me psql -h localhost -p 5432 -U crm_user -d mini_crm_cdp << 'EOF'
-- Create function to notify Elasticsearch of changes
CREATE OR REPLACE FUNCTION notify_elasticsearch_sync()
RETURNS TRIGGER AS $$
BEGIN
    -- Notify Logstash about data changes
    PERFORM pg_notify('elasticsearch_sync', 
        json_build_object(
            'table', TG_TABLE_NAME,
            'operation', TG_OP,
            'id', COALESCE(NEW.id, OLD.id),
            'timestamp', EXTRACT(EPOCH FROM NOW())
        )::text
    );
    
    RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;

-- Create triggers for object_instances table
DROP TRIGGER IF EXISTS elasticsearch_sync_trigger ON object_instances;
CREATE TRIGGER elasticsearch_sync_trigger
    AFTER INSERT OR UPDATE OR DELETE ON object_instances
    FOR EACH ROW EXECUTE FUNCTION notify_elasticsearch_sync();

-- Create triggers for objects table
DROP TRIGGER IF EXISTS elasticsearch_sync_trigger ON objects;
CREATE TRIGGER elasticsearch_sync_trigger
    AFTER INSERT OR UPDATE OR DELETE ON objects
    FOR EACH ROW EXECUTE FUNCTION notify_elasticsearch_sync();

-- Create triggers for object_relationships table
DROP TRIGGER IF EXISTS elasticsearch_sync_trigger ON object_relationships;
CREATE TRIGGER elasticsearch_sync_trigger
    AFTER INSERT OR UPDATE OR DELETE ON object_relationships
    FOR EACH ROW EXECUTE FUNCTION notify_elasticsearch_sync();

EOF

echo "✅ PostgreSQL synchronization triggers created"

echo ""
echo "🎉 Elasticsearch initialization completed successfully!"
echo ""
echo "📊 Elasticsearch Dashboard: http://localhost:5601"
echo "🔍 Elasticsearch API: $ELASTICSEARCH_HOST"
echo "👤 Username: $ELASTICSEARCH_USER"
echo "🔑 Password: $ELASTICSEARCH_PASSWORD"
echo ""
echo "📝 Next steps:"
echo "   1. Start Logstash for PostgreSQL synchronization"
echo "   2. Configure your application to use Elasticsearch for search"
echo "   3. Monitor cluster health and performance"
echo "   4. Run validation script: python3 validate_elasticsearch_setup.py"