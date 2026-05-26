// Package fwdmcp provides an MCP (Model Context Protocol) server for kubefwd.
// This enables AI assistants like Claude to interact directly with kubefwd
// for debugging, monitoring, and managing Kubernetes port forwarding.
package fwdmcp

import (
	"context"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/txn2/kubefwd/pkg/fwdapi/types"
)

var (
	globalServer *Server
	serverOnce   sync.Once
	enabled      bool
	enabledMu    sync.RWMutex
)

// Server manages the MCP server lifecycle
type Server struct {
	mcpServer *mcp.Server
	version   string

	// Dependencies (same adapters as REST API)
	stateReader    types.StateReader
	metrics        types.MetricsProvider
	controller     types.ServiceController
	diagnostics    types.DiagnosticsProvider
	getManagerInfo func() types.ManagerInfo

	// CRUD controllers for developer-focused tools
	namespaceController types.NamespaceController
	serviceCRUD         types.ServiceCRUD
	k8sDiscovery        types.KubernetesDiscovery
	connectionInfo      types.ConnectionInfoProvider

	// Additional providers for enhanced MCP tools
	analysisProvider    *AnalysisProviderHTTP
	httpTrafficProvider *HTTPTrafficProviderHTTP
	historyProvider     *HistoryProviderHTTP

	stopCh chan struct{}
	doneCh chan struct{}
	mu     sync.RWMutex
}

// Enable marks MCP mode as enabled
func Enable() { _ = "STUB: not implemented"; return }

// IsEnabled returns whether MCP mode is enabled
func IsEnabled() bool { _ = "STUB: not implemented"; return false }

// Init initializes the global MCP server
func Init(version string) *Server { _ = "STUB: not implemented"; return nil }

// GetServer returns the global MCP server instance
func GetServer() *Server { _ = "STUB: not implemented"; return nil }

// SetStateReader sets the state reader adapter
func (s *Server) SetStateReader(sr types.StateReader) { _ = "STUB: not implemented"; return }

// SetMetricsProvider sets the metrics provider adapter
func (s *Server) SetMetricsProvider(mp types.MetricsProvider) { _ = "STUB: not implemented"; return }

// SetServiceController sets the service controller adapter
func (s *Server) SetServiceController(sc types.ServiceController) {
	_ = "STUB: not implemented"
	return
}

// SetDiagnosticsProvider sets the diagnostics provider adapter
func (s *Server) SetDiagnosticsProvider(dp types.DiagnosticsProvider) {
	_ = "STUB: not implemented"
	return
}

// SetManagerInfo sets the manager info getter
func (s *Server) SetManagerInfo(getter func() types.ManagerInfo) { _ = "STUB: not implemented"; return }

// SetNamespaceController sets the namespace controller for CRUD operations
func (s *Server) SetNamespaceController(controller types.NamespaceController) {
	_ = "STUB: not implemented"
	return
}

// SetServiceCRUD sets the service CRUD controller for add/remove operations
func (s *Server) SetServiceCRUD(crud types.ServiceCRUD) { _ = "STUB: not implemented"; return }

// SetKubernetesDiscovery sets the Kubernetes discovery provider
func (s *Server) SetKubernetesDiscovery(discovery types.KubernetesDiscovery) {
	_ = "STUB: not implemented"
	return
}

// SetConnectionInfoProvider sets the connection info provider
func (s *Server) SetConnectionInfoProvider(provider types.ConnectionInfoProvider) {
	_ = "STUB: not implemented"
	return
}

// SetAnalysisProvider sets the analysis provider for AI-optimized endpoints
func (s *Server) SetAnalysisProvider(provider *AnalysisProviderHTTP) {
	_ = "STUB: not implemented"
	return
}

// SetHTTPTrafficProvider sets the HTTP traffic provider for traffic inspection
func (s *Server) SetHTTPTrafficProvider(provider *HTTPTrafficProviderHTTP) {
	_ = "STUB: not implemented"
	return
}

// SetHistoryProvider sets the history provider for event/error/reconnection history
func (s *Server) SetHistoryProvider(provider *HistoryProviderHTTP) {
	_ = "STUB: not implemented"
	return
}

// setupServer creates the MCP server and registers tools/resources
func (s *Server) setupServer() { _ = "STUB: not implemented"; return }

// Register tools

// Register resources

// Register prompts

// Run starts the MCP server on stdio transport (blocking)
func (s *Server) Run(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// Create a context that cancels when stop is called

// Run on stdio transport

// Stop signals the server to stop
func (s *Server) Stop() {
	_ = "STUB: not implemented"

	// Done returns a channel that closes when the server stops
	return
}

func (s *Server) Done() <-chan struct{} {
	_ = "STUB: not implemented"

	// getState safely gets the state reader
	return nil
}

func (s *Server) getState() types.StateReader {
	_ = "STUB: not implemented"
	return *new(types.StateReader)
}

// getMetrics safely gets the metrics provider
func (s *Server) getMetrics() types.MetricsProvider {
	_ = "STUB: not implemented"
	return *new(types.MetricsProvider)
}

// getController safely gets the service controller
func (s *Server) getController() types.ServiceController {
	_ = "STUB: not implemented"
	return *new(types.ServiceController)
}

// getDiagnostics safely gets the diagnostics provider
func (s *Server) getDiagnostics() types.DiagnosticsProvider {
	_ = "STUB: not implemented"
	return *new(types.DiagnosticsProvider)
}

// getManager safely gets the manager info
func (s *Server) getManager() types.ManagerInfo {
	_ = "STUB: not implemented"
	return *new(types.ManagerInfo)
}

// getNamespaceController safely gets the namespace controller
func (s *Server) getNamespaceController() types.NamespaceController {
	_ = "STUB: not implemented"
	return *new(types.NamespaceController)
}

// getServiceCRUD safely gets the service CRUD controller
func (s *Server) getServiceCRUD() types.ServiceCRUD {
	_ = "STUB: not implemented"
	return *new(types.ServiceCRUD)
}

// getK8sDiscovery safely gets the Kubernetes discovery provider
func (s *Server) getK8sDiscovery() types.KubernetesDiscovery {
	_ = "STUB: not implemented"
	return *new(types.KubernetesDiscovery)
}

// getCurrentContext returns the current kubeconfig context, or empty string if unavailable
func (s *Server) getCurrentContext() string { _ = "STUB: not implemented"; return "" }

// getConnectionInfo safely gets the connection info provider
func (s *Server) getConnectionInfo() types.ConnectionInfoProvider {
	_ = "STUB: not implemented"
	return *new(types.ConnectionInfoProvider)
}

// getAnalysisProvider safely gets the analysis provider
func (s *Server) getAnalysisProvider() *AnalysisProviderHTTP { _ = "STUB: not implemented"; return nil }

// getHTTPTrafficProvider safely gets the HTTP traffic provider
func (s *Server) getHTTPTrafficProvider() *HTTPTrafficProviderHTTP {
	_ = "STUB: not implemented"
	return nil
}

// getHistoryProvider safely gets the history provider
func (s *Server) getHistoryProvider() *HistoryProviderHTTP { _ = "STUB: not implemented"; return nil }

// ServeStdio starts the MCP server on stdio transport and blocks until done.
// This is a convenience wrapper around Run for use with HTTP client mode.
func (s *Server) ServeStdio() error { _ = "STUB: not implemented"; return nil }
