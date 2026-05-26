package fwdapi

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/txn2/kubefwd/pkg/fwdapi/types"
	"github.com/txn2/kubefwd/pkg/fwdns"
)

// Re-export interface types for external use
type (
	StateReader       = types.StateReader
	MetricsProvider   = types.MetricsProvider
	ServiceController = types.ServiceController
	EventStreamer     = types.EventStreamer
)

const (
	// APIIP is the dedicated loopback IP for the API server
	// Uses 127.2.27.1 to avoid conflicts with forwarded services (127.1.x.x)
	APIIP = "127.2.27.1"

	// APIPort is the port the API server listens on
	APIPort = "80"

	// Hostname is the hostname added to /etc/hosts for the web interface
	// API is available at /api, docs at /docs, future web UI at /
	Hostname = "kubefwd.internal"
)

var (
	apiEnabled  bool
	apiManager  *Manager
	initialized bool
	mu          sync.RWMutex
)

// Manager manages the API server lifecycle
type Manager struct {
	server    *http.Server
	router    *gin.Engine
	stopChan  chan struct{}
	doneChan  chan struct{}
	startTime time.Time

	// Dependencies (interfaces for testability)
	stateReader         StateReader
	metricsProvider     MetricsProvider
	serviceController   ServiceController
	eventStreamer       EventStreamer
	diagnosticsProvider types.DiagnosticsProvider

	// CRUD controllers
	namespaceController types.NamespaceController
	serviceCRUD         types.ServiceCRUD
	k8sDiscovery        types.KubernetesDiscovery

	// Direct reference to namespace manager (for dynamic namespace operations)
	nsManager *fwdns.NamespaceManager

	// Callbacks
	triggerShutdown func()

	// Configuration
	version    string
	namespaces []string
	contexts   []string
	tuiEnabled bool
}

// Enable marks API mode as enabled
func Enable() { _ = "STUB: not implemented"; return }

// IsEnabled returns whether API mode is enabled
func IsEnabled() bool { _ = "STUB: not implemented"; return false }

// GetManager returns the global API manager (nil if not initialized)
func GetManager() *Manager { _ = "STUB: not implemented"; return nil }

// Init initializes the API manager
func Init(shutdownChan <-chan struct{}, triggerShutdown func(), version string) *Manager {
	_ = "STUB: not implemented"
	return nil
}

// Listen for external shutdown signal

// SetStateReader sets the state reader dependency
func (m *Manager) SetStateReader(reader StateReader) { _ = "STUB: not implemented"; return }

// SetMetricsProvider sets the metrics provider dependency
func (m *Manager) SetMetricsProvider(provider MetricsProvider) { _ = "STUB: not implemented"; return }

// SetServiceController sets the service controller dependency
func (m *Manager) SetServiceController(controller ServiceController) {
	_ = "STUB: not implemented"
	return
}

// SetEventStreamer sets the event streamer dependency
func (m *Manager) SetEventStreamer(streamer EventStreamer) { _ = "STUB: not implemented"; return }

// SetDiagnosticsProvider sets the diagnostics provider dependency
func (m *Manager) SetDiagnosticsProvider(provider types.DiagnosticsProvider) {
	_ = "STUB: not implemented"
	return
}

// SetNamespaceController sets the namespace controller for CRUD operations
func (m *Manager) SetNamespaceController(controller types.NamespaceController) {
	_ = "STUB: not implemented"
	return
}

// SetServiceCRUD sets the service CRUD controller for add/remove operations
func (m *Manager) SetServiceCRUD(crud types.ServiceCRUD) { _ = "STUB: not implemented"; return }

// SetKubernetesDiscovery sets the Kubernetes discovery provider
func (m *Manager) SetKubernetesDiscovery(discovery types.KubernetesDiscovery) {
	_ = "STUB: not implemented"
	return
}

// SetNamespaceManager sets the namespace manager for dynamic namespace operations
// This automatically creates and sets a NamespaceController adapter
func (m *Manager) SetNamespaceManager(nsManager *fwdns.NamespaceManager) {
	_ = "STUB: not implemented"
	return

	// Create an adapter that implements NamespaceController using the manager
}

