//go:build live

// Package mcp provides a test client for the kubefwd MCP/API integration tests.
package mcp

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/txn2/kubefwd/pkg/fwdapi/types"
)

// Client is an HTTP client for the kubefwd REST API.
// It provides methods to call MCP-related endpoints for integration testing.
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

// NewClient creates a new MCP test client.
func NewClient(baseURL string) *Client { _ = "STUB: not implemented"; return nil }

// Response wraps API responses for easier testing.
type Response struct {
	Success bool             `json:"success"`
	Data    json.RawMessage  `json:"data,omitempty"`
	Error   *types.ErrorInfo `json:"error,omitempty"`
}

// doRequest performs an HTTP request and returns the response.
func (c *Client) doRequest(t *testing.T, method, path string, body interface{}) *Response {
	_ = "STUB: not implemented"
	return nil
}

// === Service Operations ===

// ListServices returns all forwarded services, optionally filtered by namespace.
func (c *Client) ListServices(t *testing.T, namespace string) []types.ServiceResponse {
	_ = "STUB: not implemented"
	return nil
}

// GetService returns a specific service by key.
func (c *Client) GetService(t *testing.T, key string) *types.ServiceResponse {
	_ = "STUB: not implemented"
	return nil
}

// FindServices searches for services by query, port, or namespace.
func (c *Client) FindServices(t *testing.T, query string, port int, namespace string) []types.ServiceResponse {
	_ = "STUB: not implemented"
	return nil
}

// === Namespace Operations ===

// AddNamespaceResult is the result of adding a namespace.
type AddNamespaceResult struct {
	Success   bool
	Key       string
	Namespace string
	Context   string
	Services  []string
	Error     string
}

// AddNamespace starts forwarding all services in a namespace.
func (c *Client) AddNamespace(t *testing.T, namespace, context string) *AddNamespaceResult {
	_ = "STUB: not implemented"
	return nil
}

// RemoveNamespaceResult is the result of removing a namespace.
type RemoveNamespaceResult struct {
	Success   bool
	Namespace string
	Context   string
	Error     string
}

// RemoveNamespace stops forwarding all services in a namespace.
func (c *Client) RemoveNamespace(t *testing.T, namespace, context string) *RemoveNamespaceResult {
	_ = "STUB: not implemented"
	return nil
}

// === Service CRUD Operations ===

// AddService starts forwarding a specific service.
func (c *Client) AddService(t *testing.T, namespace, serviceName, context string) *types.AddServiceResponse {
	_ = "STUB: not implemented"
	return nil
}

// RemoveService stops forwarding a specific service.
func (c *Client) RemoveService(t *testing.T, key string) bool {
	_ = "STUB: not implemented"
	return false
}

// === Connection Info ===

// GetConnectionInfo returns connection information for a forwarded service.
func (c *Client) GetConnectionInfo(t *testing.T, serviceName, namespace, context string) *types.ConnectionInfoResponse {
	_ = "STUB: not implemented"
	return nil
}

// === Health and Status ===

// GetHealth returns the health status.
func (c *Client) GetHealth(t *testing.T) *types.HealthResponse {
	_ = "STUB: not implemented"
	return nil
}

// QuickStatus is the quick status response structure.
type QuickStatus struct {
	Status       string `json:"status"`
	Message      string `json:"message"`
	ErrorCount   int    `json:"errorCount"`
	ServiceCount int    `json:"serviceCount"`
}

// GetQuickStatus returns a quick status check.
func (c *Client) GetQuickStatus(t *testing.T) *QuickStatus { _ = "STUB: not implemented"; return nil }

// === Kubernetes Discovery ===

// ListK8sNamespaces returns available Kubernetes namespaces.
func (c *Client) ListK8sNamespaces(t *testing.T, context string) []types.K8sNamespace {
	_ = "STUB: not implemented"
	return nil
}

// ListK8sServices returns available Kubernetes services in a namespace.
func (c *Client) ListK8sServices(t *testing.T, namespace, context string) []types.K8sService {
	_ = "STUB: not implemented"
	return nil
}

// ListContexts returns available Kubernetes contexts.
func (c *Client) ListContexts(t *testing.T) *types.K8sContextsResponse {
	_ = "STUB: not implemented"
	return nil
}

// === Hostnames ===

// ListHostnames returns all hostnames added to /etc/hosts.
func (c *Client) ListHostnames(t *testing.T) []types.HostnameEntry {
	_ = "STUB: not implemented"
	return nil
}

// === Service Control ===

// ReconnectService triggers reconnection for a service.
func (c *Client) ReconnectService(t *testing.T, key string) bool {
	_ = "STUB: not implemented"
	return false
}

// ReconnectAllErrors triggers reconnection for all services in error state.
func (c *Client) ReconnectAllErrors(t *testing.T) int { _ = "STUB: not implemented"; return 0 }

// SyncService triggers pod re-discovery for a service.
func (c *Client) SyncService(t *testing.T, key string, force bool) bool {
	_ = "STUB: not implemented"
	return false
}

// === Metrics ===

// GetMetrics returns overall metrics.
func (c *Client) GetMetrics(t *testing.T) *types.MetricsSummaryResponse {
	_ = "STUB: not implemented"
	return nil
}

// === Logs ===

// GetLogs returns recent log entries.
func (c *Client) GetLogs(t *testing.T, count int, level, search string) []types.LogEntryResponse {
	_ = "STUB: not implemented"
	return nil
}
