package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mini-crm-cdp/api-gateway/internal/loadbalancer"
)

// StatsHandler handles load balancer statistics endpoints
type StatsHandler struct {
	loadBalancer *loadbalancer.LoadBalancer
}

// NewStatsHandler creates a new stats handler
func NewStatsHandler(lb *loadbalancer.LoadBalancer) *StatsHandler {
	return &StatsHandler{
		loadBalancer: lb,
	}
}

// GetLoadBalancerStats returns load balancer statistics
func (sh *StatsHandler) GetLoadBalancerStats(c *gin.Context) {
	stats := sh.loadBalancer.GetServiceStats()

	c.JSON(http.StatusOK, gin.H{
		"services":  stats,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}
