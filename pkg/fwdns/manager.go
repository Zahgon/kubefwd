// Package fwdns provides dynamic namespace watcher management for kubefwd.
// It enables runtime addition and removal of namespace watchers, supporting
// dynamic control of which namespaces are being forwarded.
package fwdns

import (
	"sync"
	"time"

	v1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes"
	restclient "k8s.io/client-go/rest"
	"k8s.io/client-go/tools/cache"

	"github.com/txn2/kubefwd/pkg/fwdcfg"
	"github.com/txn2/kubefwd/pkg/fwdport"
	"github.com/txn2/kubefwd/pkg/fwdservice"
)

// WatcherKey creates a unique key for a namespace/context combination
func WatcherKey(namespace, k8sContext string) string { _ = "STUB: not implemented"; return "" }

// NamespaceManager manages the lifecycle of namespace watchers.
// It supports dynamic addition and removal of namespace watchers at runtime.
type NamespaceManager struct {
	mu       sync.RWMutex
	watchers map[string]*NamespaceWatcher // key: "namespace.context"

	// Shared resources
	hostFile   *fwdport.HostFileWithLock
	configPath string

	// Configuration for new watchers
	domain          string
	portMapping     []string
	timeout         int
	fwdConfigPath   string
	fwdReservations []string
	resyncInterval  time.Duration
	retryInterval   time.Duration
	autoReconnect   bool
	labelSelector   string
	fieldSelector   string

	// Kubernetes config
	configGetter *fwdcfg.ConfigGetter
	clientSets   map[string]kubernetes.Interface   // context -> clientSet
	restClients  map[string]*restclient.RESTClient // context -> restClient
	restConfigs  map[string]*restclient.Config     // context -> restConfig

	// Counters for IP allocation
	contextIndex   map[string]int // context -> cluster index
	namespaceIndex map[string]int // namespace.context -> namespace index

	// Global stop channel (from main)
	globalStopCh <-chan struct{}

	// Done channel signals all watchers stopped
	doneCh chan struct{}

	// Ad-hoc IP locks for services added without namespace watchers
	adHocIPLocks   map[string]*sync.Mutex // key: namespace.context -> lock
	adHocIPLocksMu sync.RWMutex
}

// NamespaceInfo provides information about a watched namespace
type NamespaceInfo struct {
	Key           string    `json:"key"`
	Namespace     string    `json:"namespace"`
	Context       string    `json:"context"`
	ServiceCount  int       `json:"serviceCount"`
	ActiveCount   int       `json:"activeCount"`
	ErrorCount    int       `json:"errorCount"`
	StartedAt     time.Time `json:"startedAt"`
	Running       bool      `json:"running"`
	LabelSelector string    `json:"labelSelector,omitempty"`
	FieldSelector string    `json:"fieldSelector,omitempty"`
}

// WatcherOpts configures a namespace watcher
type WatcherOpts struct {
	LabelSelector string
	FieldSelector string
}

// ManagerConfig configures the NamespaceManager
type ManagerConfig struct {
	HostFile        *fwdport.HostFileWithLock
	ConfigPath      string
	Domain          string
	PortMapping     []string
	Timeout         int
	FwdConfigPath   string
	FwdReservations []string
	ResyncInterval  time.Duration
	RetryInterval   time.Duration
	AutoReconnect   bool
	LabelSelector   string
	FieldSelector   string
	GlobalStopCh    <-chan struct{}
}

// NewManager creates a new NamespaceManager
func NewManager(cfg ManagerConfig) *NamespaceManager { _ = "STUB: not implemented"; return nil }

// StartWatcher starts a namespace watcher for the given context and namespace
func (m *NamespaceManager) StartWatcher(ctx, namespace string, opts WatcherOpts) (*NamespaceInfo, error) {
	_ = "STUB: not implemented"
	// If no context specified, use current context
	return nil, nil
}

// Unblock this namespace in case it was previously removed
// This allows AddForward to work again for this namespace

