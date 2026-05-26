package handlers

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/txn2/kubefwd/pkg/fwdapi/types"
)

// HealthHandler handles health and info endpoints
type HealthHandler struct {
	version    string
	startTime  time.Time
	getManager func() types.ManagerInfo
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(version string, startTime time.Time, getManager func() types.ManagerInfo) *HealthHandler {
	_ = "STUB: not implemented"
	return nil
}

// Root provides API welcome/discovery
func (h *HealthHandler) Root(c *gin.Context) { _ = "STUB: not implemented"; return }

// Health returns health status
func (h *HealthHandler) Health(c *gin.Context) { _ = "STUB: not implemented"; return }

// Info returns detailed runtime information
func (h *HealthHandler) Info(c *gin.Context) { _ = "STUB: not implemented"; return }

// Get additional info from manager if available
