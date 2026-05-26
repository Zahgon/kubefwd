package fwdapi

import (
	"github.com/gin-gonic/gin"
	"github.com/txn2/kubefwd/pkg/fwdapi/types"
)

// getManagerInfo returns a function that provides ManagerInfo interface
func getManagerInfo() types.ManagerInfo { _ = "STUB: not implemented"; return *new(types.ManagerInfo) }

// setupRouter creates and configures the Gin router with all routes
// URL structure:
//   - /           - Root (future web UI, currently redirects to /docs)
//   - /docs       - API documentation (Redoc)
//   - /api/...    - REST API endpoints
func (m *Manager) setupRouter() *gin.Engine {
	_ = "STUB: not implemented"

	// Global middleware
	return nil
}

// Root - placeholder for future web UI, redirects to docs for now

// Documentation endpoints

// API group

// Health endpoints

// API v1 routes

// Services endpoints

// Forwards endpoints

// Metrics endpoints

// Logs endpoints

// Events endpoint (SSE)

// Diagnostics endpoints

// HTTP Traffic endpoints

// AI-optimized analysis endpoints

// History endpoints

// Namespace CRUD endpoints

// Service CRUD endpoints (add/remove)

// Kubernetes discovery endpoints
