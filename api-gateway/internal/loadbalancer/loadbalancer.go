package loadbalancer

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sirupsen/logrus"
)

// LoadBalancer represents a load balancer for service instances
type LoadBalancer struct {
	services map[string]*ServicePool
	logger   *logrus.Logger
	mu       sync.RWMutex
}

// ServicePool represents a pool of service instances
type ServicePool struct {
	name      string
	instances []*ServiceInstance
	current   uint64
	mu        sync.RWMutex
}

// ServiceInstance represents a single service instance
type ServiceInstance struct {
	URL     *url.URL
	Healthy bool
	Weight  int
	mu      sync.RWMutex
	Client  *http.Client
}

// NewLoadBalancer creates a new load balancer
func NewLoadBalancer(logger *logrus.Logger) *LoadBalancer {
	return &LoadBalancer{
		services: make(map[string]*ServicePool),
		logger:   logger,
	}
}

// AddService adds a service with its instances to the load balancer
func (lb *LoadBalancer) AddService(serviceName string, instances []string) error {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	serviceInstances := make([]*ServiceInstance, 0, len(instances))

	for _, instanceURL := range instances {
		parsedURL, err := url.Parse(instanceURL)
		if err != nil {
			return fmt.Errorf("invalid URL for service %s: %s", serviceName, instanceURL)
		}

		instance := &ServiceInstance{
			URL:     parsedURL,
			Healthy: true,
			Weight:  1, // Default weight
			Client: &http.Client{
				Timeout: 30 * time.Second,
			},
		}

		serviceInstances = append(serviceInstances, instance)
	}

	lb.services[serviceName] = &ServicePool{
		name:      serviceName,
		instances: serviceInstances,
		current:   0,
	}

	lb.logger.WithFields(logrus.Fields{
		"service":   serviceName,
		"instances": len(serviceInstances),
	}).Info("Service added to load balancer")

	return nil
}

// GetServiceInstance returns the next available service instance using round-robin
func (lb *LoadBalancer) GetServiceInstance(serviceName string) (*ServiceInstance, error) {
	lb.mu.RLock()
	pool, exists := lb.services[serviceName]
	lb.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("service %s not found", serviceName)
	}

	return pool.getNextInstance()
}

// getNextInstance returns the next healthy instance using round-robin
func (sp *ServicePool) getNextInstance() (*ServiceInstance, error) {
	sp.mu.RLock()
	defer sp.mu.RUnlock()

	if len(sp.instances) == 0 {
		return nil, fmt.Errorf("no instances available for service %s", sp.name)
	}

	// Find healthy instances
	healthyInstances := make([]*ServiceInstance, 0)
	for _, instance := range sp.instances {
		instance.mu.RLock()
		if instance.Healthy {
			healthyInstances = append(healthyInstances, instance)
		}
		instance.mu.RUnlock()
	}

	if len(healthyInstances) == 0 {
		return nil, fmt.Errorf("no healthy instances available for service %s", sp.name)
	}

	// Round-robin selection
	next := atomic.AddUint64(&sp.current, 1)
	selectedInstance := healthyInstances[(next-1)%uint64(len(healthyInstances))]

	return selectedInstance, nil
}

// HealthCheck performs health checks on all service instances
func (lb *LoadBalancer) HealthCheck(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			lb.performHealthChecks()
		}
	}
}

// performHealthChecks checks the health of all service instances
func (lb *LoadBalancer) performHealthChecks() {
	lb.mu.RLock()
	services := make(map[string]*ServicePool)
	for name, pool := range lb.services {
		services[name] = pool
	}
	lb.mu.RUnlock()

	for serviceName, pool := range services {
		pool.mu.RLock()
		instances := make([]*ServiceInstance, len(pool.instances))
		copy(instances, pool.instances)
		pool.mu.RUnlock()

		for _, instance := range instances {
			go lb.checkInstanceHealth(serviceName, instance)
		}
	}
}

// checkInstanceHealth checks the health of a single service instance
func (lb *LoadBalancer) checkInstanceHealth(serviceName string, instance *ServiceInstance) {
	instance.mu.RLock()
	healthCheckURL := instance.URL.String() + "/health/ready"
	client := instance.Client
	instance.mu.RUnlock()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", healthCheckURL, nil)
	if err != nil {
		lb.markInstanceUnhealthy(serviceName, instance, err)
		return
	}

	resp, err := client.Do(req)
	if err != nil {
		lb.markInstanceUnhealthy(serviceName, instance, err)
		return
	}
	defer resp.Body.Close()

	instance.mu.Lock()
	previousHealth := instance.Healthy
	instance.Healthy = resp.StatusCode == http.StatusOK
	instance.mu.Unlock()

	if !previousHealth && instance.Healthy {
		lb.logger.WithFields(logrus.Fields{
			"service":  serviceName,
			"instance": instance.URL.String(),
		}).Info("Service instance recovered")
	}
}

// markInstanceUnhealthy marks an instance as unhealthy
func (lb *LoadBalancer) markInstanceUnhealthy(serviceName string, instance *ServiceInstance, err error) {
	instance.mu.Lock()
	previousHealth := instance.Healthy
	instance.Healthy = false
	instance.mu.Unlock()

	if previousHealth {
		lb.logger.WithFields(logrus.Fields{
			"service":  serviceName,
			"instance": instance.URL.String(),
			"error":    err.Error(),
		}).Warn("Service instance marked as unhealthy")
	}
}

// GetServiceStats returns statistics for all services
func (lb *LoadBalancer) GetServiceStats() map[string]ServiceStats {
	lb.mu.RLock()
	defer lb.mu.RUnlock()

	stats := make(map[string]ServiceStats)

	for serviceName, pool := range lb.services {
		pool.mu.RLock()

		totalInstances := len(pool.instances)
		healthyInstances := 0

		for _, instance := range pool.instances {
			instance.mu.RLock()
			if instance.Healthy {
				healthyInstances++
			}
			instance.mu.RUnlock()
		}

		stats[serviceName] = ServiceStats{
			TotalInstances:   totalInstances,
			HealthyInstances: healthyInstances,
			CurrentIndex:     atomic.LoadUint64(&pool.current),
		}

		pool.mu.RUnlock()
	}

	return stats
}

// ServiceStats represents statistics for a service
type ServiceStats struct {
	TotalInstances   int    `json:"total_instances"`
	HealthyInstances int    `json:"healthy_instances"`
	CurrentIndex     uint64 `json:"current_index"`
}

// UpdateServiceInstances updates the instances for a service
func (lb *LoadBalancer) UpdateServiceInstances(serviceName string, instances []string) error {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	pool, exists := lb.services[serviceName]
	if !exists {
		return lb.AddService(serviceName, instances)
	}

	// Create new instances
	newInstances := make([]*ServiceInstance, 0, len(instances))

	for _, instanceURL := range instances {
		parsedURL, err := url.Parse(instanceURL)
		if err != nil {
			return fmt.Errorf("invalid URL for service %s: %s", serviceName, instanceURL)
		}

		instance := &ServiceInstance{
			URL:     parsedURL,
			Healthy: true,
			Weight:  1,
			Client: &http.Client{
				Timeout: 30 * time.Second,
			},
		}

		newInstances = append(newInstances, instance)
	}

	pool.mu.Lock()
	pool.instances = newInstances
	atomic.StoreUint64(&pool.current, 0) // Reset counter
	pool.mu.Unlock()

	lb.logger.WithFields(logrus.Fields{
		"service":   serviceName,
		"instances": len(newInstances),
	}).Info("Service instances updated")

	return nil
}
