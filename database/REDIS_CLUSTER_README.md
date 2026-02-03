# Redis Cluster Configuration for Mini CRM/CDP Platform

## Overview

This Redis cluster configuration provides high-availability caching, session storage, and query optimization for the Mini CRM/CDP platform. The setup includes:

- **6-node Redis cluster** (3 masters + 3 replicas)
- **Redis Sentinel** for automatic failover
- **Connection pooling** for optimal performance
- **Cache expiration policies** for different data types
- **Monitoring and performance metrics**

## Architecture

### Cluster Topology
```
Master Nodes:
- redis-node-1 (port 7001) → Replica: redis-node-4 (port 7004)
- redis-node-2 (port 7002) → Replica: redis-node-5 (port 7005)  
- redis-node-3 (port 7003) → Replica: redis-node-6 (port 7006)

Sentinel Nodes:
- redis-sentinel-1 (port 26379)
- redis-sentinel-2 (port 26380)
- redis-sentinel-3 (port 26381)
```

### Data Distribution
The cluster automatically distributes data across nodes using consistent hashing:
- **Hash slots**: 16384 total slots distributed across 3 master nodes
- **Automatic sharding**: Keys are distributed based on CRC16 hash
- **Replication**: Each master has one replica for high availability

## Configuration Files

### Core Configuration
- `redis-cluster.conf` - Base cluster configuration
- `redis-node-700X.conf` - Individual node configurations
- `sentinel.conf` - Sentinel configuration for failover
- `redis-connection-pool.json` - Application connection settings

### Key Settings
```
Memory Management:
- Max memory per node: 512MB
- Eviction policy: allkeys-lru
- Persistence: AOF + RDB snapshots

Security:
- Password authentication enabled
- Cluster and Sentinel passwords configured
- Network isolation via Docker networks

Performance:
- Connection pooling: 10-100 connections per service
- Command timeout: 3 seconds
- Retry attempts: 3 with exponential backoff
```

## Cache Expiration Policies

### Session Storage
- **Default TTL**: 1 hour (3600 seconds)
- **Max TTL**: 24 hours (86400 seconds)
- **Sliding expiration**: Enabled
- **Key prefix**: `sess:`

### Query Cache
- **Object schemas**: 1 hour (3600 seconds)
- **Object instances**: 10 minutes (600 seconds)
- **User permissions**: 30 minutes (1800 seconds)
- **UI layouts**: 2 hours (7200 seconds)
- **Key prefix**: `qc:`

### User Preferences
- **Default TTL**: 24 hours (86400 seconds)
- **Max TTL**: 7 days (604800 seconds)
- **Key prefix**: `pref:`

### Rate Limiting
- **Window size**: 60 seconds
- **Max requests**: 1000 per window
- **Key prefix**: `rl:`

## Setup Instructions

### 1. Start Redis Cluster
```bash
# Start all Redis nodes
docker-compose -f database/docker-compose.yml up -d redis-node-1 redis-node-2 redis-node-3 redis-node-4 redis-node-5 redis-node-6

# Initialize cluster
./database/init_redis_cluster.sh
```

### 2. Validate Configuration
```bash
# Run validation script
python3 database/validate_redis_cluster.py

# Manual cluster check
redis-cli -c -p 7001 -a redis_cluster_password_change_me cluster info
```

### 3. Start Sentinel Services
```bash
# Start Sentinel nodes for failover
docker-compose -f database/docker-compose.yml up -d redis-sentinel-1 redis-sentinel-2 redis-sentinel-3
```

## Connection Examples

### Golang (Object Management Service)
```go
import (
    "github.com/go-redis/redis/v8"
)

// Cluster client
rdb := redis.NewClusterClient(&redis.ClusterOptions{
    Addrs: []string{
        "localhost:7001",
        "localhost:7002", 
        "localhost:7003",
    },
    Password: "redis_cluster_password_change_me",
    PoolSize: 100,
    MinIdleConns: 10,
})

// With Sentinel failover
sentinel := redis.NewSentinel(&redis.Options{
    Addr: "localhost:26379",
    Password: "sentinel_password_change_me",
})
```

