package components

import (
	"time"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/txn2/kubefwd/pkg/fwdtui/state"
)

// Tab constants
const (
	TabInfo = iota
	TabHTTP
	TabLogs
)

// HTTPLogEntry represents an HTTP request/response log entry
type HTTPLogEntry struct {
	Timestamp  time.Time
	Method     string
	Path       string
	StatusCode int
	Duration   time.Duration
	Size       int64
}

// DetailModel displays detailed information for a selected forward
type DetailModel struct {
	visible     bool
	width       int
	height      int
	forwardKey  string
	snapshot    *state.ForwardSnapshot
	store       *state.Store
	rateHistory *state.RateHistory

	// Tab state
	currentTab int // 0=Info, 1=HTTP, 2=Logs

	// HTTP tab state
	httpLogs         []HTTPLogEntry
	httpScrollOffset int
	maxHTTPLogs      int

	// Logs tab state
	podLogs           []string
	logsViewport      viewport.Model
	logsViewportReady bool
	logsLoading       bool
	logsStreaming     bool
	logsAutoFollow    bool // auto-scroll to bottom on new logs
	logsError         string
	maxPodLogs        int

	// Sparkline width
	sparklineWidth int

	// Clipboard feedback
	copiedIndex   int  // -1 = none, 0+ = which connect string was copied
	copiedVisible bool // Show "Copied!" feedback
}

// NewDetailModel creates a new detail view model
func NewDetailModel(store *state.Store, history *state.RateHistory) DetailModel {
	_ = "STUB: not implemented"
	return *new(DetailModel)
}

// Show opens the detail view for the given forward key
func (m *DetailModel) Show(forwardKey string) { _ = "STUB: not implemented"; return }

// Reset viewport, will init on first render

// auto-follow by default

// Get initial snapshot

// Hide closes the detail view and returns a command to stop log streaming
func (m *DetailModel) Hide() tea.Cmd { _ = "STUB: not implemented"; return *new(tea.Cmd) }

// IsVisible returns whether the detail view is visible
func (m *DetailModel) IsVisible() bool {
	_ = "STUB: not implemented"

	// GetForwardKey returns the key of the currently displayed forward
	return false
}

func (m *DetailModel) GetForwardKey() string { _ = "STUB: not implemented"; return "" }

// SetSize updates the dimensions
func (m *DetailModel) SetSize(width, height int) { _ = "STUB: not implemented"; return }

// Adjust sparkline width based on available space

// Resize logs viewport if ready

// getLogsViewportWidth returns the width for the logs viewport
func (m *DetailModel) getLogsViewportWidth() int {
	_ = "STUB: not implemented"
	// Account for box padding/borders
	return 0
}

// getLogsViewportHeight returns the height for the logs viewport
func (m *DetailModel) getLogsViewportHeight() int { _ = "STUB: not implemented"; return 0 }

// Account for status line when streaming

// UpdateSnapshot refreshes the snapshot data
func (m *DetailModel) UpdateSnapshot() { _ = "STUB: not implemented"; return }

// AddHTTPLog adds an HTTP log entry
func (m *DetailModel) AddHTTPLog(entry HTTPLogEntry) { _ = "STUB: not implemented"; return }

// ClearHTTPLogs clears all HTTP log entries
func (m *DetailModel) ClearHTTPLogs() { _ = "STUB: not implemented"; return }

// SetHTTPLogs sets the HTTP log entries (used when getting logs from metrics)
func (m *DetailModel) SetHTTPLogs(logs []HTTPLogEntry) {
	_ = "STUB: not implemented"

	// SetPodLogs sets the pod logs
	return
}

func (m *DetailModel) SetPodLogs(logs []string) { _ = "STUB: not implemented"; return }

// Initialize viewport if needed (must happen in Update, not View)

// AppendLogLine appends a single log line
func (m *DetailModel) AppendLogLine(line string) { _ = "STUB: not implemented"; return }

// Trim if exceeding max

// Initialize viewport if needed (must happen in Update, not View)

// Update viewport content

// Auto-scroll to bottom if following

// updateLogsViewportContent rebuilds the viewport content from pod logs
func (m *DetailModel) updateLogsViewportContent() { _ = "STUB: not implemented"; return }

// initLogsViewport initializes the logs viewport if not already ready
func (m *DetailModel) initLogsViewport() { _ = "STUB: not implemented"; return }

// SetLogsLoading sets the loading state for logs
func (m *DetailModel) SetLogsLoading(loading bool) { _ = "STUB: not implemented"; return }

// SetLogsStreaming sets the streaming state for logs
func (m *DetailModel) SetLogsStreaming(streaming bool) { _ = "STUB: not implemented"; return }

