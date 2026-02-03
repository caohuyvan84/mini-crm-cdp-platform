package loadbalancer

import (
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
)

func TestLoadBalancer_AddService(t *testing.T) {
	// Setup
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel) // Reduce noise in tests

	lb := NewLoadBalancer(logger)

	// Test adding a service
	instances := []string{
		"http://service1:8080",
		"http://service2:8080",
		"http://service3:8080",
	}

	err := lb.AddService("test-service", instances)

	// Assertions
	assert.NoError(t, err)

	// Check that service was added
	stats := lb.GetServiceStats()
	assert.Contains(t, stats, "test-service")
	assert.Equal(t, 3, stats["test-service"].TotalInstances)
	assert.Equal(t, 3, stats["test-service"].HealthyInstances) // All instances start as healthy
}

func TestLoadBalancer_AddService_InvalidURL(t *testing.T) {
	// Setup
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel) // Reduce noise in tests

	lb := NewLoadBalancer(logger)

	// Test adding a service with invalid URL
	instances := []string{
		"://invalid-url", // This should cause a URL parsing error
	}

	err := lb.AddService("test-service", instances)

	// Assertions
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid URL")
}

func TestLoadBalancer_GetServiceInstance_NotFound(t *testing.T) {
	// Setup
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel) // Reduce noise in tests

	lb := NewLoadBalancer(logger)

	// Test getting instance for non-existent service
	instance, err := lb.GetServiceInstance("non-existent-service")

	// Assertions
	assert.Error(t, err)
	assert.Nil(t, instance)
	assert.Contains(t, err.Error(), "service non-existent-service not found")
}

func TestLoadBalancer_GetServiceInstance_RoundRobin(t *testing.T) {
	// Setup
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel) // Reduce noise in tests

	lb := NewLoadBalancer(logger)

	// Add service with multiple instances
	instances := []string{
		"http://service1:8080",
		"http://service2:8080",
	}

	err := lb.AddService("test-service", instances)
	assert.NoError(t, err)

	// Get instances multiple times to test round-robin
	instance1, err1 := lb.GetServiceInstance("test-service")
	assert.NoError(t, err1)
	assert.NotNil(t, instance1)

	instance2, err2 := lb.GetServiceInstance("test-service")
	assert.NoError(t, err2)
	assert.NotNil(t, instance2)

	instance3, err3 := lb.GetServiceInstance("test-service")
	assert.NoError(t, err3)
	assert.NotNil(t, instance3)

	// Should cycle back to first instance
	assert.Equal(t, instance1.URL.String(), instance3.URL.String())
}

func TestLoadBalancer_UpdateServiceInstances(t *testing.T) {
	// Setup
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel) // Reduce noise in tests

	lb := NewLoadBalancer(logger)

	// Add initial service
	initialInstances := []string{
		"http://service1:8080",
		"http://service2:8080",
	}

	err := lb.AddService("test-service", initialInstances)
	assert.NoError(t, err)

	// Update with new instances
	newInstances := []string{
		"http://service3:8080",
		"http://service4:8080",
		"http://service5:8080",
	}

	err = lb.UpdateServiceInstances("test-service", newInstances)
	assert.NoError(t, err)

	// Check updated stats
	stats := lb.GetServiceStats()
	assert.Equal(t, 3, stats["test-service"].TotalInstances)
	assert.Equal(t, uint64(0), stats["test-service"].CurrentIndex) // Should reset counter
}
