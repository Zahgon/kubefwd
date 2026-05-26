package fwdmetrics

import (
	"time"
)

// PortForwardSnapshot is an immutable snapshot for TUI rendering
type PortForwardSnapshot struct {
	ServiceName    string
	Namespace      string
	Context        string
	PodName        string
	LocalIP        string
	LocalPort      string
	PodPort        string
	BytesIn        uint64
	BytesOut       uint64
	RateIn         float64 // bytes/sec instantaneous
	RateOut        float64 // bytes/sec instantaneous
	AvgRateIn      float64 // bytes/sec 10-second average
	AvgRateOut     float64 // bytes/sec 10-second average
	ConnectedAt    time.Time
	LastActivityAt time.Time
	History        []RateSample   // for graphing
	HTTPLogs       []HTTPLogEntry // recent HTTP request/response logs
}

// ServiceSnapshot aggregates all port forwards for a service
type ServiceSnapshot struct {
	ServiceName   string
	Namespace     string
	Context       string
	TotalBytesIn  uint64
	TotalBytesOut uint64
	TotalRateIn   float64
	TotalRateOut  float64
	PortForwards  []PortForwardSnapshot
}

// GetSnapshot creates an immutable snapshot of port forward metrics
func (m *PortForwardMetrics) GetSnapshot() PortForwardSnapshot {
	_ = "STUB: not implemented"
	return *new(PortForwardSnapshot)
}

// Include HTTP logs if sniffing is enabled

// GetSnapshot creates an immutable snapshot of service metrics
func (s *ServiceMetrics) GetSnapshot() ServiceSnapshot {
	_ = "STUB: not implemented"
	return *new(ServiceSnapshot)
}

// GetAllSnapshots returns current state for TUI rendering
func (r *Registry) GetAllSnapshots() []ServiceSnapshot { _ = "STUB: not implemented"; return nil }

// GetServiceSnapshot returns snapshot for single service
func (r *Registry) GetServiceSnapshot(key string) *ServiceSnapshot {
	_ = "STUB: not implemented"
	return nil
}

// Subscribe returns a channel that receives updates at specified interval
func (r *Registry) Subscribe(interval time.Duration) (<-chan []ServiceSnapshot, func()) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Channel full, skip this update
