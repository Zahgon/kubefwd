package fwdmcp

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/txn2/kubefwd/pkg/fwdapi/types"
	"github.com/txn2/kubefwd/pkg/fwdtui/state"
)

// Tool input types

type ListServicesInput struct {
	Namespace       string `json:"namespace,omitempty" jsonschema:"Filter by namespace"`
	Status          string `json:"status,omitempty" jsonschema:"Filter by status: active, error, partial, pending, or all"`
	IncludeForwards bool   `json:"include_forwards,omitempty" jsonschema:"Include detailed port forward information"`
}

type GetServiceInput struct {
	Key string `json:"key" jsonschema:"Service key in format 'servicename.namespace.context'"`
}

type ReconnectServiceInput struct {
	Key string `json:"key" jsonschema:"Service key to reconnect"`
}

type SyncServiceInput struct {
	Key   string `json:"key" jsonschema:"Service key to sync"`
	Force bool   `json:"force,omitempty" jsonschema:"Force sync even if debounce timer hasn't expired"`
}

type GetMetricsInput struct {
	Scope      string `json:"scope,omitempty" jsonschema:"Level of detail: summary, by_service, or service_detail"`
	ServiceKey string `json:"service_key,omitempty" jsonschema:"Service key for service_detail scope"`
}

type GetLogsInput struct {
	Count  int    `json:"count,omitempty" jsonschema:"Number of log entries to return (default: 50, max: 500)"`
	Level  string `json:"level,omitempty" jsonschema:"Filter by log level: debug, info, warn, error, or all"`
	Search string `json:"search,omitempty" jsonschema:"Search term to filter log messages"`
}

// === Developer-focused tool input types ===

type AddNamespaceInput struct {
	Namespace string `json:"namespace" jsonschema:"The Kubernetes namespace to forward"`
	Context   string `json:"context,omitempty" jsonschema:"Kubernetes context (default: current context)"`
	Selector  string `json:"selector,omitempty" jsonschema:"Label selector to filter services (e.g., 'app=myapp')"`
}

type RemoveNamespaceInput struct {
	Namespace string `json:"namespace" jsonschema:"The namespace to stop forwarding"`
	Context   string `json:"context,omitempty" jsonschema:"Kubernetes context (default: current context)"`
}

type AddServiceInput struct {
	Namespace   string   `json:"namespace" jsonschema:"The Kubernetes namespace"`
	ServiceName string   `json:"service_name" jsonschema:"Name of the service to forward"`
	Context     string   `json:"context,omitempty" jsonschema:"Kubernetes context (default: current context)"`
	Ports       []string `json:"ports,omitempty" jsonschema:"Specific ports to forward (optional)"`
}

type RemoveServiceInput struct {
	Key string `json:"key" jsonschema:"Service key (servicename.namespace.context) or just servicename if unambiguous"`
}

type GetConnectionInfoInput struct {
	ServiceName string `json:"service_name" jsonschema:"Service name to get connection info for"`
	Namespace   string `json:"namespace,omitempty" jsonschema:"Namespace (optional if service name is unambiguous)"`
	Context     string `json:"context,omitempty" jsonschema:"Kubernetes context (default: current context)"`
	Port        int    `json:"port,omitempty" jsonschema:"Specific port to get info for (optional)"`
}

type ListK8sNamespacesInput struct {
	Context string `json:"context,omitempty" jsonschema:"Kubernetes context (default: current context)"`
}

type ListK8sServicesInput struct {
	Namespace string `json:"namespace" jsonschema:"Kubernetes namespace to list services from"`
	Context   string `json:"context,omitempty" jsonschema:"Kubernetes context (default: current context)"`
}

type FindServicesInput struct {
	Query     string `json:"query,omitempty" jsonschema:"Search query to match service names"`
	Port      int    `json:"port,omitempty" jsonschema:"Filter by port number"`
	Namespace string `json:"namespace,omitempty" jsonschema:"Filter by namespace"`
}

// === HTTP traffic and history tool input types ===

type GetHTTPTrafficInput struct {
	ServiceKey string `json:"service_key,omitempty" jsonschema:"Service key to get HTTP traffic for (optional)"`
	ForwardKey string `json:"forward_key,omitempty" jsonschema:"Forward key to get HTTP traffic for (optional)"`
	Count      int    `json:"count,omitempty" jsonschema:"Number of log entries to return (default: 50, max: 500)"`
}

type GetHistoryInput struct {
	Type       string `json:"type" jsonschema:"Type of history: events, errors, or reconnections"`
	ServiceKey string `json:"service_key,omitempty" jsonschema:"Filter by service key (optional)"`
	EventType  string `json:"event_type,omitempty" jsonschema:"Filter events by type (e.g., ForwardError, ServiceAdded)"`
	Count      int    `json:"count,omitempty" jsonschema:"Number of entries to return (default varies by type)"`
}

