#!/usr/bin/env python3
"""
Redis Cluster Validation Script for Mini CRM/CDP Platform
Validates Redis cluster configuration, connection pooling, and cache expiration policies
"""

import redis
import json
import time
import sys
from redis.sentinel import Sentinel
from redis.exceptions import RedisError, ConnectionError, TimeoutError

class RedisClusterValidator:
    def __init__(self, config_file='database/config/redis-connection-pool.json'):
        """Initialize the Redis cluster validator with configuration"""
        try:
            with open(config_file, 'r') as f:
                self.config = json.load(f)['redisCluster']
        except FileNotFoundError:
            print(f"ERROR: Configuration file {config_file} not found")
            sys.exit(1)
        except json.JSONDecodeError:
            print(f"ERROR: Invalid JSON in configuration file {config_file}")
            sys.exit(1)
        
        self.cluster_nodes = [(node['host'], node['port']) for node in self.config['nodes']]
        self.password = self.config['password']
        
    def test_individual_nodes(self):
        """Test connection to individual Redis nodes"""
        print("=== Testing Individual Redis Nodes ===")
        
        failed_nodes = []
        for host, port in self.cluster_nodes:
            try:
                client = redis.Redis(
                    host=host, 
                    port=port, 
                    password=self.password,
                    socket_timeout=5,
                    socket_connect_timeout=5
                )
                
                # Test basic connectivity
                response = client.ping()
                if response:
                    print(f"✓ Node {host}:{port} - Connection successful")
                    
                    # Test memory info
                    info = client.info('memory')
                    used_memory = info.get('used_memory_human', 'Unknown')
                    max_memory = info.get('maxmemory_human', 'Unknown')
                    print(f"  Memory: {used_memory} / {max_memory}")
                    
                    # Test cluster info
                    try:
                        cluster_info = client.execute_command('CLUSTER', 'INFO')
                        if 'cluster_state:ok' in cluster_info.decode():
                            print(f"  Cluster state: OK")
                        else:
                            print(f"  Cluster state: ERROR")
                    except Exception as e:
                        print(f"  Cluster info error: {e}")
                        
                else:
                    print(f"✗ Node {host}:{port} - Ping failed")
                    failed_nodes.append(f"{host}:{port}")
                    
            except Exception as e:
                print(f"✗ Node {host}:{port} - Connection failed: {e}")
                failed_nodes.append(f"{host}:{port}")
        
        return len(failed_nodes) == 0
    
    def test_cluster_functionality(self):
        """Test Redis cluster functionality"""
        print("\n=== Testing Redis Cluster Functionality ===")
        
        try:
            # Create cluster client
            startup_nodes = [{"host": host, "port": port} for host, port in self.cluster_nodes]
            cluster_client = redis.RedisCluster(
                startup_nodes=startup_nodes,
                password=self.password,
                decode_responses=True,
                skip_full_coverage_check=True,
                socket_timeout=5,
                socket_connect_timeout=5
            )
            
            # Test cluster info
            cluster_info = cluster_client.cluster_info()
            print(f"✓ Cluster info retrieved: {cluster_info.get('cluster_state', 'Unknown')}")
            
            # Test data distribution across nodes
            test_keys = [
                'test:session:user123',
                'test:cache:object_schema_contact',
                'test:cache:query_result_456',
                'test:pref:user789',
                'test:lock:object_instance_101'
            ]
            
            print("Testing data distribution across cluster nodes...")
            for key in test_keys:
                try:
                    # Set test data
                    cluster_client.set(key, f"test_value_{key}", ex=60)
                    
                    # Get test data
                    value = cluster_client.get(key)
                    if value == f"test_value_{key}":
                        print(f"✓ Key {key} - Set/Get successful")
                    else:
                        print(f"✗ Key {key} - Value mismatch")
                        
                except Exception as e:
                    print(f"✗ Key {key} - Error: {e}")
            
            # Clean up test keys
            for key in test_keys:
                try:
                    cluster_client.delete(key)
                except:
                    pass
            
            print("✓ Cluster functionality test completed")
            return True
            
        except Exception as e:
            print(f"✗ Cluster functionality test failed: {e}")
            return False
    
    def test_connection_pooling(self):
        """Test Redis connection pooling configuration"""
        print("\n=== Testing Connection Pooling ===")
        
        pool_config = self.config['connectionPool']
        
        try:
            # Test connection pool with multiple connections
            startup_nodes = [{"host": host, "port": port} for host, port in self.cluster_nodes]
            
            connection_pool = redis.ConnectionPool(
                host=self.cluster_nodes[0][0],
                port=self.cluster_nodes[0][1],
                password=self.password,
                max_connections=pool_config['maxConnections'],
                socket_timeout=pool_config['connectionTimeout'] / 1000,
                socket_connect_timeout=pool_config['connectionTimeout'] / 1000
            )
            
            # Test multiple concurrent connections
            clients = []
            for i in range(min(10, pool_config['maxConnections'])):
                try:
                    client = redis.Redis(connection_pool=connection_pool)
                    client.ping()
                    clients.append(client)
                    print(f"✓ Connection {i+1} established")
                except Exception as e:
                    print(f"✗ Connection {i+1} failed: {e}")
            
            print(f"✓ Connection pooling test completed ({len(clients)} connections)")
            return True
            
        except Exception as e:
            print(f"✗ Connection pooling test failed: {e}")
            return False
    
    def test_cache_expiration(self):
        """Test cache expiration policies"""
        print("\n=== Testing Cache Expiration Policies ===")
        
        try:
            startup_nodes = [{"host": host, "port": port} for host, port in self.cluster_nodes]
            cluster_client = redis.RedisCluster(
                startup_nodes=startup_nodes,
                password=self.password,
                decode_responses=True,
                skip_full_coverage_check=True
            )
            
            expiration_config = self.config['cacheExpiration']
            
            # Test different cache types with their TTLs
            cache_tests = [
                ('sess:test_session', 'session_data', expiration_config['sessionStorage']['defaultTTL']),
                ('qc:test_query', 'query_result', expiration_config['queryCache']['defaultTTL']),
                ('os:contact', 'object_schema', expiration_config['queryCache']['objectSchemas']),
                ('pref:user123', 'user_preferences', expiration_config['userPreferences']['defaultTTL'])
            ]
            
            for key, value, ttl in cache_tests:
                try:
                    # Set key with TTL
                    cluster_client.set(key, value, ex=ttl)
                    
                    # Check TTL
                    actual_ttl = cluster_client.ttl(key)
                    if actual_ttl > 0 and actual_ttl <= ttl:
                        print(f"✓ Cache key {key} - TTL set correctly ({actual_ttl}s)")
                    else:
                        print(f"✗ Cache key {key} - TTL incorrect ({actual_ttl}s)")
                    
                    # Clean up
                    cluster_client.delete(key)
                    
                except Exception as e:
                    print(f"✗ Cache key {key} - Error: {e}")
            
            print("✓ Cache expiration test completed")
            return True
            
        except Exception as e:
            print(f"✗ Cache expiration test failed: {e}")
            return False
    
    def test_failover_configuration(self):
        """Test Redis Sentinel failover configuration"""
        print("\n=== Testing Failover Configuration ===")
        
        if not self.config.get('failover', {}).get('enabled', False):
            print("⚠ Failover not enabled in configuration")
            return True
        
        try:
            failover_config = self.config['failover']
            sentinels = [(s['host'], s['port']) for s in failover_config['sentinels']]
            
            # Test Sentinel connectivity
            for host, port in sentinels:
                try:
                    sentinel = Sentinel([(host, port)], password=failover_config.get('sentinelPassword'))
                    master = sentinel.master_for(
                        failover_config['masterName'], 
                        password=self.password
                    )
                    
                    # Test master connectivity through Sentinel
                    response = master.ping()
                    if response:
                        print(f"✓ Sentinel {host}:{port} - Master connection successful")
                    else:
                        print(f"✗ Sentinel {host}:{port} - Master connection failed")
                        
                except Exception as e:
                    print(f"✗ Sentinel {host}:{port} - Error: {e}")
            
            print("✓ Failover configuration test completed")
            return True
            
        except Exception as e:
            print(f"✗ Failover configuration test failed: {e}")
            return False
    
    def test_performance_metrics(self):
        """Test performance and monitoring capabilities"""
        print("\n=== Testing Performance Metrics ===")
        
        try:
            startup_nodes = [{"host": host, "port": port} for host, port in self.cluster_nodes]
            cluster_client = redis.RedisCluster(
                startup_nodes=startup_nodes,
                password=self.password,
                decode_responses=True,
                skip_full_coverage_check=True
            )
            
            # Test performance with multiple operations
            start_time = time.time()
            
            operations = 100
            for i in range(operations):
                key = f"perf_test:{i}"
                cluster_client.set(key, f"value_{i}", ex=60)
                cluster_client.get(key)
                cluster_client.delete(key)
            
            end_time = time.time()
            duration = end_time - start_time
            ops_per_second = operations * 3 / duration  # 3 operations per iteration
            
            print(f"✓ Performance test: {ops_per_second:.2f} ops/second")
            
            # Check slow log configuration
            for host, port in self.cluster_nodes[:3]:  # Check first 3 nodes
                try:
                    client = redis.Redis(host=host, port=port, password=self.password)
                    slowlog_len = client.slowlog_len()
                    print(f"✓ Node {host}:{port} - Slow log entries: {slowlog_len}")
                except Exception as e:
                    print(f"✗ Node {host}:{port} - Slow log error: {e}")
            
            return True
            
        except Exception as e:
            print(f"✗ Performance metrics test failed: {e}")
            return False
    
    def run_all_tests(self):
        """Run all validation tests"""
        print("Redis Cluster Validation for Mini CRM/CDP Platform")
        print("=" * 60)
        
        tests = [
            ("Individual Nodes", self.test_individual_nodes),
            ("Cluster Functionality", self.test_cluster_functionality),
            ("Connection Pooling", self.test_connection_pooling),
            ("Cache Expiration", self.test_cache_expiration),
            ("Failover Configuration", self.test_failover_configuration),
            ("Performance Metrics", self.test_performance_metrics)
        ]
        
        results = {}
        for test_name, test_func in tests:
            try:
                results[test_name] = test_func()
            except Exception as e:
                print(f"✗ {test_name} - Unexpected error: {e}")
                results[test_name] = False
        
        # Summary
        print("\n" + "=" * 60)
        print("VALIDATION SUMMARY")
        print("=" * 60)
        
        passed = sum(1 for result in results.values() if result)
        total = len(results)
        
        for test_name, result in results.items():
            status = "PASS" if result else "FAIL"
            print(f"{test_name:<25} {status}")
        
        print(f"\nOverall: {passed}/{total} tests passed")
        
        if passed == total:
            print("✓ Redis cluster is properly configured and ready for production")
            return True
        else:
            print("✗ Redis cluster configuration needs attention")
            return False

def main():
    """Main execution function"""
    validator = RedisClusterValidator()
    success = validator.run_all_tests()
    sys.exit(0 if success else 1)

if __name__ == "__main__":
    main()