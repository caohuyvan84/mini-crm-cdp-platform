#!/bin/bash

# Simple Redis Cluster Test Script
# Tests basic functionality of the Redis cluster setup

set -e

echo "=== Redis Cluster Basic Test ==="

REDIS_PASSWORD="redis_cluster_password_change_me"

# Test if Redis nodes are running
echo "Testing Redis node connectivity..."

for port in 7001 7002 7003 7004 7005 7006; do
    if redis-cli -p $port -a $REDIS_PASSWORD ping > /dev/null 2>&1; then
        echo "✓ Redis node on port $port is responding"
    else
        echo "✗ Redis node on port $port is not responding"
        exit 1
    fi
done

# Test cluster functionality
echo "Testing cluster operations..."

# Set a test key
redis-cli -c -p 7001 -a $REDIS_PASSWORD set test_cluster_key "test_value" > /dev/null

# Get the test key from different nodes
for port in 7001 7002 7003; do
    value=$(redis-cli -c -p $port -a $REDIS_PASSWORD get test_cluster_key 2>/dev/null)
    if [ "$value" = "test_value" ]; then
        echo "✓ Cluster key retrieval successful from port $port"
    else
        echo "✗ Cluster key retrieval failed from port $port"
        exit 1
    fi
done

# Clean up test key
redis-cli -c -p 7001 -a $REDIS_PASSWORD del test_cluster_key > /dev/null

# Test cache expiration
echo "Testing cache expiration..."
redis-cli -c -p 7001 -a $REDIS_PASSWORD set test_ttl_key "test_value" EX 2 > /dev/null
sleep 1
value=$(redis-cli -c -p 7001 -a $REDIS_PASSWORD get test_ttl_key 2>/dev/null)
if [ "$value" = "test_value" ]; then
    echo "✓ TTL key exists before expiration"
else
    echo "✗ TTL key missing before expiration"
    exit 1
fi

sleep 2
value=$(redis-cli -c -p 7001 -a $REDIS_PASSWORD get test_ttl_key 2>/dev/null)
if [ -z "$value" ] || [ "$value" = "(nil)" ]; then
    echo "✓ TTL key expired correctly"
else
    echo "✗ TTL key did not expire"
    exit 1
fi

echo "✓ All Redis cluster tests passed successfully!"
echo ""
echo "Redis cluster is ready for use with the Mini CRM/CDP platform."
echo "Connection details:"
echo "- Cluster nodes: 7001, 7002, 7003, 7004, 7005, 7006"
echo "- Password: $REDIS_PASSWORD"
echo "- Example connection: redis-cli -c -p 7001 -a $REDIS_PASSWORD"