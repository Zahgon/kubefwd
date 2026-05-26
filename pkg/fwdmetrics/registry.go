package fwdmetrics

import (
	"sync"
	"time"
)

// Registry is the global registry for all bandwidth metrics.
//
// Lock ordering: When acquiring multiple locks, always acquire Registry.mu BEFORE
// ServiceMetrics.mu to avoid deadlocks. The takeSample() method demonstrates this
// pattern: it holds Registry.mu (RLock) while iterating services, then acquires
// ServiceMetrics.mu (RLock) for each service.
type Registry struct {
	services map[string]*ServiceMetrics
	mu       sync.RWMutex
	ticker   *time.Ticker
	stopCh   chan struct{}
	started  bool
	wg       sync.WaitGroup // Tracks running goroutines for graceful shutdown
}

var globalRegistry *Registry
var registryOnce sync.Once

// GetRegistry returns the singleton metrics registry
func GetRegistry() *Registry { _ = "STUB: not implemented"; return nil }

// Start begins the sampling ticker for rate calculation
func (r *Registry) Start() { _ = "STUB: not implemented"; return }

// takeSample records current counters for all port forwards
func (r *Registry) takeSample() { _ = "STUB: not implemented"; return }

// Stop shuts down the metrics registry and waits for the sampling goroutine to exit
func (r *Registry) Stop() { _ = "STUB: not implemented"; return }

// Wait for the sampling goroutine to exit

// RegisterService adds a service to the registry
func (r *Registry) RegisterService(svc *ServiceMetrics) { _ = "STUB: not implemented"; return }

// UnregisterService removes a service from the registry
func (r *Registry) UnregisterService(key string) { _ = "STUB: not implemented"; return }

// GetService returns a service by key
func (r *Registry) GetService(key string) *ServiceMetrics { _ = "STUB: not implemented"; return nil }

// RegisterPortForward adds a port forward to its parent service
func (r *Registry) RegisterPortForward(serviceKey string, pf *PortForwardMetrics) {
	_ = "STUB: not implemented"
	return
}

// Create service if it doesn't exist

// UnregisterPortForward removes a port forward from its parent service
func (r *Registry) UnregisterPortForward(serviceKey, podName, localPort string) {
	_ = "STUB: not implemented"
	return
}

// Remove service if no port forwards left

// GetAllServices returns all registered services
func (r *Registry) GetAllServices() []*ServiceMetrics { _ = "STUB: not implemented"; return nil }

// ServiceCount returns the number of registered services
func (r *Registry) ServiceCount() int { _ = "STUB: not implemented"; return 0 }

// PortForwardCount returns the total number of port forwards across all services
func (r *Registry) PortForwardCount() int { _ = "STUB: not implemented"; return 0 }

// GetTotals returns aggregated totals across all services
func (r *Registry) GetTotals() (bytesIn, bytesOut uint64, rateIn, rateOut float64) {
	_ = "STUB: not implemented"
	return 0, 0, 0, 0
}