// IsLogsStreaming returns whether logs are currently streaming
func (m *DetailModel) IsLogsStreaming() bool { _ = "STUB: not implemented"; return false }

// SetLogsError sets an error message for the logs tab
func (m *DetailModel) SetLogsError(err string) { _ = "STUB: not implemented"; return }

// GetCurrentTab returns the current tab index
func (m *DetailModel) GetCurrentTab() int { _ = "STUB: not implemented"; return 0 }

// GetSnapshot returns the current snapshot
func (m *DetailModel) GetSnapshot() *state.ForwardSnapshot {
	_ = "STUB: not implemented"

	// ClearCopiedMsg is sent to clear the "Copied!" feedback
	return nil
}

type ClearCopiedMsg struct{}

// PodLogsRequestMsg is sent to request pod logs streaming
type PodLogsRequestMsg struct {
	Namespace     string
	PodName       string
	ContainerName string
	Context       string
	TailLines     int64
}

// PodLogsStopMsg is sent to stop pod logs streaming
type PodLogsStopMsg struct{}

// PodLogLineMsg contains a single log line from the stream
type PodLogLineMsg struct {
	Line string
}

// PodLogsErrorMsg indicates an error fetching logs
type PodLogsErrorMsg struct {
	Error error
}

// ReconnectErroredMsg signals request to reconnect errored services
type ReconnectErroredMsg struct{}

// Init implements tea.Model
func (m *DetailModel) Init() tea.Cmd {
	_ = "STUB: not implemented"

	// handleClearCopied handles the ClearCopiedMsg
	return *new(tea.Cmd)
}

func (m *DetailModel) handleClearCopied() (DetailModel, tea.Cmd) {
	_ = "STUB: not implemented"
	return *new(DetailModel), *new(tea.Cmd)
}

// handlePodLogLine handles incoming log lines
func (m *DetailModel) handlePodLogLine(line string) (DetailModel, tea.Cmd) {
	_ = "STUB: not implemented"
	return *new(DetailModel), *new(tea.Cmd)
}

// handlePodLogsError handles log streaming errors
func (m *DetailModel) handlePodLogsError(err error) (DetailModel, tea.Cmd) {
	_ = "STUB: not implemented"
	return *new(DetailModel), *new(tea.Cmd)
}

// handleNumberKey handles number keys 1-9 for copying connect strings
func (m *DetailModel) handleNumberKey(key string) (DetailModel, tea.Cmd) {
	_ = "STUB: not implemented"
	return *new(DetailModel), *new(tea.Cmd)
}

// handleTabNavigation handles tab/shift+tab navigation
func (m *DetailModel) handleTabNavigation(forward bool) (DetailModel, tea.Cmd) {
	_ = "STUB: not implemented"
	return *new(DetailModel), *new(tea.Cmd)
}

// Stop streaming if leaving Logs tab

// Start streaming if entering Logs tab

// handleYankKey handles the 'y' key for copying
func (m *DetailModel) handleYankKey() (DetailModel, tea.Cmd) {
	_ = "STUB: not implemented"
	return *new(DetailModel), *new(tea.Cmd)
}

// handleHTTPScroll handles scroll operations for HTTP tab
func (m *DetailModel) handleHTTPScroll(delta int) { _ = "STUB: not implemented"; return }

// handleVimScrollHTTP handles j/k/g/G for HTTP tab, returns true if handled
func (m *DetailModel) handleVimScrollHTTP(key string) bool { _ = "STUB: not implemented"; return false }

// handleVimScrollLogs handles j/k/g/G for Logs tab
func (m *DetailModel) handleVimScrollLogs(key string) { _ = "STUB: not implemented"; return }

// handleVimScroll handles j/k/g/G keys
func (m *DetailModel) handleVimScroll(key string) (DetailModel, tea.Cmd) {
	_ = "STUB: not implemented"
	return *new(DetailModel), *new(tea.Cmd)
}

// handleArrowScroll handles arrow keys, page up/down, ctrl+d/u
func (m *DetailModel) handleArrowScroll(key string) (DetailModel, tea.Cmd) {
	_ = "STUB: not implemented"
	return *new(DetailModel), *new(tea.Cmd)
}

// For Logs tab with up keys, pause auto-follow

// handleHomeEnd handles home/end keys
func (m *DetailModel) handleHomeEnd(key string) (DetailModel, tea.Cmd) {
	_ = "STUB: not implemented"
	return *new(DetailModel), *new(tea.Cmd)
}

// handleKeyMsg handles all keyboard input
func (m *DetailModel) handleKeyMsg(msg tea.KeyMsg) (DetailModel, tea.Cmd) {
	_ = "STUB: not implemented"
	return *

	// Number keys 1-9 for copying connect strings
	new(DetailModel), *new(tea.Cmd)
}

