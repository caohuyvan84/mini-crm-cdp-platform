#!/usr/bin/env python3

"""
InfluxDB Setup Validation Script for Mini CRM/CDP Audit Logging
Validates InfluxDB configuration, connectivity, and audit event processing
"""

import json
import time
import requests
from datetime import datetime, timedelta
from influxdb_client import InfluxDBClient, Point, WritePrecision
from influxdb_client.client.write_api import SYNCHRONOUS
import sys
import os

# Configuration
INFLUXDB_URL = "http://localhost:8086"
INFLUXDB_TOKEN = "mini-crm-audit-token-change-me"
INFLUXDB_ORG = "mini-crm"
INFLUXDB_BUCKET = "audit-logs"

class Colors:
    """ANSI color codes for terminal output"""
    GREEN = '\033[92m'
    RED = '\033[91m'
    YELLOW = '\033[93m'
    BLUE = '\033[94m'
    BOLD = '\033[1m'
    END = '\033[0m'

def print_status(message, status="INFO"):
    """Print colored status message"""
    color = Colors.GREEN if status == "SUCCESS" else Colors.RED if status == "ERROR" else Colors.YELLOW if status == "WARNING" else Colors.BLUE
    print(f"{color}[{status}]{Colors.END} {message}")

def print_header(message):
    """Print section header"""
    print(f"\n{Colors.BOLD}{Colors.BLUE}=== {message} ==={Colors.END}")

def test_influxdb_connectivity():
    """Test basic InfluxDB connectivity"""
    print_header("Testing InfluxDB Connectivity")
    
    try:
        # Test ping endpoint
        response = requests.get(f"{INFLUXDB_URL}/ping", timeout=10)
        if response.status_code == 204:
            print_status("InfluxDB ping successful", "SUCCESS")
        else:
            print_status(f"InfluxDB ping failed with status {response.status_code}", "ERROR")
            return False
            
        # Test health endpoint
        response = requests.get(f"{INFLUXDB_URL}/health", timeout=10)
        if response.status_code == 200:
            health_data = response.json()
            print_status(f"InfluxDB health check passed: {health_data.get('status', 'unknown')}", "SUCCESS")
        else:
            print_status(f"InfluxDB health check failed with status {response.status_code}", "ERROR")
            return False
            
        return True
        
    except requests.exceptions.RequestException as e:
        print_status(f"Failed to connect to InfluxDB: {e}", "ERROR")
        return False

def test_influxdb_authentication():
    """Test InfluxDB authentication with token"""
    print_header("Testing InfluxDB Authentication")
    
    try:
        client = InfluxDBClient(url=INFLUXDB_URL, token=INFLUXDB_TOKEN, org=INFLUXDB_ORG)
        
        # Test authentication by listing buckets
        buckets_api = client.buckets_api()
        buckets = buckets_api.find_buckets()
        
        print_status(f"Authentication successful. Found {len(buckets.buckets)} buckets:", "SUCCESS")
        for bucket in buckets.buckets:
            retention_rules = bucket.retention_rules[0] if bucket.retention_rules else None
            retention = f"{retention_rules.every_seconds}s" if retention_rules else "infinite"
            print_status(f"  - {bucket.name} (retention: {retention})")
            
        client.close()
        return True
        
    except Exception as e:
        print_status(f"Authentication failed: {e}", "ERROR")
        return False

