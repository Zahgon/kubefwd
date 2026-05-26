package fwdtui

import (
	"context"
	"io"
	"sync"

	tea "github.com/charmbracelet/bubbletea"
	log "github.com/sirupsen/logrus"
	"github.com/txn2/kubefwd/pkg/fwdapi/types"
	"github.com/txn2/kubefwd/pkg/fwdmetrics"
	"github.com/txn2/kubefwd/pkg/fwdtui/components"
	"github.com/txn2/kubefwd/pkg/fwdtui/events"
	"github.com/txn2/kubefwd/pkg/fwdtui/state"
)

var (
	tuiEnabled bool
	tuiManager *Manager
	once       sync.Once
	mu         sync.RWMutex
	Version    string // Set by main package before Init

	// Standalone event infrastructure (for API-only mode without TUI)
	standaloneEventBus *events.Bus
	standaloneStore    *state.Store
	eventOnce          sync.Once
)

// Focus tracks which component has focus
type Focus int

const (
	FocusServices Focus = iota
	FocusLogs
	FocusDetail
)

// Manager manages the TUI lifecycle
type Manager struct {
	program         *tea.Program
	model           *RootModel
	store           *state.Store
	eventBus        *events.Bus
	eventCh         chan events.Event
	logCh           chan LogEntryMsg
	metricsCancel   func()
	stopChan        chan struct{}
	doneChan        chan struct{}
	originalOut     io.Writer
	triggerShutdown func()
}

// PodLogsStreamer is a function that streams pod logs from Kubernetes
// It returns an io.ReadCloser that streams log lines
type PodLogsStreamer func(ctx context.Context, namespace, podName, containerName, k8sContext string, tailLines int64) (io.ReadCloser, error)

// RootModel is the main bubbletea model
type RootModel struct {
	// Components
	header    components.HeaderModel
	services  components.ServicesModel
	logs      components.LogsModel
	statusBar components.StatusBarModel
	help      components.HelpModel
	detail    components.DetailModel
	browse    components.BrowseModel

	// State
	store       *state.Store
	eventBus    *events.Bus
	rateHistory *state.RateHistory
	focus       Focus
	quitting    bool

	// Dimensions
	width          int
	height         int
	servicesHeight int
	logsHeight     int
	servicesStartY int // Y where services content begins (for click detection)
	logsStartY     int // Y where logs content begins (for click detection)

	// Channels for async updates
	eventCh   <-chan events.Event
	metricsCh <-chan []fwdmetrics.ServiceSnapshot
	logCh     <-chan LogEntryMsg
	stopCh    <-chan struct{}

	// Callbacks
	triggerShutdown  func()
	streamPodLogs    PodLogsStreamer
	reconnectErrored func() int             // Returns number of services reconnected
	removeForward    func(key string) error // Removes a forward by registry key

	// Pod log streaming state
	logStreamCancel context.CancelFunc
	logStreamCh     chan string
}

// Enable marks TUI mode as enabled
func Enable() { _ = "STUB: not implemented"; return }

// IsEnabled returns whether TUI mode is enabled
func IsEnabled() bool { _ = "STUB: not implemented"; return false }

// EventsEnabled returns true if the event infrastructure is available.
// This is true when either TUI is enabled OR API-only mode initialized events.
func EventsEnabled() bool { _ = "STUB: not implemented"; return false }

// InitEventInfrastructure initializes the event bus and state store for API-only mode.
// This allows events to be published and consumed without the full TUI.
// Safe to call multiple times - only initializes once.
func InitEventInfrastructure() { _ = "STUB: not implemented"; return }

// Subscribe the store to events so it tracks state

// Start the event bus

// handleEventForStore processes a kubefwd event and updates the store
// This is the same logic used by the TUI but extracted for standalone use
func handleEventForStore(store *state.Store, e events.Event) { _ = "STUB: not implemented"; return }

// Remove all services and forwards for this namespace/context

// These events don't require store updates

// handlePodStatusChanged processes pod status change events and updates the store
func handlePodStatusChanged(store *state.Store, e events.Event) { _ = "STUB: not implemented"; return }