type GetPodLogsInput struct {
	Namespace  string `json:"namespace" jsonschema:"The Kubernetes namespace"`
	PodName    string `json:"pod_name" jsonschema:"Name of the pod to get logs from"`
	Context    string `json:"context,omitempty" jsonschema:"Kubernetes context (default: current context)"`
	Container  string `json:"container,omitempty" jsonschema:"Container name (default: first container)"`
	TailLines  int    `json:"tail_lines,omitempty" jsonschema:"Number of lines from end (default: 100, max: 1000)"`
	SinceTime  string `json:"since_time,omitempty" jsonschema:"RFC3339 timestamp to start from (e.g., 2024-01-15T10:30:00Z)"`
	Previous   bool   `json:"previous,omitempty" jsonschema:"Get logs from previous container instance"`
	Timestamps bool   `json:"timestamps,omitempty" jsonschema:"Include timestamps in log output"`
}

type ListPodsInput struct {
	Namespace     string `json:"namespace" jsonschema:"The Kubernetes namespace"`
	Context       string `json:"context,omitempty" jsonschema:"Kubernetes context (default: current context)"`
	LabelSelector string `json:"label_selector,omitempty" jsonschema:"Label selector (e.g., 'app=nginx,version=v1')"`
	ServiceName   string `json:"service_name,omitempty" jsonschema:"Filter to pods backing this service"`
}

type GetPodInput struct {
	Namespace string `json:"namespace" jsonschema:"The Kubernetes namespace"`
	PodName   string `json:"pod_name" jsonschema:"Name of the pod"`
	Context   string `json:"context,omitempty" jsonschema:"Kubernetes context (default: current context)"`
}

type GetEventsInput struct {
	Namespace    string `json:"namespace" jsonschema:"The Kubernetes namespace"`
	Context      string `json:"context,omitempty" jsonschema:"Kubernetes context (default: current context)"`
	ResourceKind string `json:"resource_kind,omitempty" jsonschema:"Filter by resource kind (Pod, Service, Deployment, etc.)"`
	ResourceName string `json:"resource_name,omitempty" jsonschema:"Filter by resource name"`
	Limit        int    `json:"limit,omitempty" jsonschema:"Max events to return (default: 50)"`
}

type GetEndpointsInput struct {
	Namespace   string `json:"namespace" jsonschema:"The Kubernetes namespace"`
	ServiceName string `json:"service_name" jsonschema:"Name of the service"`
	Context     string `json:"context,omitempty" jsonschema:"Kubernetes context (default: current context)"`
}

// registerTools registers all MCP tools
func (s *Server) registerTools() {
	_ = "STUB: not implemented"
	// === Developer-focused tools (primary use cases) ===
	return
}

// add_namespace - Forward all services in a namespace

// remove_namespace - Stop all forwards in a namespace

// add_service - Forward a single service

// remove_service - Stop forwarding a service

// get_connection_info - Get connection details

// list_k8s_namespaces - Discover namespaces

// list_k8s_services - Discover services

// get_pod_logs - Get logs from a pod

// list_pods - List pods in a namespace

// get_pod - Get detailed pod info

// get_events - Get Kubernetes events

// get_endpoints - Get service endpoints

// find_services - Search forwards

// list_hostnames - View /etc/hosts entries

// === Service inspection and management tools ===

// list_services - List forwarded services

// get_service - Get service details

// reconnect_service - Force reconnection

// reconnect_all_errors - Batch reconnect

// sync_service - Re-sync pods

// get_health - Get health status

// get_metrics - Get traffic metrics

// diagnose_errors - Analyze errors

// get_logs - Access logs

// === AI-optimized analysis tools ===

// get_analysis - Full analysis with recommendations

// get_quick_status - Fast health check

// get_http_traffic - View HTTP requests

// list_contexts - List clusters

// get_history - Access history

// Tool handlers

// calculateMCPServiceStatus determines the status string for a service based on active/error counts
func calculateMCPServiceStatus(activeCount, errorCount int) string {
	_ = "STUB: not implemented"
	return ""
}

func (s *Server) handleListServices(_ context.Context, _ *mcp.CallToolRequest, input ListServicesInput) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

// Apply filters

// Apply namespace filter

// Apply status filter

// Return nil CallToolResult to let SDK auto-populate Content with JSON
// This ensures clients receive the full structured data, not just a summary

func (s *Server) handleGetService(_ context.Context, _ *mcp.CallToolRequest, input GetServiceInput) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

// Calculate status

// Return nil to let SDK auto-populate Content with full JSON data

