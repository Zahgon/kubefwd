package fwdmcp

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// registerResources registers all MCP resources
func (s *Server) registerResources() {
	_ = "STUB: not implemented"
	// kubefwd://services - Current service state
	return
}

// kubefwd://forwards - All port forwards

// kubefwd://metrics - Current metrics

// kubefwd://summary - Summary statistics

// kubefwd://errors - Current errors

// === Quick access resources ===

// kubefwd://status - Quick health status

// kubefwd://http-traffic - Recent HTTP traffic

// kubefwd://contexts - Kubernetes contexts

// Resource handlers

func (s *Server) handleServicesResource(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *Server) handleForwardsResource(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *Server) handleMetricsResource(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *Server) handleSummaryResource(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Determine health status

func (s *Server) handleErrorsResource(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// === Quick access resource handlers ===

func (s *Server) handleStatusResource(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Fallback to state-based status if analysis provider not available

func (s *Server) handleHTTPTrafficResource(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Collect HTTP traffic from all services

// Limit to last 100 entries

func (s *Server) handleContextsResource(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
