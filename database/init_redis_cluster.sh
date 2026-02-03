#!/bin/bash

# Redis Cluster Initialization Script for Mini CRM/CDP Platform
# This script sets up and validates the Redis cluster configuration

set -e

echo "=== Redis Cluster Setup for Mini CRM/CDP Platform ==="

# Configuration
REDIS_PASSWORD="redis_cluster_password_change_me"
SENTINEL_PASSWORD="sentinel_password_change_me"
CLUSTER_NODES="127.0.0.1:7001 127.0.0.1:7002 127.0.0.1:7003 127.0.0.1:7004 127.0.0.1:7005 127.0.0.1:7006"

# Function to check if Redis node is ready
check_redis_node() {
    local port=$1
    echo "Checking Redis node on port $port..."
    
    for i in {1..30}; do
        if redis-cli -p $port -a $REDIS_PASSWORD ping > /dev/null 2>&1; then
            echo "Redis node on port $port is ready"
            return 0
        fi
        echo "Waiting for Redis node on port $port... (attempt $i/30)"
        sleep 2
    done
    
    echo "ERROR: Redis node on port $port failed to start"
    return 1
}

# Function to create Redis cluster
create_cluster() {
    echo "Creating Redis cluster..."
    
    # Wait for all nodes to be ready
    for port in 7001 7002 7003 7004 7005 7006; do
        check_redis_node $port
    done
    
    echo "All Redis nodes are ready. Creating cluster..."
    
    # Create the cluster with 3 masters and 3 replicas
    redis-cli -a $REDIS_PASSWORD --cluster create \
        127.0.0.1:7001 \
        127.0.0.1:7002 \
        127.0.0.1:7003 \
        127.0.0.1:7004 \
        127.0.0.1:7005 \
        127.0.0.1:7006 \
        --cluster-replicas 1 \
        --cluster-yes
    
    if [ $? -eq 0 ]; then
        echo "Redis cluster created successfully"
    else
        echo "ERROR: Failed to create Redis cluster"
        return 1
    fi
}

# Function to validate cluster
validate_cluster() {
    echo "Validating Redis cluster..."
    
    # Check cluster info
    redis-cli -p 7001 -a $REDIS_PASSWORD cluster info
    
    # Check cluster nodes
    echo "Cluster nodes:"
    redis-cli -p 7001 -a $REDIS_PASSWORD cluster nodes
    
    # Test cluster functionality
    echo "Testing cluster functionality..."
    
    # Set test keys on different nodes
    redis-cli -p 7001 -a $REDIS_PASSWORD set test_key_1 "test_value_1"
    redis-cli -p 7002 -a $REDIS_PASSWORD set test_key_2 "test_value_2"
    redis-cli -p 7003 -a $REDIS_PASSWORD set test_key_3 "test_value_3"
    
    # Retrieve test keys
    val1=$(redis-cli -p 7001 -a $REDIS_PASSWORD get test_key_1)
    val2=$(redis-cli -p 7002 -a $REDIS_PASSWORD get test_key_2)
    val3=$(redis-cli -p 7003 -a $REDIS_PASSWORD get test_key_3)
    
    if [ "$val1" = "test_value_1" ] && [ "$val2" = "test_value_2" ] && [ "$val3" = "test_value_3" ]; then
        echo "Cluster functionality test PASSED"
    else
        echo "ERROR: Cluster functionality test FAILED"
        return 1
    fi
    
    # Clean up test keys
    redis-cli -p 7001 -a $REDIS_PASSWORD del test_key_1
    redis-cli -p 7002 -a $REDIS_PASSWORD del test_key_2
    redis-cli -p 7003 -a $REDIS_PASSWORD del test_key_3
}

# Function to setup cache expiration policies
setup_cache_policies() {
    echo "Setting up cache expiration policies..."
    
    # Configure memory policies for each node
    for port in 7001 7002 7003 7004 7005 7006; do
        echo "Configuring memory policy for node $port..."
        redis-cli -p $port -a $REDIS_PASSWORD config set maxmemory-policy allkeys-lru
        redis-cli -p $port -a $REDIS_PASSWORD config set maxmemory 512mb
        redis-cli -p $port -a $REDIS_PASSWORD config rewrite
    done
    
    echo "Cache policies configured successfully"
}

# Function to test failover
test_failover() {
    echo "Testing Redis cluster failover capabilities..."
    
    # Get current master nodes
    echo "Current cluster state:"
    redis-cli -p 7001 -a $REDIS_PASSWORD cluster nodes | grep master
    
    echo "Failover test completed (manual failover testing required)"
}

# Function to setup monitoring
setup_monitoring() {
    echo "Setting up Redis monitoring..."
    
    # Enable slow log on all nodes
    for port in 7001 7002 7003 7004 7005 7006; do
        redis-cli -p $port -a $REDIS_PASSWORD config set slowlog-log-slower-than 10000
        redis-cli -p $port -a $REDIS_PASSWORD config set slowlog-max-len 128
    done
    
    echo "Monitoring configuration completed"
}

# Main execution
main() {
    echo "Starting Redis cluster initialization..."
    
    # Check if Docker Compose is running
    if ! docker-compose -f database/docker-compose.yml ps | grep -q "redis-node"; then
        echo "Starting Redis cluster with Docker Compose..."
        docker-compose -f database/docker-compose.yml up -d redis-node-1 redis-node-2 redis-node-3 redis-node-4 redis-node-5 redis-node-6
        sleep 10
    fi
    
    # Create cluster
    create_cluster
    
    # Validate cluster
    validate_cluster
    
    # Setup cache policies
    setup_cache_policies
    
    # Setup monitoring
    setup_monitoring
    
    # Test failover capabilities
    test_failover
    
    echo "=== Redis Cluster Setup Completed Successfully ==="
    echo ""
    echo "Cluster Information:"
    echo "- Master nodes: 7001, 7002, 7003"
    echo "- Replica nodes: 7004, 7005, 7006"
    echo "- Sentinel ports: 26379, 26380, 26381"
    echo "- Password: $REDIS_PASSWORD"
    echo ""
    echo "Connection examples:"
    echo "redis-cli -c -p 7001 -a $REDIS_PASSWORD"
    echo "redis-cli -p 26379 -a $SENTINEL_PASSWORD"
    echo ""
    echo "Configuration files:"
    echo "- Main config: database/config/redis-cluster.conf"
    echo "- Connection pool: database/config/redis-connection-pool.json"
    echo "- Sentinel config: database/config/sentinel.conf"
}

# Execute main function
main "$@"