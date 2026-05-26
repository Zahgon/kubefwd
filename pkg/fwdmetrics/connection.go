package fwdmetrics

import (
	"net/http"
	"time"

	"k8s.io/streaming/pkg/httpstream"
)

// MetricsConnection wraps httpstream.Connection to wrap created streams with metrics
type MetricsConnection struct {
	wrapped httpstream.Connection
	metrics *PortForwardMetrics
}

// NewMetricsConnection wraps a connection with metrics tracking
func NewMetricsConnection(conn httpstream.Connection, metrics *PortForwardMetrics) *MetricsConnection {
	_ = "STUB: not implemented"
	return nil
}

// CreateStream creates a new stream and wraps it with metrics tracking if it's a data stream
func (mc *MetricsConnection) CreateStream(headers http.Header) (httpstream.Stream, error) {
	_ = "STUB: not implemented"
	return *new(httpstream.Stream), nil
}

// Only wrap data streams, not error streams

// Close closes the connection
func (mc *MetricsConnection) Close() error { _ = "STUB: not implemented"; return nil }

// CloseChan returns a channel that is closed when the connection is closed
func (mc *MetricsConnection) CloseChan() <-chan bool { _ = "STUB: not implemented"; return nil }

// SetIdleTimeout sets the idle timeout for the connection
func (mc *MetricsConnection) SetIdleTimeout(timeout time.Duration) {
	_ = "STUB: not implemented"
	return
}

// RemoveStreams removes the specified streams from the connection
func (mc *MetricsConnection) RemoveStreams(streams ...httpstream.Stream) {
	_ = "STUB: not implemented"
	// Unwrap MetricsStreams before delegating
	return
}
