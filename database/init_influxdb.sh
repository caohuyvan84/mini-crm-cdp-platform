#!/bin/bash

# InfluxDB Initialization Script for Mini CRM/CDP Audit Logging
# Sets up database, retention policies, and initial configuration

set -e

echo "Starting InfluxDB initialization for Mini CRM/CDP audit logging..."

# Configuration variables
INFLUXDB_HOST="localhost"
INFLUXDB_PORT="8086"
INFLUXDB_USERNAME="admin"
INFLUXDB_PASSWORD="influxdb_password_change_me"
INFLUXDB_ORG="mini-crm"
INFLUXDB_BUCKET="audit-logs"
INFLUXDB_TOKEN="mini-crm-audit-token-change-me"

# Wait for InfluxDB to be ready
echo "Waiting for InfluxDB to be ready..."
until curl -f http://${INFLUXDB_HOST}:${INFLUXDB_PORT}/ping > /dev/null 2>&1; do
    echo "InfluxDB is not ready yet. Waiting..."
    sleep 5
done

echo "InfluxDB is ready. Starting configuration..."

# Check if setup is already completed
if influx ping --host http://${INFLUXDB_HOST}:${INFLUXDB_PORT} > /dev/null 2>&1; then
    echo "InfluxDB setup already completed."
else
    echo "Setting up InfluxDB initial configuration..."
    
    # Setup InfluxDB with initial user and organization
    influx setup \
        --host http://${INFLUXDB_HOST}:${INFLUXDB_PORT} \
        --username ${INFLUXDB_USERNAME} \
        --password ${INFLUXDB_PASSWORD} \
        --org ${INFLUXDB_ORG} \
        --bucket ${INFLUXDB_BUCKET} \
        --token ${INFLUXDB_TOKEN} \
        --force
fi

# Set environment variables for subsequent commands
export INFLUX_HOST=http://${INFLUXDB_HOST}:${INFLUXDB_PORT}
export INFLUX_TOKEN=${INFLUXDB_TOKEN}
export INFLUX_ORG=${INFLUXDB_ORG}

echo "Creating retention policies for compliance requirements..."

# Create 7-year retention policy for audit logs (compliance requirement)
influx bucket create \
    --name audit-logs-7y \
    --retention 61320h \
    --description "7-year retention for audit logs (compliance)" \
    --org ${INFLUXDB_ORG} || echo "Bucket audit-logs-7y already exists"

# Create 1-year retention policy for performance metrics
influx bucket create \
    --name performance-metrics \
    --retention 8760h \
    --description "1-year retention for performance metrics" \
    --org ${INFLUXDB_ORG} || echo "Bucket performance-metrics already exists"

# Create 90-day retention policy for debug logs
influx bucket create \
    --name debug-logs \
    --retention 2160h \
    --description "90-day retention for debug logs" \
    --org ${INFLUXDB_ORG} || echo "Bucket debug-logs already exists"

echo "Creating API tokens for different services..."

# Create token for audit service (write access to audit buckets)
AUDIT_TOKEN=$(influx auth create \
    --org ${INFLUXDB_ORG} \
    --description "Audit Service Token" \
    --write-bucket audit-logs \
    --write-bucket audit-logs-7y \
    --read-bucket audit-logs \
    --read-bucket audit-logs-7y \
    --json | jq -r '.token')

echo "Audit Service Token: ${AUDIT_TOKEN}"

# Create token for monitoring service (write access to performance metrics)
MONITORING_TOKEN=$(influx auth create \
    --org ${INFLUXDB_ORG} \
    --description "Monitoring Service Token" \
    --write-bucket performance-metrics \
    --read-bucket performance-metrics \
    --json | jq -r '.token')

echo "Monitoring Service Token: ${MONITORING_TOKEN}"

# Create read-only token for reporting and analytics
READONLY_TOKEN=$(influx auth create \
    --org ${INFLUXDB_ORG} \
    --description "Read-Only Analytics Token" \
    --read-bucket audit-logs \
    --read-bucket audit-logs-7y \
    --read-bucket performance-metrics \
    --json | jq -r '.token')

echo "Read-Only Analytics Token: ${READONLY_TOKEN}"

echo "Setting up continuous queries for data aggregation..."

# Create task for hourly audit event aggregation
cat > /tmp/audit_hourly_aggregation.flux << 'EOF'
option task = {
    name: "audit_hourly_aggregation",
    every: 1h,
    offset: 5m
}

from(bucket: "audit-logs")
    |> range(start: -1h)
    |> filter(fn: (r) => r._measurement == "audit_events")
    |> group(columns: ["user_id", "action", "resource_type", "audit_category"])
    |> aggregateWindow(every: 1h, fn: count, createEmpty: false)
    |> set(key: "_measurement", value: "audit_events_hourly")
    |> to(bucket: "audit-logs-7y")
EOF

influx task create --file /tmp/audit_hourly_aggregation.flux --org ${INFLUXDB_ORG}

# Create task for daily audit summary
cat > /tmp/audit_daily_summary.flux << 'EOF'
option task = {
    name: "audit_daily_summary",
    every: 1d,
    offset: 1h
}

