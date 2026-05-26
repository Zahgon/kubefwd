package fwdmetrics

import (
	"k8s.io/streaming/pkg/httpstream"
)

// MetricsDialer wraps httpstream.Dialer to inject metrics tracking
type MetricsDialer struct {
	wrapped httpstream.Dialer
	metrics *PortForwardMetrics
}

// NewMetricsDialer creates a new metrics-enabled dialer
func NewMetricsDialer(wrapped httpstream.Dialer, metrics *PortForwardMetrics) *MetricsDialer {
	_ = "STUB: not implemented"
	return nil
}

// Dial creates a new connection and wraps it with metrics tracking
func (md *MetricsDialer) Dial(protocols ...string) (httpstream.Connection, string, error) {
	_ = "STUB: not implemented"
	return *new(httpstream.Connection), "", nil
}