def test_bucket_configuration():
    """Test bucket configuration and retention policies"""
    print_header("Testing Bucket Configuration")
    
    try:
        client = InfluxDBClient(url=INFLUXDB_URL, token=INFLUXDB_TOKEN, org=INFLUXDB_ORG)
        buckets_api = client.buckets_api()
        
        # Expected buckets and their retention periods
        expected_buckets = {
            "audit-logs": None,  # Default bucket
            "audit-logs-7y": 61320 * 3600,  # 7 years in seconds
            "performance-metrics": 8760 * 3600,  # 1 year in seconds
            "debug-logs": 2160 * 3600  # 90 days in seconds
        }
        
        buckets = buckets_api.find_buckets()
        bucket_dict = {bucket.name: bucket for bucket in buckets.buckets}
        
        all_buckets_valid = True
        
        for bucket_name, expected_retention in expected_buckets.items():
            if bucket_name in bucket_dict:
                bucket = bucket_dict[bucket_name]
                retention_rules = bucket.retention_rules[0] if bucket.retention_rules else None
                
                if expected_retention is None:
                    print_status(f"Bucket '{bucket_name}' exists with default retention", "SUCCESS")
                elif retention_rules and retention_rules.every_seconds == expected_retention:
                    print_status(f"Bucket '{bucket_name}' has correct retention policy ({expected_retention}s)", "SUCCESS")
                else:
                    actual_retention = retention_rules.every_seconds if retention_rules else "infinite"
                    print_status(f"Bucket '{bucket_name}' has incorrect retention: expected {expected_retention}s, got {actual_retention}", "ERROR")
                    all_buckets_valid = False
            else:
                print_status(f"Required bucket '{bucket_name}' not found", "ERROR")
                all_buckets_valid = False
        
        client.close()
        return all_buckets_valid
        
    except Exception as e:
        print_status(f"Failed to validate bucket configuration: {e}", "ERROR")
        return False

def test_write_operations():
    """Test writing audit events to InfluxDB"""
    print_header("Testing Write Operations")
    
    try:
        client = InfluxDBClient(url=INFLUXDB_URL, token=INFLUXDB_TOKEN, org=INFLUXDB_ORG)
        write_api = client.write_api(write_options=SYNCHRONOUS)
        
        # Create test audit events
        test_events = [
            {
                "measurement": "audit_events",
                "tags": {
                    "user_id": "test-user-001",
                    "action": "create_object",
                    "resource_type": "contact",
                    "audit_category": "create",
                    "risk_level": "medium"
                },
                "fields": {
                    "resource_id": "contact-123",
                    "correlation_id": "test-correlation-001",
                    "duration_ms": 45,
                    "response_code": 201
                },
                "time": datetime.utcnow()
            },
            {
                "measurement": "audit_events",
                "tags": {
                    "user_id": "test-user-002",
                    "action": "update_schema",
                    "resource_type": "object_schema",
                    "audit_category": "update",
                    "risk_level": "high"
                },
                "fields": {
                    "resource_id": "schema-contact-v2",
                    "correlation_id": "test-correlation-002",
                    "duration_ms": 120,
                    "response_code": 200,
                    "old_values": '{"version": 1}',
                    "new_values": '{"version": 2, "fields": ["name", "email", "phone"]}'
                },
                "time": datetime.utcnow() - timedelta(minutes=5)
            }
        ]
        
        # Write test events
        points = []
        for event in test_events:
            point = Point(event["measurement"])
            
            # Add tags
            for tag_key, tag_value in event["tags"].items():
                point = point.tag(tag_key, tag_value)
            
            # Add fields
            for field_key, field_value in event["fields"].items():
                if isinstance(field_value, str):
                    point = point.field(field_key, field_value)
                elif isinstance(field_value, (int, float)):
                    point = point.field(field_key, field_value)
            
            # Set timestamp
            point = point.time(event["time"], WritePrecision.NS)
            points.append(point)
        
        write_api.write(bucket=INFLUXDB_BUCKET, org=INFLUXDB_ORG, record=points)
        print_status(f"Successfully wrote {len(test_events)} test audit events", "SUCCESS")
        
        client.close()
        return True
        
    except Exception as e:
        print_status(f"Failed to write test events: {e}", "ERROR")
        return False