// Check if already watching

// Get or create clientSet for context

// Allocate indices for IP addressing

// Merge selectors (watcher opts override defaults)

// Create watcher

// Set running with mutex for proper memory visibility

// Start watching in background

// StopWatcher stops the namespace watcher for the given context and namespace
func (m *NamespaceManager) StopWatcher(ctx, namespace string) error {
	_ = "STUB: not implemented"
	// If no context specified, use current context
	return nil
}

// IMPORTANT: Block this namespace in the state store FIRST, before stopping.
// This prevents race condition where in-flight port forward events re-add entries.
// Must be done synchronously (not via event) to ensure block is set before any events.

// Stop the watcher

// Wait for it to finish

// Remove all services for this namespace from the registry

// Also emit event for any other listeners (TUI update, etc.)

// Remove from map

// ListWatchers returns information about all active watchers
func (m *NamespaceManager) ListWatchers() []NamespaceInfo { _ = "STUB: not implemented"; return nil }

// GetWatcher returns the watcher for a given key
func (m *NamespaceManager) GetWatcher(ctx, namespace string) *NamespaceWatcher {
	_ = "STUB: not implemented"
	return nil
}

// GetWatcherByKey returns the watcher for a given key
func (m *NamespaceManager) GetWatcherByKey(key string) *NamespaceWatcher {
	_ = "STUB: not implemented"
	return nil
}

// Done returns a channel that closes when all watchers have stopped
func (m *NamespaceManager) Done() <-chan struct{} {
	_ = "STUB: not implemented"

	// StopAll stops all watchers
	return nil
}

func (m *NamespaceManager) StopAll() { _ = "STUB: not implemented"; return }

// Stop all watchers in parallel

// GetClientSet returns the clientSet for a context
func (m *NamespaceManager) GetClientSet(ctx string) kubernetes.Interface {
	_ = "STUB: not implemented"
	return *new(kubernetes.Interface)
}

// SetClientSet sets a clientSet for a context (for testing)
func (m *NamespaceManager) SetClientSet(ctx string, clientSet kubernetes.Interface) {
	_ = "STUB: not implemented"
	return
}

// getOrCreateClient gets or creates kubernetes clients for a context
func (m *NamespaceManager) getOrCreateClient(ctx string) (kubernetes.Interface, *restclient.Config, *restclient.RESTClient, error) {
	_ = "STUB: not implemented"
	// Check cache first (already holding lock)
	return *new(kubernetes.Interface), nil, nil, nil
}

// Create REST config

// Create clientSet

// Create REST client

// Cache

// getContextIndex returns a unique index for a context (for IP allocation)
func (m *NamespaceManager) getContextIndex(ctx string) int { _ = "STUB: not implemented"; return 0 }

// getNamespaceIndex returns a unique index for a namespace.context (for IP allocation)
func (m *NamespaceManager) getNamespaceIndex(key string) int { _ = "STUB: not implemented"; return 0 }

// removeNamespaceServices removes all services for a namespace from the registry
func (m *NamespaceManager) removeNamespaceServices(namespace, ctx string) {
	_ = "STUB: not implemented"
	// Get all service keys for this namespace
	return
}

// GetOrCreateClient gets or creates kubernetes clients for a context (public wrapper)
func (m *NamespaceManager) GetOrCreateClient(ctx string) (kubernetes.Interface, *restclient.Config, *restclient.RESTClient, error) {
	_ = "STUB: not implemented"
	return *new(kubernetes.Interface), nil, nil, nil
}

// GetContextIndex returns a unique index for a context (for IP allocation)
func (m *NamespaceManager) GetContextIndex(ctx string) int { _ = "STUB: not implemented"; return 0 }

// GetNamespaceIndex returns a unique index for a namespace.context key (for IP allocation)
func (m *NamespaceManager) GetNamespaceIndex(key string) int { _ = "STUB: not implemented"; return 0 }