func (s *Server) handleDiagnoseErrors(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

// Analyze error type and provide suggestion

// Determine overall health

// Build recent logs

// Return nil to let SDK auto-populate Content with full JSON data

func (s *Server) handleReconnectService(_ context.Context, _ *mcp.CallToolRequest, input ReconnectServiceInput) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

// Return nil to let SDK auto-populate Content with full JSON data

func (s *Server) handleReconnectAllErrors(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

// Return nil to let SDK auto-populate Content with full JSON data

func buildServiceKey(serviceName, namespace, ctx string) string {
	_ = "STUB: not implemented"
	return ""
}

func (s *Server) handleGetMetrics(_ context.Context, _ *mcp.CallToolRequest, input GetMetricsInput) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

// Add per-service breakdown if requested

// Return nil to let SDK auto-populate Content with full JSON data

func (s *Server) handleGetLogs(_ context.Context, _ *mcp.CallToolRequest, input GetLogsInput) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

// Apply filters

// Apply level filter

// Apply search filter

// Return nil to let SDK auto-populate Content with full JSON data

func (s *Server) handleGetHealth(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

// Determine health status

// Return nil to let SDK auto-populate Content with full JSON data

func (s *Server) handleSyncService(_ context.Context, _ *mcp.CallToolRequest, input SyncServiceInput) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

// Return nil to let SDK auto-populate Content with full JSON data

// === Developer-focused tool handlers ===

func (s *Server) handleAddNamespace(_ context.Context, _ *mcp.CallToolRequest, input AddNamespaceInput) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

// Validate input

// Query the K8s API directly for the service count.
// This is immediate - no need to wait for the informer.

// Return nil to let SDK auto-populate Content with full JSON data

func (s *Server) handleRemoveNamespace(_ context.Context, _ *mcp.CallToolRequest, input RemoveNamespaceInput) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

// Return nil to let SDK auto-populate Content with full JSON data

func (s *Server) handleAddService(_ context.Context, _ *mcp.CallToolRequest, input AddServiceInput) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

// Validate required inputs

// Return nil to let SDK auto-populate Content with full JSON data

func (s *Server) handleRemoveService(_ context.Context, _ *mcp.CallToolRequest, input RemoveServiceInput) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

// Return nil to let SDK auto-populate Content with full JSON data

func buildConnectionKey(serviceName, namespace, k8sContext string) string {
	_ = "STUB: not implemented"
	return ""
}

// buildConnectionInfoFromService creates a connection info map from service state
func buildConnectionInfoFromService(svc *state.ServiceSnapshot) map[string]interface{} {
	_ = "STUB: not implemented"
	return nil
}

// findServiceInState searches for a service in the state store
func findServiceInState(stateReader types.StateReader, serviceName, namespace, ctx string) (*state.ServiceSnapshot, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// searchServicesByName finds services matching the name and filters to exact matches
func searchServicesByName(connInfo types.ConnectionInfoProvider, serviceName string, port int) ([]types.ConnectionInfoResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *Server) handleGetConnectionInfo(_ context.Context, _ *mcp.CallToolRequest, input GetConnectionInfoInput) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

func (s *Server) handleListK8sNamespaces(_ context.Context, _ *mcp.CallToolRequest, input ListK8sNamespacesInput) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

// Count forwarded

// Return nil to let SDK auto-populate Content with full JSON data

func (s *Server) handleListK8sServices(_ context.Context, _ *mcp.CallToolRequest, input ListK8sServicesInput) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

// Count forwarded

// Return nil to let SDK auto-populate Content with full JSON data

func (s *Server) handleGetPodLogs(_ context.Context, _ *mcp.CallToolRequest, input GetPodLogsInput) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

// Return nil to let SDK auto-populate Content with full JSON data

func (s *Server) handleListPods(_ context.Context, _ *mcp.CallToolRequest, input ListPodsInput) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

func (s *Server) handleGetPod(_ context.Context, _ *mcp.CallToolRequest, input GetPodInput) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

func (s *Server) handleGetEvents(_ context.Context, _ *mcp.CallToolRequest, input GetEventsInput) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

func (s *Server) handleGetEndpoints(_ context.Context, _ *mcp.CallToolRequest, input GetEndpointsInput) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

func (s *Server) handleFindServices(_ context.Context, _ *mcp.CallToolRequest, input FindServicesInput) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

// Apply filters

// Build connection info

// Return nil to let SDK auto-populate Content with full JSON data

func (s *Server) handleListHostnames(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

// Collect all hostnames from forwards

// Return nil to let SDK auto-populate Content with full JSON data

// unique returns a slice with duplicate strings removed
func unique(s []string) []string { _ = "STUB: not implemented"; return nil }

// === AI-optimized analysis tool handlers ===

func (s *Server) handleGetAnalysis(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

// Return nil to let SDK auto-populate Content with full JSON data

func (s *Server) handleGetQuickStatus(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

// Return nil to let SDK auto-populate Content with full JSON data

func (s *Server) handleGetHTTPTraffic(_ context.Context, _ *mcp.CallToolRequest, input GetHTTPTrafficInput) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

// Get traffic for a specific forward

// Return nil to let SDK auto-populate Content with full JSON data

// Get traffic for a service (all forwards)

// Return nil to let SDK auto-populate Content with full JSON data

func (s *Server) handleListContexts(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

// Return nil to let SDK auto-populate Content with full JSON data

func (s *Server) handleGetHistory(_ context.Context, _ *mcp.CallToolRequest, input GetHistoryInput) (*mcp.CallToolResult, any, error) {
	_ = "STUB: not implemented"
	return nil, *new(any), nil
}

// Return nil to let SDK auto-populate Content with full JSON data

// Return nil to let SDK auto-populate Content with full JSON data

// Return nil to let SDK auto-populate Content with full JSON data
