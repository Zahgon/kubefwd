package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/txn2/kubefwd/pkg/fwdapi/types"
	"github.com/txn2/kubefwd/pkg/fwdtui/state"
)

// ForwardsHandler handles port forward-related endpoints
type ForwardsHandler struct {
	state types.StateReader
}

// NewForwardsHandler creates a new forwards handler
func NewForwardsHandler(stateReader types.StateReader) *ForwardsHandler {
	_ = "STUB: not implemented"
	return nil
}

// List returns all port forwards
// Supports query parameters: limit, offset, status, namespace, context, search
func (h *ForwardsHandler) List(c *gin.Context) { _ = "STUB: not implemented"; return }

// Parse query parameters

// Ignore binding errors, use defaults

// Set defaults

// Apply filters

// Apply pagination

// forwardMatchesSearch checks if a forward matches the search term (case-insensitive)
func forwardMatchesSearch(fwd *state.ForwardSnapshot, search string) bool {
	_ = "STUB: not implemented"
	return false
}

// forwardMatchesFilters checks if a forward matches all filter criteria
func forwardMatchesFilters(fwd *state.ForwardSnapshot, params types.ListParams) bool {
	_ = "STUB: not implemented"
	return false
}

// filterForwards applies query parameter filters to forwards
func filterForwards(forwards []state.ForwardSnapshot, params types.ListParams) []state.ForwardSnapshot {
	_ = "STUB: not implemented"
	return nil
}

// Get returns a single forward by key
func (h *ForwardsHandler) Get(c *gin.Context) { _ = "STUB: not implemented"; return }