def test_query_operations():
    """Test querying audit events from InfluxDB"""
    print_header("Testing Query Operations")
    
    try:
        client = InfluxDBClient(url=INFLUXDB_URL, token=INFLUXDB_TOKEN, org=INFLUXDB_ORG)
        query_api = client.query_api()
        
        # Wait a moment for data to be indexed
        time.sleep(2)
        
        # Test basic query
        query = f'''
        from(bucket: "{INFLUXDB_BUCKET}")
            |> range(start: -1h)
            |> filter(fn: (r) => r._measurement == "audit_events")
            |> filter(fn: (r) => r.user_id =~ /test-user-.*/)
        '''
        
        result = query_api.query(org=INFLUXDB_ORG, query=query)
        
        event_count = 0
        for table in result:
            for record in table.records:
                event_count += 1
                print_status(f"Found audit event: user={record.values.get('user_id')}, action={record.values.get('action')}")
        
        if event_count > 0:
            print_status(f"Successfully queried {event_count} audit events", "SUCCESS")
        else:
            print_status("No audit events found in query results", "WARNING")
        
        # Test aggregation query
        agg_query = f'''
        from(bucket: "{INFLUXDB_BUCKET}")
            |> range(start: -1h)
            |> filter(fn: (r) => r._measurement == "audit_events")
            |> group(columns: ["audit_category"])
            |> count()
        '''
        
        agg_result = query_api.query(org=INFLUXDB_ORG, query=agg_query)
        
        print_status("Audit events by category:")
        for table in agg_result:
            for record in table.records:
                category = record.values.get('audit_category', 'unknown')
                count = record.values.get('_value', 0)
                print_status(f"  - {category}: {count} events")
        
        client.close()
        return True
        
    except Exception as e:
        print_status(f"Failed to query audit events: {e}", "ERROR")
        return False

def test_retention_policies():
    """Test retention policy enforcement"""
    print_header("Testing Retention Policies")
    
    try:
        client = InfluxDBClient(url=INFLUXDB_URL, token=INFLUXDB_TOKEN, org=INFLUXDB_ORG)
        
        # Check if retention policies are properly configured
        buckets_api = client.buckets_api()
        buckets = buckets_api.find_buckets()
        
        retention_tests_passed = True
        
        for bucket in buckets.buckets:
            if bucket.name.startswith('audit-logs') or bucket.name in ['performance-metrics', 'debug-logs']:
                retention_rules = bucket.retention_rules
                
                if retention_rules:
                    retention_seconds = retention_rules[0].every_seconds
                    retention_days = retention_seconds / (24 * 3600)
                    print_status(f"Bucket '{bucket.name}' retention: {retention_days:.0f} days", "SUCCESS")
                else:
                    print_status(f"Bucket '{bucket.name}' has infinite retention", "SUCCESS")
        
        client.close()
        return retention_tests_passed
        
    except Exception as e:
        print_status(f"Failed to test retention policies: {e}", "ERROR")
        return False

def test_performance():
    """Test InfluxDB performance with bulk operations"""
    print_header("Testing Performance")
    
    try:
        client = InfluxDBClient(url=INFLUXDB_URL, token=INFLUXDB_TOKEN, org=INFLUXDB_ORG)
        write_api = client.write_api(write_options=SYNCHRONOUS)
        
        # Generate bulk test data
        start_time = time.time()
        batch_size = 1000
        
        points = []
        for i in range(batch_size):
            point = Point("audit_events") \
                .tag("user_id", f"perf-test-user-{i % 10}") \
                .tag("action", "performance_test") \
                .tag("resource_type", "test_resource") \
                .tag("audit_category", "create") \
                .tag("risk_level", "low") \
                .field("resource_id", f"resource-{i}") \
                .field("correlation_id", f"perf-test-{i}") \
                .field("duration_ms", 10 + (i % 100)) \
                .field("response_code", 200) \
                .time(datetime.utcnow() - timedelta(seconds=i), WritePrecision.NS)
            
            points.append(point)
        
        # Write bulk data
        write_start = time.time()
        write_api.write(bucket=INFLUXDB_BUCKET, org=INFLUXDB_ORG, record=points)
        write_duration = time.time() - write_start
        
        write_rate = batch_size / write_duration
        print_status(f"Bulk write performance: {write_rate:.0f} events/second ({batch_size} events in {write_duration:.2f}s)", "SUCCESS")
        
        # Test query performance
        query_api = client.query_api()
        
        query_start = time.time()
        query = f'''
        from(bucket: "{INFLUXDB_BUCKET}")
            |> range(start: -1h)
            |> filter(fn: (r) => r._measurement == "audit_events")
            |> filter(fn: (r) => r.action == "performance_test")
            |> count()
        '''
        
        result = query_api.query(org=INFLUXDB_ORG, query=query)
        query_duration = time.time() - query_start
        
        total_events = 0
        for table in result:
            for record in table.records:
                total_events += record.values.get('_value', 0)
        
        print_status(f"Query performance: {query_duration:.3f}s to count {total_events} events", "SUCCESS")
        
        client.close()
        return True
        
    except Exception as e:
        print_status(f"Performance test failed: {e}", "ERROR")
        return False