// Update hostnames when "active" status arrives with populated hostnames

// GetEventBus returns the global event bus (nil if not initialized)
// Checks TUI manager first, then standalone event bus
func GetEventBus() *events.Bus { _ = "STUB: not implemented"; return nil }

// GetStore returns the global state store (nil if not initialized)
// Checks TUI manager first, then standalone store
func GetStore() *state.Store { _ = "STUB: not implemented"; return nil }

// Init initializes the TUI manager
func Init(shutdownChan <-chan struct{}, triggerShutdown func()) *Manager {
	_ = "STUB: not implemented"
	return nil
}

// Subscribe event bus to forward to our channel

// Buffer full - silently drop event
// This typically happens during shutdown when many removal events occur

// Start event bus

// Start metrics registry

// Subscribe to metrics updates

// Create rate history for sparklines

// Create the model

// Suppress terminal output and capture logs

// Add log hook

// SetPodLogsStreamer sets the function used to stream pod logs
func (m *Manager) SetPodLogsStreamer(streamer PodLogsStreamer) { _ = "STUB: not implemented"; return }

// SetErroredServicesReconnector sets the function used to reconnect errored services
// The function should return the number of services that were triggered for reconnection
func (m *Manager) SetErroredServicesReconnector(reconnector func() int) {
	_ = "STUB: not implemented"
	return
}

// SetBrowseDiscovery sets the Kubernetes discovery adapter for the browse modal
func (m *Manager) SetBrowseDiscovery(discovery types.KubernetesDiscovery) {
	_ = "STUB: not implemented"
	return
}

// SetBrowseNamespaceController sets the namespace controller for the browse modal
func (m *Manager) SetBrowseNamespaceController(nc types.NamespaceController) {
	_ = "STUB: not implemented"
	return
}

// SetBrowseServiceCRUD sets the service CRUD adapter for the browse modal
func (m *Manager) SetBrowseServiceCRUD(sc types.ServiceCRUD) { _ = "STUB: not implemented"; return }

// SetHeaderContext sets the current context displayed in the header
func (m *Manager) SetHeaderContext(ctx string) { _ = "STUB: not implemented"; return }

// SetRemoveForwardCallback sets the function used to remove forwards
func (m *Manager) SetRemoveForwardCallback(remover func(key string) error) {
	_ = "STUB: not implemented"
	return
}

// Run starts the TUI application
func (m *Manager) Run() error {
	_ = "STUB: not implemented"
	// Ensure TERM is set
	return nil
}

// Create the program with mouse support for scrolling
// Hold Shift to select text (standard terminal behavior with mouse capture)

// Run the program - blocks until quit

// Restore log output

// Trigger shutdown of main application

// Stop stops the TUI application
func (m *Manager) Stop() { _ = "STUB: not implemented"; return }

// Done returns a channel that closes when TUI is stopped
func (m *Manager) Done() <-chan struct{} {
	_ = "STUB: not implemented"

	// Emit sends an event if TUI is enabled
	return nil
}

func Emit(event events.Event) { _ = "STUB: not implemented"; return }

// RootModel methods

// Init initializes the model
func (m *RootModel) Init() tea.Cmd { _ = "STUB: not implemented"; return *new(tea.Cmd) }

// No mouse capture - allows text selection everywhere
// Use keyboard: j/k to navigate, Enter to open detail, Tab to switch focus

// Update handles messages
func (m *RootModel) Update(msg tea.Msg) (model tea.Model, cmd tea.Cmd) {
	_ = "STUB: not implemented"
	// Panic recovery to prevent TUI crash from leaving terminal in broken state
	return *new(tea.Model), *new(tea.Cmd)
}

// Check component messages

// Check browse messages

// waitForLogLine returns a command that waits for the next log line
func (m *RootModel) waitForLogLine() tea.Cmd { _ = "STUB: not implemented"; return *new(tea.Cmd) }

// Channel closed, stream ended

// View renders the UI
func (m *RootModel) View() string { _ = "STUB: not implemented"; return "" }

// Overlay help if visible

// Overlay detail view if visible

