package components

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/txn2/kubefwd/pkg/fwdapi/types"
)

// BrowseView represents the current view level in the browse modal
type BrowseView int

const (
	NamespacesView BrowseView = iota
	ContextsView
	ServicesView
)

// BrowseModel implements the browse modal for discovering and forwarding services
type BrowseModel struct {
	visible bool
	width   int
	height  int

	// Navigation state
	currentView       BrowseView
	currentContext    string
	selectedNamespace string

	// Data (cached from API calls)
	contexts   []types.K8sContext
	namespaces []types.K8sNamespace
	services   []types.K8sService

	// UI state
	selectedIndex int
	scrollOffset  int
	loading       bool
	errorMsg      string

	// Injected dependencies (set via SetDiscovery/SetController)
	discovery           types.KubernetesDiscovery
	namespaceController types.NamespaceController
	serviceCRUD         types.ServiceCRUD
}

// Browse modal message types

// BrowseContextsLoadedMsg is sent when contexts are loaded
type BrowseContextsLoadedMsg struct {
	Contexts       []types.K8sContext
	CurrentContext string
	Error          error
}

// BrowseNamespacesLoadedMsg is sent when namespaces are loaded
type BrowseNamespacesLoadedMsg struct {
	Namespaces []types.K8sNamespace
	Error      error
}

// BrowseServicesLoadedMsg is sent when services are loaded
type BrowseServicesLoadedMsg struct {
	Services []types.K8sService
	Error    error
}

// ServiceForwardedMsg is sent when a service is successfully forwarded
type ServiceForwardedMsg struct {
	Key         string
	ServiceName string
	Namespace   string
	LocalIP     string
	Hostnames   []string
	Error       error
}

// NamespaceForwardedMsg is sent when a namespace is successfully forwarded
type NamespaceForwardedMsg struct {
	Namespace    string
	Context      string
	ServiceCount int
	Error        error
}

// NewBrowseModel creates a new browse model
func NewBrowseModel() BrowseModel { _ = "STUB: not implemented"; return *new(BrowseModel) }

// SetDiscovery sets the Kubernetes discovery adapter
func (m *BrowseModel) SetDiscovery(d types.KubernetesDiscovery) {
	_ = "STUB: not implemented"

	// SetNamespaceController sets the namespace controller
	return
}

func (m *BrowseModel) SetNamespaceController(nc types.NamespaceController) {
	_ = "STUB: not implemented"
	return
}

// SetServiceCRUD sets the service CRUD adapter
func (m *BrowseModel) SetServiceCRUD(sc types.ServiceCRUD) {
	_ = "STUB: not implemented"

	// IsVisible returns whether the modal is visible
	return
}

func (m *BrowseModel) IsVisible() bool {
	_ = "STUB: not implemented"

	// Show opens the browse modal and loads initial data
	return false
}

func (m *BrowseModel) Show() tea.Cmd { _ = "STUB: not implemented"; return *new(tea.Cmd) }

// Load contexts first to get current context, then load namespaces

// Hide closes the browse modal
func (m *BrowseModel) Hide() { _ = "STUB: not implemented"; return }

// SetSize sets the modal dimensions
func (m *BrowseModel) SetSize(width, height int) { _ = "STUB: not implemented"; return }

// Init implements tea.Model
func (m *BrowseModel) Init() tea.Cmd {
	_ = "STUB: not implemented"

	// Update handles messages for the browse modal
	return *new(tea.Cmd)
}

func (m *BrowseModel) Update(msg tea.Msg) (BrowseModel, tea.Cmd) {
	_ = "STUB: not implemented"
	return *new(BrowseModel), *new(tea.Cmd)
}

// Now load namespaces for current context

// 0 is "Forward All"

// Reload services to update forwarded status

// Close modal after forwarding namespace

// handleKeyMsg handles keyboard input
func (m *BrowseModel) handleKeyMsg(msg tea.KeyMsg) (BrowseModel, tea.Cmd) {
	_ = "STUB: not implemented"
	// Always allow 'q' to close the modal, even during loading
	return *new(BrowseModel), *new(tea.Cmd)
}

// During loading, also allow 'esc' to close (abort)

// Don't handle other keys while loading

// Clear error on any keypress

// handleNamespacesViewKey handles keys in namespaces view
func (m *BrowseModel) handleNamespacesViewKey(msg tea.KeyMsg) (BrowseModel, tea.Cmd) {
	_ = "STUB: not implemented"
	return *new(BrowseModel), *new(tea.Cmd)
}

// Switch to contexts view

// Navigate to services view