from(bucket: "audit-logs")
    |> range(start: -1d)
    |> filter(fn: (r) => r._measurement == "audit_events")
    |> group(columns: ["audit_category", "risk_level"])
    |> aggregateWindow(every: 1d, fn: count, createEmpty: false)
    |> set(key: "_measurement", value: "audit_events_daily")
    |> to(bucket: "audit-logs-7y")
EOF

influx task create --file /tmp/audit_daily_summary.flux --org ${INFLUXDB_ORG}

echo "Creating alerting rules for security events..."

# Create notification endpoint for security alerts (webhook example)
cat > /tmp/security_alerts_endpoint.json << 'EOF'
{
    "name": "security-alerts-webhook",
    "description": "Webhook for security alerts",
    "type": "http",
    "url": "http://localhost:8080/api/v1/alerts/security",
    "method": "POST",
    "headers": {
        "Content-Type": "application/json",
        "Authorization": "Bearer security-alert-token"
    }
}
EOF

# Create check for high-risk audit events
cat > /tmp/high_risk_events_check.flux << 'EOF'
option task = {
    name: "high_risk_events_check",
    every: 5m
}

from(bucket: "audit-logs")
    |> range(start: -5m)
    |> filter(fn: (r) => r._measurement == "audit_events")
    |> filter(fn: (r) => r.risk_level == "high")
    |> group(columns: ["user_id", "action", "resource_type"])
    |> aggregateWindow(every: 5m, fn: count, createEmpty: false)
    |> filter(fn: (r) => r._value > 10)
    |> map(fn: (r) => ({
        r with
        _level: "crit",
        _message: "High number of high-risk audit events detected: ${r._value} events in 5 minutes"
    }))
EOF

echo "Setting up data retention and cleanup policies..."

# Create task for old data cleanup (beyond retention period)
cat > /tmp/data_cleanup.flux << 'EOF'
option task = {
    name: "data_cleanup",
    every: 1d,
    offset: 2h
}

// Delete data older than 7 years from audit-logs bucket
from(bucket: "audit-logs")
    |> range(start: -2555d, stop: -2555d)
    |> drop()

// Delete aggregated data older than 10 years
from(bucket: "audit-logs-7y")
    |> range(start: -3650d, stop: -3650d)
    |> filter(fn: (r) => r._measurement =~ /.*_hourly$/ or r._measurement =~ /.*_daily$/)
    |> drop()
EOF

influx task create --file /tmp/data_cleanup.flux --org ${INFLUXDB_ORG}

echo "Creating indexes for better query performance..."

# Note: InfluxDB 2.x automatically creates indexes for tags
# The following are recommendations for optimal schema design

cat > /tmp/schema_recommendations.md << 'EOF'
# InfluxDB Schema Recommendations for Audit Logging

## Tags (Indexed Fields - Use for Filtering)
- user_id: User identifier
- action: Action performed (create, read, update, delete, etc.)
- resource_type: Type of resource (object, schema, user, etc.)
- audit_category: Category of audit event (create, read, update, delete, authentication, authorization)
- risk_level: Risk level (low, medium, high)
- ip_address: Client IP address
- session_id: Session identifier

## Fields (Non-Indexed - Use for Data Storage)
- resource_id: Specific resource identifier
- user_agent: Client user agent
- correlation_id: Request correlation ID
- old_values: Previous values (JSON)
- new_values: New values (JSON)
- request_id: Request identifier
- service_name: Service that generated the event
- endpoint: API endpoint
- response_code: HTTP response code
- duration_ms: Request duration in milliseconds
- error_message: Error message if applicable

## Measurements
- audit_events: Raw audit events
- audit_events_hourly: Hourly aggregated events
- audit_events_daily: Daily aggregated events

## Best Practices
1. Use tags for fields you'll filter on frequently
2. Keep tag cardinality reasonable (< 100k unique values per tag)
3. Use fields for high-cardinality data and actual values
4. Use appropriate data types (string, float, integer, boolean)
5. Include timestamp in nanosecond precision for ordering
EOF

echo "InfluxDB initialization completed successfully!"
echo ""
echo "=== Configuration Summary ==="
echo "Organization: ${INFLUXDB_ORG}"
echo "Main Bucket: ${INFLUXDB_BUCKET}"
echo "Retention Buckets:"
echo "  - audit-logs-7y (7 years retention)"
echo "  - performance-metrics (1 year retention)"
echo "  - debug-logs (90 days retention)"
echo ""
echo "=== API Tokens ==="
echo "Audit Service Token: ${AUDIT_TOKEN}"
echo "Monitoring Service Token: ${MONITORING_TOKEN}"
echo "Read-Only Analytics Token: ${READONLY_TOKEN}"
echo ""
echo "=== Next Steps ==="
echo "1. Update application configurations with the appropriate tokens"
echo "2. Configure Kafka Connect with InfluxDB sink connector"
echo "3. Set up Grafana dashboards for audit log visualization"
echo "4. Configure alerting rules for security events"
echo ""
echo "InfluxDB is ready for audit logging!"

# Save tokens to file for reference
cat > /tmp/influxdb_tokens.env << EOF
INFLUXDB_AUDIT_TOKEN=${AUDIT_TOKEN}
INFLUXDB_MONITORING_TOKEN=${MONITORING_TOKEN}
INFLUXDB_READONLY_TOKEN=${READONLY_TOKEN}
EOF

echo "Tokens saved to /tmp/influxdb_tokens.env"