// handleMouseMsg handles mouse input
func (m *DetailModel) handleMouseMsg(msg tea.MouseMsg) (DetailModel, tea.Cmd) {
	_ = "STUB: not implemented"
	return *new(DetailModel), *new(tea.Cmd)
}

// Update handles keyboard input for the detail view
func (m *DetailModel) Update(msg tea.Msg) (DetailModel, tea.Cmd) {
	_ = "STUB: not implemented"
	return *new(DetailModel), *new(tea.Cmd)
}

// Let viewport handle its own updates

// requestPodLogs returns a command to request pod logs
func (m *DetailModel) requestPodLogs() tea.Cmd { _ = "STUB: not implemented"; return *new(tea.Cmd) }

// getViewportHeight returns the available viewport height for tab content
func (m *DetailModel) getViewportHeight() int {
	_ = "STUB: not implemented"
	// Use same box height calculation as View()
	return 0
}

// Inner height minus: borders (2), padding (2), tab bar (2 lines), footer (1)

// getHTTPMaxScroll returns the maximum scroll offset for HTTP logs
func (m *DetailModel) getHTTPMaxScroll() int { _ = "STUB: not implemented"; return 0 }

// getConnectStrings returns all hostname:port combinations
func (m *DetailModel) getConnectStrings() []string { _ = "STUB: not implemented"; return nil }

// copyToClipboard copies text to system clipboard
func copyToClipboard(text string) bool { _ = "STUB: not implemented"; return false }

// Prefer Wayland-native tool when running under Wayland,
// fall back to X11 tools otherwise.

// clearCopiedAfterDelay returns a command that clears the copied feedback
func clearCopiedAfterDelay() tea.Cmd { _ = "STUB: not implemented"; return *new(tea.Cmd) }

// View renders the detail view
func (m *DetailModel) View() string { _ = "STUB: not implemented"; return "" }

// Calculate dimensions with padding

// Fixed height: window height minus padding (6 lines total for top/bottom margins)

// Render tab bar

// Render content based on current tab

// Footer with keybindings

// Calculate content height and pad to fill the box
// Box inner height = boxHeight - 2 (borders) - 2 (padding from DetailBorderStyle)

// +1 for footer line

// Add footer

// Style the box with fixed dimensions

// -2 for top/bottom borders

// renderTabBar renders the tab bar
func (m *DetailModel) renderTabBar() string { _ = "STUB: not implemented"; return "" }

// Active tab

// Inactive tab

// renderInfoTab renders the Info tab content
//
//goland:noinspection DuplicatedCode
func (m *DetailModel) renderInfoTab() string { _ = "STUB: not implemented"; return "" }

// Status

// Connect Strings - show numbered hostname:port combinations for copying

// Only show up to 9 (keys 1-9)

// Highlight the copied item

// Pod Info

// Bandwidth

// Get rate history for sparklines

// Received

// Sent

//goland:noinspection DuplicatedCode

// renderHTTPTab renders the HTTP tab content
func (m *DetailModel) renderHTTPTab() string { _ = "STUB: not implemented"; return "" }

// Show logs in chronological order (oldest first, newest at bottom)

// Timestamp

// Method with color

// Path (truncate if too long)

// Status code with color

// Duration

// Size

// Scroll indicator

// renderLogsTab renders the Logs tab content
func (m *DetailModel) renderLogsTab() string { _ = "STUB: not implemented"; return "" }

// Show error if present

// Show loading state when waiting for logs (either loading or streaming started but no logs yet)

// Viewport should already be initialized in Update() via AppendLogLine/SetPodLogs

// Status line: streaming state, container name, and follow indicator

// Show container name if available

// Render viewport (handles scrolling + clipping)

// renderStatus renders the status with appropriate styling
func (m *DetailModel) renderStatus(status state.ForwardStatus) string {
	_ = "STUB: not implemented"
	return ""
}

// renderMethod renders an HTTP method with appropriate color
func (m *DetailModel) renderMethod(method string) string { _ = "STUB: not implemented"; return "" }

// renderStatusCode renders an HTTP status code with appropriate color
func (m *DetailModel) renderStatusCode(code int) string { _ = "STUB: not implemented"; return "" }

// renderFooter renders the footer with keybindings based on current tab
func (m *DetailModel) renderFooter() string { _ = "STUB: not implemented"; return "" }

// formatDuration formats a duration in a human-readable way
func formatDuration(d time.Duration) string { _ = "STUB: not implemented"; return "" }

// wrapLogText wraps text to fit within the given width
func wrapLogText(text string, width int) string { _ = "STUB: not implemented"; return "" }

// Find a good break point (space)
