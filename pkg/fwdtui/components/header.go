package components

import (
	tea "github.com/charmbracelet/bubbletea"
)

// HeaderModel displays the application header with title, version, and link
type HeaderModel struct {
	version        string
	width          int
	currentContext string
}

// NewHeaderModel creates a new header model
func NewHeaderModel(version string) HeaderModel {
	_ = "STUB: not implemented"
	return *new(HeaderModel)
}

// Init initializes the header model
func (m *HeaderModel) Init() tea.Cmd {
	_ = "STUB: not implemented"

	// Update handles messages for the header
	return *new(tea.Cmd)
}

func (m *HeaderModel) Update(msg tea.Msg) (HeaderModel, tea.Cmd) {
	_ = "STUB: not implemented"
	return *new(HeaderModel), *new(tea.Cmd)
}

// View renders the header
func (m *HeaderModel) View() string { _ = "STUB: not implemented"; return "" }

// Add browse hint and context on right side

// Calculate spacing to push context to right

// SetWidth updates the header width
func (m *HeaderModel) SetWidth(width int) {
	_ = "STUB: not implemented"

	// SetContext updates the displayed Kubernetes context
	return
}

func (m *HeaderModel) SetContext(ctx string) { _ = "STUB: not implemented"; return }

// GetContext returns the current context
func (m *HeaderModel) GetContext() string { _ = "STUB: not implemented"; return "" }
