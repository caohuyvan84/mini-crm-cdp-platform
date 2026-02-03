-- PostgreSQL Connection Pooling Configuration
-- Mini CRM/CDP Platform Database Connection Settings

-- Configure connection pooling settings for optimal performance
-- These settings should be applied to postgresql.conf

-- Connection Settings
-- max_connections = 200                    # Maximum number of concurrent connections
-- shared_buffers = 256MB                  # Shared memory for caching
-- effective_cache_size = 1GB              # Estimate of memory available for disk caching

-- Connection Pooling with PgBouncer Configuration
-- This configuration should be used in pgbouncer.ini

-- [databases]
-- crm_primary = host=localhost port=5432 dbname=mini_crm_cdp user=crm_user
-- crm_readonly = host=localhost port=5433 dbname=mini_crm_cdp user=crm_readonly

-- [pgbouncer]
-- listen_port = 6432
-- listen_addr = *
-- auth_type = md5
-- auth_file = /etc/pgbouncer/userlist.txt
-- pool_mode = transaction
-- server_reset_query = DISCARD ALL
-- max_client_conn = 1000
-- default_pool_size = 25
-- min_pool_size = 5
-- reserve_pool_size = 5
-- reserve_pool_timeout = 5
-- max_db_connections = 50
-- max_user_connections = 50

-- Work Memory and Maintenance Settings
-- work_mem = 4MB                          # Memory for sorting and hash operations
-- maintenance_work_mem = 64MB             # Memory for maintenance operations
-- checkpoint_completion_target = 0.9      # Checkpoint completion target

-- WAL Settings for Performance
-- wal_buffers = 16MB                      # WAL buffer size
-- checkpoint_segments = 32                # Number of WAL segments
-- wal_writer_delay = 200ms               # WAL writer delay

-- Query Performance Settings
-- random_page_cost = 1.1                 # Cost of random page access (SSD optimized)
-- seq_page_cost = 1.0                    # Cost of sequential page access
-- cpu_tuple_cost = 0.01                  # Cost of processing each tuple
-- cpu_index_tuple_cost = 0.005           # Cost of processing each index tuple

-- JSONB Performance Settings
-- gin_pending_list_limit = 4MB           # GIN index pending list limit for JSONB

-- Create connection monitoring views
CREATE OR REPLACE VIEW connection_stats AS
SELECT 
    datname as database_name,
    usename as username,
    client_addr,
    state,
    COUNT(*) as connection_count,
    MAX(now() - query_start) as longest_query_duration,
    MAX(now() - state_change) as longest_idle_time
FROM pg_stat_activity 
WHERE datname IS NOT NULL
GROUP BY datname, usename, client_addr, state
ORDER BY connection_count DESC;

-- Create function to monitor connection pool health
CREATE OR REPLACE FUNCTION check_connection_pool_health()
RETURNS TABLE (
    metric_name TEXT,
    current_value BIGINT,
    threshold_value BIGINT,
    status TEXT
) AS $$
BEGIN
    -- Check total connections
    RETURN QUERY
    SELECT 
        'total_connections'::TEXT,
        COUNT(*)::BIGINT,
        200::BIGINT,
        CASE WHEN COUNT(*) > 180 THEN 'WARNING' 
             WHEN COUNT(*) > 190 THEN 'CRITICAL'
             ELSE 'OK' END::TEXT
    FROM pg_stat_activity;
    
    -- Check idle connections
    RETURN QUERY
    SELECT 
        'idle_connections'::TEXT,
        COUNT(*)::BIGINT,
        50::BIGINT,
        CASE WHEN COUNT(*) > 40 THEN 'WARNING'
             WHEN COUNT(*) > 45 THEN 'CRITICAL'
             ELSE 'OK' END::TEXT
    FROM pg_stat_activity 
    WHERE state = 'idle';
    
    -- Check long running queries
    RETURN QUERY
    SELECT 
        'long_running_queries'::TEXT,
        COUNT(*)::BIGINT,
        5::BIGINT,
        CASE WHEN COUNT(*) > 3 THEN 'WARNING'
             WHEN COUNT(*) > 5 THEN 'CRITICAL'
             ELSE 'OK' END::TEXT
    FROM pg_stat_activity 
    WHERE state = 'active' 
    AND now() - query_start > interval '5 minutes';
END;
$$ LANGUAGE plpgsql;