// GetNamespaceManager returns the namespace manager
func (m *Manager) GetNamespaceManager() *fwdns.NamespaceManager {
	_ = "STUB: not implemented"
	return nil

	// namespaceManagerAdapter adapts fwdns.NamespaceManager to types.NamespaceController
}

type namespaceManagerAdapter struct {
	mgr *fwdns.NamespaceManager
}

// NewNamespaceManagerAdapter creates a NamespaceController adapter from a NamespaceManager getter.
// This allows the TUI and API to interact with the namespace manager through the NamespaceController interface.
func NewNamespaceManagerAdapter(getMgr func() *fwdns.NamespaceManager) types.NamespaceController {
	_ = "STUB: not implemented"
	return *new(types.NamespaceController)
}

// lazyNamespaceManagerAdapter is a lazy-loading adapter that fetches the manager on each call.
// This is useful when the manager may not be available at adapter creation time.
type lazyNamespaceManagerAdapter struct {
	getMgr func() *fwdns.NamespaceManager
}

func (a *namespaceManagerAdapter) AddNamespace(ctx, namespace string, opts types.AddNamespaceOpts) (*types.NamespaceInfoResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (a *namespaceManagerAdapter) RemoveNamespace(ctx, namespace string) error {
	_ = "STUB: not implemented"
	return nil
}

func (a *namespaceManagerAdapter) ListNamespaces() []types.NamespaceInfoResponse {
	_ = "STUB: not implemented"
	return nil
}

func (a *namespaceManagerAdapter) GetNamespace(ctx, namespace string) (*types.NamespaceInfoResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// lazyNamespaceManagerAdapter methods - these delegate to the manager obtained from getMgr()

func (a *lazyNamespaceManagerAdapter) AddNamespace(ctx, namespace string, opts types.AddNamespaceOpts) (*types.NamespaceInfoResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (a *lazyNamespaceManagerAdapter) RemoveNamespace(ctx, namespace string) error {
	_ = "STUB: not implemented"
	return nil
}

func (a *lazyNamespaceManagerAdapter) ListNamespaces() []types.NamespaceInfoResponse {
	_ = "STUB: not implemented"
	return nil
}

func (a *lazyNamespaceManagerAdapter) GetNamespace(ctx, namespace string) (*types.NamespaceInfoResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// SetNamespaces sets the namespaces being forwarded (for info endpoint)
func (m *Manager) SetNamespaces(namespaces []string) { _ = "STUB: not implemented"; return }

// SetContexts sets the contexts being used (for info endpoint)
func (m *Manager) SetContexts(contexts []string) { _ = "STUB: not implemented"; return }

// SetTUIEnabled sets whether TUI is also enabled (for info endpoint)
func (m *Manager) SetTUIEnabled(enabled bool) { _ = "STUB: not implemented"; return }

// Run starts the API server (blocks until stopped)
func (m *Manager) Run() error { _ = "STUB: not implemented"; return nil }

// Initialize log buffer to capture system logs via API

// Set Gin to release mode for cleaner logs

// Create router with all routes

// Create HTTP server

// Disable for SSE streaming

// Start server in goroutine

// Wait for stop signal or error

// Graceful shutdown

// Stop stops the API server
func (m *Manager) Stop() { _ = "STUB: not implemented"; return }

// Already stopped

// Done returns a channel that closes when the API server is stopped
func (m *Manager) Done() <-chan struct{} {
	_ = "STUB: not implemented"

	// Uptime returns the server uptime
	return nil
}

func (m *Manager) Uptime() time.Duration { _ = "STUB: not implemented"; return *new(time.Duration) }

// StartTime returns when the server started
func (m *Manager) StartTime() time.Time {
	_ = "STUB: not implemented"

	// Version returns the configured version
	return *new(time.Time)
}

func (m *Manager) Version() string {
	_ = "STUB: not implemented"

	// Namespaces returns the namespaces being forwarded
	return ""
}

func (m *Manager) Namespaces() []string { _ = "STUB: not implemented"; return nil }

// Contexts returns the contexts being used
func (m *Manager) Contexts() []string {
	_ = "STUB: not implemented"

	// TUIEnabled returns whether TUI is also enabled
	return nil
}

func (m *Manager) TUIEnabled() bool { _ = "STUB: not implemented"; return false }
