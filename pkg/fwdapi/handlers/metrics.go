package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/txn2/kubefwd/pkg/fwdapi/types"
	"github.com/txn2/kubefwd/pkg/fwdmetrics"
)

// MetricsHandler handles metrics-related endpoints
type MetricsHandler struct {
	state      types.StateReader
	metrics    types.MetricsProvider
	getManager func() types.ManagerInfo
}

// NewMetricsHandler creates a new metrics handler
func NewMetricsHandler(state types.StateReader, metrics types.MetricsProvider, getManager func() types.ManagerInfo) *MetricsHandler {
	_ = "STUB: not implemented"
	return nil
}

// Summary returns overall metrics summary
func (h *MetricsHandler) Summary(c *gin.Context) { _ = "STUB: not implemented"; return }

// Get bandwidth from metrics provider (more accurate than state store)

// ByService returns metrics for all services
func (h *MetricsHandler) ByService(c *gin.Context) { _ = "STUB: not implemented"; return }

// ServiceDetail returns metrics for a single service
func (h *MetricsHandler) ServiceDetail(c *gin.Context) { _ = "STUB: not implemented"; return }

// ServiceHistory returns rate history for a service (for graphing)
func (h *MetricsHandler) ServiceHistory(c *gin.Context) { _ = "STUB: not implemented"; return }

// Collect history from all port forwards

// Limit to requested points

// mapPortForwardMetrics converts fwdmetrics port forward snapshots to API response
func mapPortForwardMetrics(pfs []fwdmetrics.PortForwardSnapshot) []types.PortForwardMetrics {
	_ = "STUB: not implemented"
	return nil
}
