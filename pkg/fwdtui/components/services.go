package components

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/evertras/bubble-table/table"
	"github.com/txn2/kubefwd/pkg/fwdtui/state"
)

// OpenDetailMsg is sent when detail view should open (kept for compatibility)
type OpenDetailMsg struct {
	Key string
}

// RemoveForwardMsg is sent when a forward should be removed
type RemoveForwardMsg struct {
	RegistryKey string // service.namespace.context key for registry lookup
}

// Column keys
const (
	colKeyKey         = "_key"         // Hidden key column for row identification
	colKeyRegistryKey = "_registrykey" // Hidden registry key for service removal
	colKeyHostname    = "hostname"
	colKeyLocalAddr   = "localaddr"
	colKeyPod         = "pod"
	colKeyPort        = "port"
	colKeyNamespace   = "namespace"
	colKeyContext     = "context"
	colKeyStatus      = "status"
	colKeyBytesIn     = "bytesin"
	colKeyBytesOut    = "bytesout"
	colKeyRateIn      = "ratein"
	colKeyRateOut     = "rateout"
)

// ServicesModel displays the services table
type ServicesModel struct {
	table         table.Model
	store         *state.Store
	width         int
	height        int
	pageSize      int // Current page size for click-to-row calculation
	focused       bool
	showNS        bool // Show namespace column
	showCtx       bool // Show context column
	showBandwidth bool // Show bandwidth columns (Total In/Out, Rate In/Out)
	compactView   bool // Compact view: show Port instead of Local Address + Pod
	filtering     bool
	filterText    string
}

// NewServicesModel creates a new services model
func NewServicesModel(store *state.Store) ServicesModel {
	_ = "STUB: not implemented"
	return *new(ServicesModel)
}

// Default to compact view

// Default to compact view - more useful for developers

// buildColumns creates the table columns based on visibility settings
func buildColumns(showNS, showCtx, showBandwidth, compactView bool) []table.Column {
	_ = "STUB: not implemented"
	return nil
}

// Init initializes the services model
func (m *ServicesModel) Init() tea.Cmd {
	_ = "STUB: not implemented"

	// handleFilterKeyMsg handles key messages while in filtering mode
	return *new(tea.Cmd)
}

func (m *ServicesModel) handleFilterKeyMsg(msg tea.KeyMsg) (ServicesModel, tea.Cmd) {
	_ = "STUB: not implemented"
	return *new(ServicesModel), *new(tea.Cmd)
}

// handleNormalKeyMsg handles key messages in normal (non-filtering) mode
// Returns the updated model, command, and whether the key was fully handled
func (m *ServicesModel) handleNormalKeyMsg(msg tea.KeyMsg) (ServicesModel, tea.Cmd, bool) {
	_ = "STUB: not implemented"
	return *new(ServicesModel), *new(tea.Cmd), false
}

// handleMouseMsg handles mouse messages for scrolling
func (m *ServicesModel) handleMouseMsg(msg tea.MouseMsg) { _ = "STUB: not implemented"; return }

// Other mouse buttons not handled

// Update handles messages for the services table
func (m *ServicesModel) Update(msg tea.Msg) (ServicesModel, tea.Cmd) {
	_ = "STUB: not implemented"
	return *new(ServicesModel), *new(tea.Cmd)
}

// rebuildColumns rebuilds the table columns based on current visibility settings
func (m *ServicesModel) rebuildColumns() { _ = "STUB: not implemented"; return }

// Refresh updates the table with current data from the store
func (m *ServicesModel) Refresh() { _ = "STUB: not implemented"; return }

// Check if we need namespace/context columns

// Rebuild columns if visibility changed

// Build rows

// Store the forward key for detail view
// Store the registry key for removal

// View renders the services table (no border - parent handles that)
func (m *ServicesModel) View() string { _ = "STUB: not implemented"; return "" }

// SetFocus sets the focus state of the table
func (m *ServicesModel) SetFocus(focused bool) { _ = "STUB: not implemented"; return }

// SetSize updates the table dimensions
func (m *ServicesModel) SetSize(width, height int) { _ = "STUB: not implemented"; return }

// Table chrome with BorderRounded(): top border (1) + header (1) + separator (1) + bottom border (1) = 4
// Plus possible filter line (1) = 5 total reserved

// IsFiltering returns whether the table is in filter mode
func (m *ServicesModel) IsFiltering() bool {
	_ = "STUB: not implemented"

	// statusStyle returns the lipgloss style for a status
	return false
}

func statusStyle(status state.ForwardStatus) lipgloss.Style {
	_ = "STUB: not implemented"
	return *new(lipgloss.Style)
}

// humanBytes formats bytes to human-readable string
func humanBytes(b uint64) string { _ = "STUB: not implemented"; return "" }

// Bounds check: cap at exabytes (index 5)

// humanRate formats bytes/sec to human-readable string
func humanRate(rate float64) string { _ = "STUB: not implemented"; return "" }

// Bounds check: cap at exabytes (index 5)

// formatPort formats the port mapping (local→pod)
func formatPort(localPort, podPort string) string { _ = "STUB: not implemented"; return "" }

// GetSelectedKey returns the key of the currently highlighted row, or empty string if none
func (m *ServicesModel) GetSelectedKey() string { _ = "STUB: not implemented"; return "" }

// GetSelectedRegistryKey returns the registry key (service.namespace.context) of the currently highlighted row
func (m *ServicesModel) GetSelectedRegistryKey() string { _ = "STUB: not implemented"; return "" }

// HasSelection returns true if a row is selected
func (m *ServicesModel) HasSelection() bool { _ = "STUB: not implemented"; return false }

// SelectByY selects a row based on the Y position within the services panel
func (m *ServicesModel) SelectByY(y int) {
	_ = "STUB: not implemented"
	// Account for table chrome:
	// - Filter line (if visible): 1 line
	// - Top border: 1 line
	// - Header row: 1 line
	// - Header separator: 1 line
	// Total offset: 3 lines (or 4 if filtering)
	return
}

// Calculate absolute row index based on current page
// Current page is determined by the currently highlighted row

// Use bubble-table's WithHighlightedRow API
