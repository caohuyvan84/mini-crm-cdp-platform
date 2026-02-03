#!/usr/bin/env python3
"""
Mini CRM/CDP Platform - Elasticsearch Setup Validation Script
Validates Elasticsearch cluster configuration and search functionality
"""

import json
import requests
import time
import sys
from datetime import datetime
from requests.auth import HTTPBasicAuth

class ElasticsearchValidator:
    def __init__(self, host="http://localhost:9200", username="elastic", password="elasticsearch_password_change_me"):
        self.host = host
        self.auth = HTTPBasicAuth(username, password)
        self.session = requests.Session()
        self.session.auth = self.auth
        
    def check_cluster_health(self):
        """Check Elasticsearch cluster health"""
        print("🏥 Checking Elasticsearch cluster health...")
        
        try:
            response = self.session.get(f"{self.host}/_cluster/health")
            response.raise_for_status()
            
            health = response.json()
            status = health.get('status', 'unknown')
            
            print(f"   Cluster Status: {status}")
            print(f"   Number of Nodes: {health.get('number_of_nodes', 0)}")
            print(f"   Active Shards: {health.get('active_shards', 0)}")
            print(f"   Relocating Shards: {health.get('relocating_shards', 0)}")
            print(f"   Initializing Shards: {health.get('initializing_shards', 0)}")
            print(f"   Unassigned Shards: {health.get('unassigned_shards', 0)}")
            
            if status in ['green', 'yellow']:
                print("✅ Cluster health check passed")
                return True
            else:
                print(f"❌ Cluster health check failed: {status}")
                return False
                
        except Exception as e:
            print(f"❌ Failed to check cluster health: {e}")
            return False
    
    def check_indexes(self):
        """Check if required indexes exist"""
        print("\n📊 Checking indexes...")
        
        required_indexes = [
            'object-schemas',
            'object-relationships',
            'object-instances-contact',
            'object-instances-lead',
            'object-instances-opportunity'
        ]
        
        try:
            response = self.session.get(f"{self.host}/_cat/indices?format=json")
            response.raise_for_status()
            
            existing_indexes = [idx['index'] for idx in response.json()]
            
            all_exist = True
            for index in required_indexes:
                if index in existing_indexes:
                    print(f"   ✅ {index}")
                else:
                    print(f"   ❌ {index} (missing)")
                    all_exist = False
            
            return all_exist
            
        except Exception as e:
            print(f"❌ Failed to check indexes: {e}")
            return False
    
    def check_index_templates(self):
        """Check if index templates are properly configured"""
        print("\n📋 Checking index templates...")
        
        required_templates = [
            'object_instances_template',
            'object_schemas_template', 
            'object_relationships_template'
        ]
        
        try:
            response = self.session.get(f"{self.host}/_index_template")
            response.raise_for_status()
            
            templates = response.json().get('index_templates', [])
            existing_templates = [t['name'] for t in templates]
            
            all_exist = True
            for template in required_templates:
                if template in existing_templates:
                    print(f"   ✅ {template}")
                else:
                    print(f"   ❌ {template} (missing)")
                    all_exist = False
            
            return all_exist
            
        except Exception as e:
            print(f"❌ Failed to check index templates: {e}")
            return False
    
    def test_search_functionality(self):
        """Test basic search functionality"""
        print("\n🔍 Testing search functionality...")
        
        # Create a test document
        test_doc = {
            "id": "test-contact-001",
            "object_type": "contact",
            "object_display_name": "Contact",
            "parsed_data": {
                "first_name": "John",
                "last_name": "Doe",
                "email": "john.doe@example.com",
                "company": "Test Company",
                "phone": "+1-555-0123"
            },
            "searchable_text": "John Doe john.doe@example.com Test Company +1-555-0123",
            "created_at": datetime.now().isoformat(),
            "updated_at": datetime.now().isoformat(),
            "created_by": "test-user",
            "updated_by": "test-user"
        }
        
        try:
            # Index test document
            print("   📝 Indexing test document...")
            response = self.session.put(
                f"{self.host}/object-instances-contact/_doc/test-contact-001",
                json=test_doc
            )
            response.raise_for_status()
            
            # Wait for indexing
            time.sleep(2)
            
            # Refresh index
            self.session.post(f"{self.host}/object-instances-contact/_refresh")
            
            # Test search queries
            search_tests = [
                {
                    "name": "Simple text search",
                    "query": {
                        "query": {
                            "match": {
                                "searchable_text": "John"
                            }
                        }
                    }
                },
                {
                    "name": "Email search",
                    "query": {
                        "query": {
                            "term": {
                                "parsed_data.email": "john.doe@example.com"
                            }
                        }
                    }
                },
                {
                    "name": "Company search",
                    "query": {
                        "query": {
                            "match": {
                                "parsed_data.company": "Test Company"
                            }
                        }
                    }
                },
                {
                    "name": "Multi-field search",
                    "query": {
                        "query": {
                            "bool": {
                                "should": [
                                    {"match": {"parsed_data.first_name": "John"}},
                                    {"match": {"parsed_data.last_name": "Doe"}}
                                ]
                            }
                        }
                    }
                }
            ]
            
            all_passed = True
            for test in search_tests:
                print(f"   🔍 Testing: {test['name']}")
                
                response = self.session.post(
                    f"{self.host}/object-instances-contact/_search",
                    json=test['query']
                )
                response.raise_for_status()
                
                results = response.json()
                hits = results.get('hits', {}).get('total', {}).get('value', 0)
                
                if hits > 0:
                    print(f"      ✅ Found {hits} results")
                else:
                    print(f"      ❌ No results found")
                    all_passed = False
            
            # Clean up test document
            print("   🧹 Cleaning up test document...")
            self.session.delete(f"{self.host}/object-instances-contact/_doc/test-contact-001")
            
            return all_passed
            
        except Exception as e:
            print(f"❌ Search functionality test failed: {e}")
            return False
    
    def check_aliases(self):
        """Check if search aliases are configured"""
        print("\n🔗 Checking search aliases...")
        
        try:
            response = self.session.get(f"{self.host}/_alias")
            response.raise_for_status()
            
            aliases = response.json()
            
            # Check for all-object-instances alias
            has_alias = False
            for index_name, index_data in aliases.items():
                if 'aliases' in index_data and 'all-object-instances' in index_data['aliases']:
                    has_alias = True
                    print(f"   ✅ all-object-instances alias found on {index_name}")
            
            if not has_alias:
                print("   ❌ all-object-instances alias not found")
                return False
            
            return True
            
        except Exception as e:
            print(f"❌ Failed to check aliases: {e}")
            return False
    
    def validate_mapping(self):
        """Validate index mappings for object instances"""
        print("\n🗺️  Validating index mappings...")
        
        try:
            response = self.session.get(f"{self.host}/object-instances-contact/_mapping")
            response.raise_for_status()
            
            mapping = response.json()
            
            # Check if mapping exists and has expected structure
            if 'object-instances-contact' in mapping:
                properties = mapping['object-instances-contact']['mappings'].get('properties', {})
                
                required_fields = ['id', 'object_type', 'parsed_data', 'searchable_text', 'created_at']
                
                all_fields_exist = True
                for field in required_fields:
                    if field in properties:
                        print(f"   ✅ {field} field mapping exists")
                    else:
                        print(f"   ❌ {field} field mapping missing")
                        all_fields_exist = False
                
                return all_fields_exist
            else:
                print("   ❌ No mapping found for object-instances-contact")
                return False
                
        except Exception as e:
            print(f"❌ Failed to validate mapping: {e}")
            return False
    
    def run_validation(self):
        """Run complete validation suite"""
        print("🔍 Starting Elasticsearch Setup Validation")
        print("=" * 50)
        
        tests = [
            ("Cluster Health", self.check_cluster_health),
            ("Index Templates", self.check_index_templates),
            ("Indexes", self.check_indexes),
            ("Search Aliases", self.check_aliases),
            ("Index Mappings", self.validate_mapping),
            ("Search Functionality", self.test_search_functionality)
        ]
        
        results = []
        for test_name, test_func in tests:
            try:
                result = test_func()
                results.append((test_name, result))
            except Exception as e:
                print(f"❌ {test_name} failed with exception: {e}")
                results.append((test_name, False))
        
        # Summary
        print("\n" + "=" * 50)
        print("📊 Validation Summary")
        print("=" * 50)
        
        passed = 0
        total = len(results)
        
        for test_name, result in results:
            status = "✅ PASSED" if result else "❌ FAILED"
            print(f"{test_name:.<30} {status}")
            if result:
                passed += 1
        
        print(f"\nOverall: {passed}/{total} tests passed")
        
        if passed == total:
            print("🎉 All validation tests passed! Elasticsearch is properly configured.")
            return True
        else:
            print("⚠️  Some validation tests failed. Please check the configuration.")
            return False

def main():
    """Main function"""
    validator = ElasticsearchValidator()
    
    success = validator.run_validation()
    
    if success:
        print("\n✅ Elasticsearch setup validation completed successfully!")
        sys.exit(0)
    else:
        print("\n❌ Elasticsearch setup validation failed!")
        sys.exit(1)

if __name__ == "__main__":
    main()