package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/txn2/kubefwd/pkg/fwdapi/types"
)

// DiagnosticsHandler handles diagnostic-related endpoints
type DiagnosticsHandler struct {
	diagnostics types.DiagnosticsProvider
}

// NewDiagnosticsHandler creates a new diagnostics handler
func NewDiagnosticsHandler(diagnostics types.DiagnosticsProvider) *DiagnosticsHandler {
	_ = "STUB: not implemented"
	return nil
}

// Summary returns system-wide diagnostics
// GET /v1/diagnostics
func (h *DiagnosticsHandler) Summary(c *gin.Context) { _ = "STUB: not implemented"; return }

// ServiceDiagnostic returns diagnostics for a specific service
// GET /v1/diagnostics/services/:key
func (h *DiagnosticsHandler) ServiceDiagnostic(c *gin.Context) { _ = "STUB: not implemented"; return }

// ForwardDiagnostic returns diagnostics for a specific forward
// GET /v1/diagnostics/forwards/:key
func (h *DiagnosticsHandler) ForwardDiagnostic(c *gin.Context) { _ = "STUB: not implemented"; return }

// Network returns network diagnostics
// GET /v1/diagnostics/network
func (h *DiagnosticsHandler) Network(c *gin.Context) { _ = "STUB: not implemented"; return }

// Errors returns recent errors
// GET /v1/diagnostics/errors?count=50
func (h *DiagnosticsHandler) Errors(c *gin.Context) { _ = "STUB: not implemented"; return }