// Overlay browse modal if visible

// Render header

// Services section with focus accent

// Height() ensures section fills allocated space (content at top, padding below)

// Logs section with focus accent

// Height() ensures section fills allocated space (content at top, padding below)

// Render status bar

// Compose layout with consistent spacing

// blank line before Services

// updateSizes recalculates component sizes
func (m *RootModel) updateSizes() {
	_ = "STUB: not implemented"
	// Measure fixed elements
	return
}

// Fixed lines: section titles (2) + blank line before Services (1)

// Full terminal width

// Available height for services + logs

// Split 75/25 between services and logs (table is more important)

// Store heights

// Calculate Y positions for click detection
// Layout: header, blank, "Services" title, services content, "Logs" title, logs content, status
// after header + blank + title
// after services + title

// Set component sizes - they handle their own rendering

// cycleFocus switches focus between components
func (m *RootModel) cycleFocus() { _ = "STUB: not implemented"; return }

// FocusDetail doesn't participate in tab cycling

// handleMetricsUpdate processes metrics updates
func (m *RootModel) handleMetricsUpdate(msg MetricsUpdateMsg) {
	_ = "STUB: not implemented"
	// Aggregate metrics by pod key
	return
}

// Store rate history for sparklines

// Update detail view if visible

// Find matching port forward and update HTTP logs

// Convert metrics HTTP logs to detail HTTP logs

// handleWindowSizeMsg handles terminal resize events
func (m *RootModel) handleWindowSizeMsg(msg tea.WindowSizeMsg) { _ = "STUB: not implemented"; return }

// handleKeyMsg handles keyboard input
func (m *RootModel) handleKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	_ = "STUB: not implemented"
	// Help modal captures all input when visible
	return *new(tea.Model), *new(tea.Cmd)
}

// Detail view captures all input when visible

// Browse modal captures all input when visible

// Handle global keys

// Route to focused component

// handleGlobalKeys handles global keyboard shortcuts
func (m *RootModel) handleGlobalKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd, bool) {
	_ = "STUB: not implemented"
	return *new(tea.Model), *new(tea.Cmd), false
}

// handleFocusedComponentKey routes key to the focused component
func (m *RootModel) handleFocusedComponentKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	_ = "STUB: not implemented"
	return *new(tea.Model), *new(tea.Cmd)
}

// Detail view handles its own keys in handleKeyMsg before reaching here

// handleMouseMsg handles mouse input
func (m *RootModel) handleMouseMsg(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	_ = "STUB: not implemented"

	// Handle mouse wheel scrolling
	return *new(tea.Model), *new(tea.Cmd)
}

// Detail visible case handled above

// Handle click for focus switching

// handleMouseClick handles mouse click events
func (m *RootModel) handleMouseClick(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	_ = "STUB: not implemented"

	// Check if click is in Services area
	return *new(tea.Model), *new(tea.Cmd)
}

// Check if click is in Logs area

// handlePodLogsRequest handles pod log streaming requests
func (m *RootModel) handlePodLogsRequest(msg components.PodLogsRequestMsg) (tea.Model, tea.Cmd) {
	_ = "STUB: not implemented"
	return *new(tea.Model), *new(tea.Cmd)
}

// Cancel any existing stream

// Create new context for this stream

// streamPodLogsGoroutine streams pod logs in background
func (m *RootModel) streamPodLogsGoroutine(ctx context.Context, logCh chan<- string, namespace, podName, containerName, k8sContext string, tailLines int64) {
	_ = "STUB: not implemented"
	return
}

// handlePodLogLine handles individual log lines from the stream
func (m *RootModel) handlePodLogLine(msg components.PodLogLineMsg) (tea.Model, tea.Cmd) {
	_ = "STUB: not implemented"
	return *new(tea.Model), *new(tea.Cmd)
}

// handleBrowseMessage handles browse modal related messages
func (m *RootModel) handleBrowseMessage(msg tea.Msg) (tea.Model, tea.Cmd, bool) {
	_ = "STUB: not implemented"
	return *new(tea.Model), *new(tea.Cmd), false
}