// handleContextsViewKey handles keys in contexts view
func (m *BrowseModel) handleContextsViewKey(msg tea.KeyMsg) (BrowseModel, tea.Cmd) {
	_ = "STUB: not implemented"
	return *new(BrowseModel), *new(tea.Cmd)
}

// Go back to namespaces view

// Select new context and reload namespaces

// handleServicesViewKey handles keys in services view
func (m *BrowseModel) handleServicesViewKey(msg tea.KeyMsg) (BrowseModel, tea.Cmd) {
	_ = "STUB: not implemented"
	return *new(BrowseModel), *new(tea.Cmd)
}

// Go back to namespaces view

// +1 for "Forward All" option at index 0

// Forward All + services

// "Forward All" selected

// Individual service selected

// Already forwarded, show message

// loadContexts loads available Kubernetes contexts
func (m *BrowseModel) loadContexts() tea.Cmd { _ = "STUB: not implemented"; return *new(tea.Cmd) }

// loadNamespaces loads namespaces for the current context
func (m *BrowseModel) loadNamespaces() tea.Cmd { _ = "STUB: not implemented"; return *new(tea.Cmd) }

// loadServices loads services in a namespace
func (m *BrowseModel) loadServices(namespace string) tea.Cmd {
	_ = "STUB: not implemented"
	return *new(tea.Cmd)
}

// forwardService forwards a single service
func (m *BrowseModel) forwardService(svc types.K8sService) tea.Cmd {
	_ = "STUB: not implemented"
	return *new(tea.Cmd)
}

// forwardNamespace forwards all services in a namespace
func (m *BrowseModel) forwardNamespace(namespace string) tea.Cmd {
	_ = "STUB: not implemented"
	return *new(tea.Cmd)
}

// findCurrentContextIndex returns the index of the current context in the contexts list
func (m *BrowseModel) findCurrentContextIndex() int { _ = "STUB: not implemented"; return 0 }

// adjustScrollOffset adjusts scroll offset to keep selection visible
func (m *BrowseModel) adjustScrollOffset() { _ = "STUB: not implemented"; return }

// Scroll down if needed

// Scroll up if needed

// getVisibleItemCount returns how many items can be visible in the list area
func (m *BrowseModel) getVisibleItemCount() int {
	_ = "STUB: not implemented"
	// Modal height minus title, subtitle, footer, borders, padding
	return 0
}

// View renders the browse modal
func (m *BrowseModel) View() string { _ = "STUB: not implemented"; return "" }

// Title based on current view

// Loading state

// Error state

// List content based on view

// renderNamespaceList renders the list of namespaces
func (m *BrowseModel) renderNamespaceList() string { _ = "STUB: not implemented"; return "" }

// renderContextList renders the list of contexts
func (m *BrowseModel) renderContextList() string { _ = "STUB: not implemented"; return "" }

// renderServiceList renders the list of services with "Forward All" at top
func (m *BrowseModel) renderServiceList() string { _ = "STUB: not implemented"; return "" }

// "Forward All" option at index 0

// Service list starting at index 1
// Account for Forward All and separator

// Adjust for services only (offset by 1 for Forward All)

// selectedIndex 1 = services[0], selectedIndex 2 = services[1], etc.

// Format: name (type) [ports]

// renderListItem renders a single list item
func (m *BrowseModel) renderListItem(index int, text string, forwarded bool) string {
	_ = "STUB: not implemented"
	return ""
}

// formatPorts formats port information for display
func (m *BrowseModel) formatPorts(ports []types.K8sServicePort) string {
	_ = "STUB: not implemented"
	return ""
}

// renderFooter renders the footer with keybindings
func (m *BrowseModel) renderFooter() string { _ = "STUB: not implemented"; return "" }

// wrapInModal wraps content in modal styling
func (m *BrowseModel) wrapInModal(content string) string { _ = "STUB: not implemented"; return "" }

// wrapInModalWithFooter wraps content in modal styling with footer at bottom
func (m *BrowseModel) wrapInModalWithFooter(content, footer string) string {
	_ = "STUB: not implemented"
	// Calculate modal dimensions
	return ""
}

// Inner height (modal height minus border=2 and vertical padding=2)

// Use lipgloss.Place to position footer at very bottom of inner area
// First, place content at top

// inner width (minus border + horizontal padding)
// leave 2 lines: 1 blank + 1 footer

// Join with footer (blank line above for balanced spacing)

// Apply modal style WITHOUT setting Height - let content determine it
// The outer lipgloss.Place will handle centering

// Center the modal in the terminal

// GetCurrentContext returns the currently selected context
func (m *BrowseModel) GetCurrentContext() string { _ = "STUB: not implemented"; return "" }