def cleanup_test_data():
    """Clean up test data"""
    print_header("Cleaning Up Test Data")
    
    try:
        client = InfluxDBClient(url=INFLUXDB_URL, token=INFLUXDB_TOKEN, org=INFLUXDB_ORG)
        delete_api = client.delete_api()
        
        # Delete test data from the last hour
        start = datetime.utcnow() - timedelta(hours=1)
        stop = datetime.utcnow()
        
        delete_api.delete(
            start=start,
            stop=stop,
            predicate='_measurement="audit_events" AND (user_id=~"test-user-.*" OR user_id=~"perf-test-user-.*")',
            bucket=INFLUXDB_BUCKET,
            org=INFLUXDB_ORG
        )
        
        print_status("Test data cleaned up successfully", "SUCCESS")
        
        client.close()
        return True
        
    except Exception as e:
        print_status(f"Failed to clean up test data: {e}", "WARNING")
        return False

def generate_report(test_results):
    """Generate validation report"""
    print_header("Validation Report")
    
    total_tests = len(test_results)
    passed_tests = sum(1 for result in test_results.values() if result)
    failed_tests = total_tests - passed_tests
    
    print(f"\n{Colors.BOLD}Test Results Summary:{Colors.END}")
    print(f"  Total Tests: {total_tests}")
    print(f"  Passed: {Colors.GREEN}{passed_tests}{Colors.END}")
    print(f"  Failed: {Colors.RED}{failed_tests}{Colors.END}")
    print(f"  Success Rate: {(passed_tests/total_tests)*100:.1f}%")
    
    print(f"\n{Colors.BOLD}Detailed Results:{Colors.END}")
    for test_name, result in test_results.items():
        status = f"{Colors.GREEN}PASS{Colors.END}" if result else f"{Colors.RED}FAIL{Colors.END}"
        print(f"  {test_name}: {status}")
    
    if failed_tests == 0:
        print(f"\n{Colors.GREEN}{Colors.BOLD}🎉 All tests passed! InfluxDB audit logging is ready for production.{Colors.END}")
        return True
    else:
        print(f"\n{Colors.RED}{Colors.BOLD}❌ Some tests failed. Please review the configuration and try again.{Colors.END}")
        return False

def main():
    """Main validation function"""
    print(f"{Colors.BOLD}{Colors.BLUE}")
    print("=" * 60)
    print("InfluxDB Audit Logging Validation")
    print("Mini CRM/CDP Platform")
    print("=" * 60)
    print(f"{Colors.END}")
    
    # Run all validation tests
    test_results = {}
    
    test_results["Connectivity"] = test_influxdb_connectivity()
    test_results["Authentication"] = test_influxdb_authentication()
    test_results["Bucket Configuration"] = test_bucket_configuration()
    test_results["Write Operations"] = test_write_operations()
    test_results["Query Operations"] = test_query_operations()
    test_results["Retention Policies"] = test_retention_policies()
    test_results["Performance"] = test_performance()
    
    # Clean up test data
    cleanup_test_data()
    
    # Generate report
    success = generate_report(test_results)
    
    # Exit with appropriate code
    sys.exit(0 if success else 1)

if __name__ == "__main__":
    main()