// handleMetricsUpdateMsg handles metrics update messages
func (m *RootModel) handleMetricsUpdateMsg(msg MetricsUpdateMsg) tea.Cmd {
	_ = "STUB: not implemented"
	return *new(tea.Cmd)
}

// handleKubefwdEventMsg handles kubefwd event messages
func (m *RootModel) handleKubefwdEventMsg(msg KubefwdEventMsg) tea.Cmd {
	_ = "STUB: not implemented"
	return *new(tea.Cmd)
}

// handleLogEntryMsg handles log entry messages
func (m *RootModel) handleLogEntryMsg(msg LogEntryMsg) tea.Cmd {
	_ = "STUB: not implemented"
	return *new(tea.Cmd)
}

// handleOpenDetailMsg handles opening the detail view
func (m *RootModel) handleOpenDetailMsg(msg components.OpenDetailMsg) {
	_ = "STUB: not implemented"
	return
}

// handleRefreshMsg handles refresh requests
func (m *RootModel) handleRefreshMsg() { _ = "STUB: not implemented"; return }

// handlePodLogsErrorMsg handles pod logs error messages
func (m *RootModel) handlePodLogsErrorMsg(msg components.PodLogsErrorMsg) {
	_ = "STUB: not implemented"
	return
}

// handleShutdownMsg handles shutdown messages
func (m *RootModel) handleShutdownMsg() (tea.Model, tea.Cmd) {
	_ = "STUB: not implemented"
	return *new(tea.Model), *new(tea.Cmd)
}

// handleComponentMessage handles component-specific messages
func (m *RootModel) handleComponentMessage(msg tea.Msg) (tea.Model, tea.Cmd, bool) {
	_ = "STUB: not implemented"
	return *new(tea.Model), *new(tea.Cmd), false
}

// handlePodLogsStopMsg handles stopping pod log streaming
func (m *RootModel) handlePodLogsStopMsg() { _ = "STUB: not implemented"; return }

// handleReconnectErroredMsg handles reconnect requests
func (m *RootModel) handleReconnectErroredMsg() (tea.Model, tea.Cmd) {
	_ = "STUB: not implemented"
	return *new(tea.Model), *new(tea.Cmd)
}

// handleRemoveForward handles forward removal requests
func (m *RootModel) handleRemoveForward(msg components.RemoveForwardMsg) (tea.Model, tea.Cmd) {
	_ = "STUB: not implemented"
	return *new(tea.Model), *new(tea.Cmd)
}

// buildForwardKey creates a forward key from event data
func buildForwardKey(e events.Event) string { _ = "STUB: not implemented"; return "" }

// parseStatusString converts a status string to ForwardStatus
func parseStatusString(status string) state.ForwardStatus {
	_ = "STUB: not implemented"
	return *new(state.ForwardStatus)
}

// handlePodAddedEvent processes a PodAdded event
func (m *RootModel) handlePodAddedEvent(e events.Event) { _ = "STUB: not implemented"; return }

// handlePodStatusChangedEvent processes a PodStatusChanged event
func (m *RootModel) handlePodStatusChangedEvent(e events.Event) { _ = "STUB: not implemented"; return }

// handleServiceRemovedEvent processes a ServiceRemoved event
func (m *RootModel) handleServiceRemovedEvent(e events.Event) { _ = "STUB: not implemented"; return }

// handleKubefwdEvent processes kubefwd events
func (m *RootModel) handleKubefwdEvent(e events.Event) { _ = "STUB: not implemented"; return }

// These events are handled elsewhere or ignored

// tuiLogHook is a logrus hook that sends logs to the TUI
type tuiLogHook struct {
	logCh  chan<- LogEntryMsg
	stopCh <-chan struct{}
}

func (h *tuiLogHook) Levels() []log.Level { _ = "STUB: not implemented"; return nil }

func (h *tuiLogHook) Fire(entry *log.Entry) error { _ = "STUB: not implemented"; return nil }

// Buffer full - silently drop during shutdown

// Shutdown in progress, silently drop

// Not shutting down but buffer full - this is rare
