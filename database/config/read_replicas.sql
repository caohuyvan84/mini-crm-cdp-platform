-- PostgreSQL Read Replica Configuration
-- Mini CRM/CDP Platform Read Replica Setup

-- Primary Database Configuration (postgresql.conf settings)
-- These settings should be applied to the primary PostgreSQL server

-- WAL Configuration for Streaming Replication
-- wal_level = replica                     # Enable WAL for replication
-- max_wal_senders = 10                   # Maximum number of WAL sender processes
-- max_replication_slots = 10             # Maximum number of replication slots
-- wal_keep_segments = 64                 # Keep WAL segments for replicas
-- archive_mode = on                      # Enable WAL archiving
-- archive_command = 'cp %p /var/lib/postgresql/wal_archive/%f'

-- Hot Standby Configuration for Read Replicas
-- hot_standby = on                       # Enable hot standby mode
-- max_standby_streaming_delay = 30s      # Maximum delay for streaming
-- max_standby_archive_delay = 60s        # Maximum delay for archive recovery
-- wal_receiver_status_interval = 10s     # Status update interval
-- hot_standby_feedback = on              # Send feedback to primary

-- Create replication user for read replicas
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'replicator') THEN
        CREATE ROLE replicator WITH REPLICATION LOGIN PASSWORD 'replica_password_change_me';
    END IF;
END
$$;

-- Grant necessary permissions to replication user
GRANT CONNECT ON DATABASE postgres TO replicator;

-- Create read-only user for application connections to replicas
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'crm_readonly') THEN
        CREATE ROLE crm_readonly WITH LOGIN PASSWORD 'readonly_password_change_me';
    END IF;
END
$$;

-- Grant read-only permissions to all tables
GRANT CONNECT ON DATABASE mini_crm_cdp TO crm_readonly;
GRANT USAGE ON SCHEMA public TO crm_readonly;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO crm_readonly;

-- Ensure future tables also grant SELECT to readonly user
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON TABLES TO crm_readonly;

-- Create function to check replication lag
CREATE OR REPLACE FUNCTION check_replication_lag()
RETURNS TABLE (
    replica_name TEXT,
    client_addr INET,
    state TEXT,
    sent_lsn PG_LSN,
    write_lsn PG_LSN,
    flush_lsn PG_LSN,
    replay_lsn PG_LSN,
    write_lag INTERVAL,
    flush_lag INTERVAL,
    replay_lag INTERVAL,
    sync_state TEXT
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        application_name::TEXT,
        client_addr,
        state::TEXT,
        sent_lsn,
        write_lsn,
        flush_lsn,
        replay_lsn,
        write_lag,
        flush_lag,
        replay_lag,
        sync_state::TEXT
    FROM pg_stat_replication;
END;
$$ LANGUAGE plpgsql;

-- Create view for monitoring replication status
CREATE OR REPLACE VIEW replication_status AS
SELECT 
    application_name as replica_name,
    client_addr,
    state,
    sent_lsn,
    write_lsn,
    flush_lsn,
    replay_lsn,
    write_lag,
    flush_lag,
    replay_lag,
    sync_state,
    CASE 
        WHEN state = 'streaming' AND replay_lag < interval '30 seconds' THEN 'HEALTHY'
        WHEN state = 'streaming' AND replay_lag < interval '2 minutes' THEN 'WARNING'
        WHEN state = 'streaming' THEN 'CRITICAL'
        ELSE 'DISCONNECTED'
    END as health_status
FROM pg_stat_replication;

-- Create function to promote replica to primary (emergency failover)
CREATE OR REPLACE FUNCTION promote_replica_to_primary()
RETURNS TEXT AS $$
BEGIN
    -- This function should be run on the replica server
    -- It will promote the replica to become the new primary
    
    -- Note: This is a placeholder function
    -- Actual promotion should be done using pg_promote() or pg_ctl promote
    -- depending on PostgreSQL version and setup
    
    RETURN 'Replica promotion initiated. Manual intervention required.';
END;
$$ LANGUAGE plpgsql;

-- Create monitoring table for tracking replica performance
CREATE TABLE IF NOT EXISTS replica_monitoring (
    id SERIAL PRIMARY KEY,
    replica_name VARCHAR(100) NOT NULL,
    check_time TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    lag_seconds INTEGER,
    is_connected BOOLEAN,
    last_replay_time TIMESTAMP WITH TIME ZONE,
    status VARCHAR(50)
);

-- Create index for replica monitoring
CREATE INDEX IF NOT EXISTS idx_replica_monitoring_time 
    ON replica_monitoring (check_time DESC);

CREATE INDEX IF NOT EXISTS idx_replica_monitoring_replica 
    ON replica_monitoring (replica_name, check_time DESC);

-- Function to log replica status for monitoring
CREATE OR REPLACE FUNCTION log_replica_status()
RETURNS VOID AS $$
DECLARE
    replica_record RECORD;
BEGIN
    FOR replica_record IN 
        SELECT * FROM replication_status
    LOOP
        INSERT INTO replica_monitoring (
            replica_name,
            lag_seconds,
            is_connected,
            last_replay_time,
            status
        ) VALUES (
            replica_record.replica_name,
            EXTRACT(EPOCH FROM replica_record.replay_lag)::INTEGER,
            replica_record.state = 'streaming',
            CURRENT_TIMESTAMP - replica_record.replay_lag,
            replica_record.health_status
        );
    END LOOP;
END;
$$ LANGUAGE plpgsql;