// GetOrCreateIPLock returns an IP lock for the given namespace/context.
// If a watcher exists for this namespace, returns its lock.
// Otherwise, creates/returns an ad-hoc lock for services added without watchers.
func (m *NamespaceManager) GetOrCreateIPLock(ctx, namespace string) *sync.Mutex {
	_ = "STUB: not implemented"
	return nil
}

// Check if watcher exists

// Create/get ad-hoc lock

// GetCurrentContext returns the current kubernetes context
func (m *NamespaceManager) GetCurrentContext() (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// CreateServiceFWD creates a ServiceFWD for a specific service without a namespace watcher.
// The caller must add it to fwdsvcregistry.Add() to start forwarding.
func (m *NamespaceManager) CreateServiceFWD(ctx, namespace string, svc *v1.Service) (*fwdservice.ServiceFWD, error) {
	_ = "STUB: not implemented"
	// Validate selector
	return nil, nil
}

// If no context specified, use current context

// Get or create K8s clients for context

// Get indices for IP allocation

// Get or create IP lock for this namespace

// Create ServiceFWD

// parsePortMapPublic converts string mappings to PortMap slice (package-level helper)
func parsePortMapPublic(mappings []string) *[]fwdservice.PortMap {
	_ = "STUB: not implemented"
	return nil
}

// NamespaceWatcher watches a single namespace for service events
type NamespaceWatcher struct {
	manager    *NamespaceManager
	key        string
	namespace  string
	context    string
	clientSet  kubernetes.Interface
	restConfig *restclient.Config
	restClient *restclient.RESTClient
	clusterN   int
	namespaceN int

	labelSelector string
	fieldSelector string

	controller cache.Controller
	stopCh     chan struct{}
	doneCh     chan struct{}
	ipLock     *sync.Mutex

	startedAt time.Time
	running   bool
	runningMu sync.RWMutex
}

// Run starts the namespace watcher (blocking)
// Note: running is set to true in StartWatcher() before this goroutine starts
func (w *NamespaceWatcher) Run() { _ = "STUB: not implemented"; return }

// Apply filtering

// Create informer

// Listen for global stop or local stop

// Run the controller (blocking)

// Stop signals the watcher to stop
func (w *NamespaceWatcher) Stop() { _ = "STUB: not implemented"; return }

// Already stopped

// Done returns a channel that closes when the watcher stops
func (w *NamespaceWatcher) Done() <-chan struct{} {
	_ = "STUB: not implemented"

	// Running returns true if the watcher is currently running
	return nil
}

func (w *NamespaceWatcher) Running() bool { _ = "STUB: not implemented"; return false }

// Info returns information about this watcher
func (w *NamespaceWatcher) Info() *NamespaceInfo {
	_ = "STUB: not implemented"
	// Count services for this namespace
	return nil
}

// Count active/error status (would need to check port forwards)
// For now, count all as active if they exist

// addServiceHandler handles new service events
func (w *NamespaceWatcher) addServiceHandler(obj interface{}) { _ = "STUB: not implemented"; return }

// Check if service has a valid config to do forwarding

// Define a service to forward

// Add to registry

// deleteServiceHandler handles service deletion events
func (w *NamespaceWatcher) deleteServiceHandler(obj interface{}) { _ = "STUB: not implemented"; return }

// Remove from registry

// updateServiceHandler handles service update events
func (w *NamespaceWatcher) updateServiceHandler(oldObj interface{}, newObj interface{}) {
	_ = "STUB: not implemented"
	return
}

// Check if selector or ports changed

// Find and resync the service

// force=true

// parsePortMap converts string mappings to PortMap slice
func (w *NamespaceWatcher) parsePortMap(mappings []string) *[]fwdservice.PortMap {
	_ = "STUB: not implemented"
	return nil
}

// splitPortMapping splits a port mapping string "source:target"
func splitPortMapping(s string) []string { _ = "STUB: not implemented"; return nil }
