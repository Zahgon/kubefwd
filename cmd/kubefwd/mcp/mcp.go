// Package mcp provides the MCP (Model Context Protocol) subcommand for kubefwd.
// This command starts an MCP server that connects to a running kubefwd REST API,
// allowing AI assistants like Claude to interact with kubefwd without requiring sudo.
package mcp

import (
	"github.com/spf13/cobra"
)

var (
	apiURL  string
	verbose bool
)

// Version is set by the main package
var Version string

func init() {
	Cmd.Flags().StringVar(&apiURL, "api-url", "http://kubefwd.internal/api", "URL of the kubefwd REST API")
	Cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Verbose output")
}

// Cmd is the MCP subcommand
var Cmd = &cobra.Command{
	Use:   "mcp",
	Short: "Start MCP server (connects to kubefwd REST API)",
	Long: `Start an MCP (Model Context Protocol) server that connects to a running
kubefwd instance via its REST API.

Architecture:
  ┌─────────────┐    stdio     ┌─────────────┐    HTTP      ┌─────────────┐
  │  AI Client  │ ←──────────→ │ kubefwd mcp │ ←──────────→ │   kubefwd   │
  │ (Claude,etc)│   MCP proto  │  (bridge)   │ REST API     │ (with sudo) │
  └─────────────┘              └─────────────┘              └─────────────┘

Why two processes?
  - kubefwd needs sudo for /etc/hosts and network interfaces
  - MCP clients spawn MCP servers as child processes (no sudo possible)
  - So 'kubefwd mcp' runs without sudo and talks to kubefwd via REST API

This command does NOT require sudo and can be spawned by Claude Code, Cursor,
or other MCP-compatible AI assistants.

Prerequisites:
  1. Start kubefwd in a separate terminal (requires sudo):
     sudo -E kubefwd              # Idle mode with API auto-enabled
     sudo -E kubefwd -n default   # Forward namespace (API auto-enabled)

  2. Configure your MCP client (e.g., Claude Code):
     {
       "mcpServers": {
         "kubefwd": {
           "command": "kubefwd",
           "args": ["mcp"]
         }
       }
     }

The MCP server provides developer-focused tools for:
  - Adding/removing namespaces to forward dynamically
  - Adding/removing individual services to forward
  - Discovering available Kubernetes namespaces and services
  - Getting connection info (hostnames, IPs, ports, env vars)
  - Finding forwarded services by name or port
  - Listing and inspecting forwarded services
  - Viewing metrics and logs
  - Triggering reconnections and syncs
  - Diagnosing errors`,
	Example: `  # Start MCP server (connects to kubefwd API at http://kubefwd.internal/api)
  kubefwd mcp

  # Connect to a custom API URL
  kubefwd mcp --api-url http://localhost:8080/api

  # With verbose logging (logs go to stderr, not interfering with stdio MCP)
  kubefwd mcp --verbose`,
	Run: runMCP,
}

func runMCP(_ *cobra.Command, _ []string) {
	_ = "STUB: not implemented"
	// Configure logging to stderr (stdout is used for MCP stdio transport)
	return
}

// Initialize MCP server first so tools are registered for discovery
// (allows Smithery and other registries to introspect capabilities)

// Check API connection - if unavailable, tools will return helpful errors

// Only set up HTTP adapters if API is available
// If not available, providers stay nil and handlers return helpful instructions

// Create HTTP-based adapters

// Create CRUD HTTP adapters for developer-focused tools

// Create enhanced HTTP adapters for AI-optimized tools

// Set CRUD controllers for developer-focused tools

// Set enhanced providers for AI-optimized tools

// Run stdio server (blocks until client disconnects)

// verifyAPIConnection checks if the kubefwd API is reachable
func verifyAPIConnection(baseURL string) error { _ = "STUB: not implemented"; return nil }

// Try to hit the health endpoint
