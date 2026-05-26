package fwdmcp

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// registerPrompts registers all MCP prompt templates
func (s *Server) registerPrompts() {
	_ = "STUB: not implemented"
	// === Developer-focused prompts (primary use cases) ===
	return
}

// setup_local_dev - Help set up local development environment

// connection_guide - How to connect to a service

// forward_namespace - Forward all services in a namespace

// === Utility prompts ===

// explain_status - Non-technical status explanation

// troubleshoot - Systematic debugging guide

// fix_errors - Step-by-step error resolution

// monitor - Monitoring and observability guide

// === Debugging and quick access prompts ===

// debug_service - Systematic debugging for a specific service

// quick_connect - Fastest path to connect to a service

// analyze_issues - AI-guided comprehensive issue resolution

// Prompt handlers

// === Developer-focused prompt handlers ===

func (s *Server) handleSetupLocalDevPrompt(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *Server) handleConnectionGuidePrompt(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *Server) handleForwardNamespacePrompt(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// === Utility prompt handlers ===

func (s *Server) handleTroubleshootPrompt(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *Server) handleExplainStatusPrompt(_ context.Context, _ *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *Server) handleFixErrorsPrompt(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *Server) handleMonitorPrompt(_ context.Context, _ *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// === Debugging and quick access prompt handlers ===

func (s *Server) handleDebugServicePrompt(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *Server) handleQuickConnectPrompt(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *Server) handleAnalyzeIssuesPrompt(_ context.Context, _ *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