### .NET Core (User Management Service)
```csharp
using StackExchange.Redis;

// Cluster connection
var connection = ConnectionMultiplexer.Connect(new ConfigurationOptions
{
    EndPoints = {
        { "localhost", 7001 },
        { "localhost", 7002 },
        { "localhost", 7003 }
    },
    Password = "redis_cluster_password_change_me",
    ConnectTimeout = 5000,
    SyncTimeout = 3000
});

// With Sentinel
var sentinelConnection = ConnectionMultiplexer.ConnectSentinel(
    "localhost:26379,localhost:26380,localhost:26381",
    "redis-cluster-master"
);
```

## Monitoring and Maintenance

### Health Checks
```bash
# Check cluster status
redis-cli -p 7001 -a redis_cluster_password_change_me cluster info

# Check node health
redis-cli -p 7001 -a redis_cluster_password_change_me ping

# Check Sentinel status
redis-cli -p 26379 -a sentinel_password_change_me sentinel masters
```

### Performance Monitoring
```bash
# Monitor slow queries
redis-cli -p 7001 -a redis_cluster_password_change_me slowlog get 10

# Check memory usage
redis-cli -p 7001 -a redis_cluster_password_change_me info memory

# Monitor connection stats
redis-cli -p 7001 -a redis_cluster_password_change_me info clients
```

### Backup and Recovery
```bash
# Create backup
redis-cli -p 7001 -a redis_cluster_password_change_me bgsave

# Check backup status
redis-cli -p 7001 -a redis_cluster_password_change_me lastsave
```

## Failover Testing

### Manual Failover
```bash
# Trigger manual failover
redis-cli -p 26379 -a sentinel_password_change_me sentinel failover redis-cluster-master

# Check new master
redis-cli -p 26379 -a sentinel_password_change_me sentinel masters
```

### Simulate Node Failure
```bash
# Stop a master node
docker stop mini-crm-redis-node-1

# Monitor automatic failover
redis-cli -p 26379 -a sentinel_password_change_me sentinel masters

# Restart failed node
docker start mini-crm-redis-node-1
```

## Troubleshooting

### Common Issues

1. **Cluster not forming**
   - Check all nodes are running: `docker-compose ps`
   - Verify network connectivity between nodes
   - Check password configuration

2. **High memory usage**
   - Monitor key expiration: `redis-cli -p 7001 -a password info keyspace`
   - Adjust maxmemory-policy if needed
   - Check for memory leaks in application code

3. **Connection timeouts**
   - Increase connection pool size
   - Check network latency between services
   - Monitor slow log for performance issues

4. **Sentinel failover issues**
   - Verify Sentinel quorum (minimum 2 out of 3)
   - Check Sentinel logs for errors
   - Ensure proper network connectivity

### Log Locations
- Redis logs: `/var/log/redis/redis-700X.log`
- Sentinel logs: `/var/log/redis/sentinel.log`
- Docker logs: `docker logs mini-crm-redis-node-X`

## Security Considerations

1. **Password Management**
   - Change default passwords in production
   - Use strong, unique passwords for cluster and Sentinel
   - Rotate passwords regularly

2. **Network Security**
   - Use private networks for Redis communication
   - Implement firewall rules to restrict access
   - Consider TLS encryption for sensitive environments

3. **Access Control**
   - Implement Redis ACLs for fine-grained permissions
   - Use separate users for different services
   - Monitor access patterns and failed authentication attempts

## Performance Tuning

### Memory Optimization
- Adjust `maxmemory` based on available RAM
- Use appropriate data structures (hashes for objects)
- Enable compression for large values

### Network Optimization
- Tune TCP settings for high throughput
- Use connection pooling effectively
- Implement proper retry logic with exponential backoff

### Persistence Optimization
- Balance between RDB and AOF based on requirements
- Adjust `save` intervals for optimal performance
- Consider disabling persistence for pure cache scenarios

## Integration with Services

### Object Management Service (Golang)
- Cache object schemas and frequently accessed instances
- Implement distributed locking for concurrent operations
- Use pipeline operations for bulk data operations

### User Management Service (.NET Core)
- Store user sessions and authentication tokens
- Cache user permissions and role assignments
- Implement rate limiting for API endpoints

### UI Configuration Service (.NET Core)
- Cache layout configurations and user preferences
- Store temporary UI state and form data
- Implement real-time configuration updates

## Maintenance Schedule

### Daily
- Monitor cluster health and performance metrics
- Check error logs for issues
- Verify backup completion

### Weekly
- Review slow log entries
- Analyze memory usage patterns
- Test failover mechanisms

### Monthly
- Update Redis to latest stable version
- Review and rotate passwords
- Perform full backup and recovery test
- Analyze performance trends and optimize configuration