package fwdmcp

// MCPError represents a structured error response for MCP tools.
// Provides actionable information to help AI agents recover from errors.
type MCPError struct {
	// Code is a machine-readable error code
	Code string `json:"code"`

	// Message is a human-readable error description
	Message string `json:"message"`

	// Diagnosis explains the likely cause
	Diagnosis string `json:"diagnosis,omitempty"`

	// SuggestedActions lists recommended next steps with tool calls
	SuggestedActions []SuggestedAction `json:"suggested_actions,omitempty"`

	// RetryRecommended indicates if retrying might help
	RetryRecommended bool `json:"retry_recommended"`

	// Context provides additional error context
	Context map[string]interface{} `json:"context,omitempty"`
}

// SuggestedAction represents a recommended action to resolve an error
type SuggestedAction struct {
	// Action is the tool name to call
	Action string `json:"action"`

	// Params are the suggested parameters for the tool call
	Params map[string]interface{} `json:"params,omitempty"`

	// Hint provides human-readable guidance
	Hint string `json:"hint,omitempty"`
}

// Error implements the error interface
func (e *MCPError) Error() string { _ = "STUB: not implemented"; return "" }

// Error codes for common failure scenarios
const (
	ErrCodeConnectionRefused   = "connection_refused"
	ErrCodeTimeout             = "timeout"
	ErrCodePodNotFound         = "pod_not_found"
	ErrCodeServiceNotFound     = "service_not_found"
	ErrCodeNamespaceNotFound   = "namespace_not_found"
	ErrCodePermissionDenied    = "permission_denied"
	ErrCodeAPIUnavailable      = "api_unavailable"
	ErrCodeInvalidInput        = "invalid_input"
	ErrCodeProviderUnavailable = "provider_unavailable"
	ErrCodeNetworkError        = "network_error"
	ErrCodeAlreadyExists       = "already_exists"
	ErrCodeNotForwarding       = "not_forwarding"
	ErrCodeInternal            = "internal_error"
)

// NewConnectionRefusedError creates an error for connection refused scenarios
func NewConnectionRefusedError(serviceName, podName string) *MCPError {
	_ = "STUB: not implemented"
	return nil
}

// NewTimeoutError creates an error for timeout scenarios
func NewTimeoutError(operation, target string) *MCPError { _ = "STUB: not implemented"; return nil }

// NewPodNotFoundError creates an error for pod not found scenarios
func NewPodNotFoundError(serviceName string) *MCPError { _ = "STUB: not implemented"; return nil }

// NewServiceNotFoundError creates an error for service not found scenarios
func NewServiceNotFoundError(serviceKey string) *MCPError { _ = "STUB: not implemented"; return nil }

// NewNamespaceNotFoundError creates an error for namespace not found scenarios
func NewNamespaceNotFoundError(namespace, context string) *MCPError {
	_ = "STUB: not implemented"
	return nil
}

// NewProviderUnavailableError creates an error when a provider is not available
func NewProviderUnavailableError(providerName, requirement string) *MCPError {
	_ = "STUB: not implemented"
	return nil
}

// NewAPIUnavailableError creates an error when the REST API is not reachable
func NewAPIUnavailableError(apiURL string, cause error) *MCPError {
	_ = "STUB: not implemented"
	return nil
}

// NewInvalidInputError creates an error for invalid input
func NewInvalidInputError(field, value, requirement string) *MCPError {
	_ = "STUB: not implemented"
	return nil
}

// NewAlreadyExistsError creates an error for duplicate resources
func NewAlreadyExistsError(resourceType, key string) *MCPError {
	_ = "STUB: not implemented"
	return nil
}

// NewNotForwardingError creates an error when a service is not being forwarded
func NewNotForwardingError(serviceKey string) *MCPError { _ = "STUB: not implemented"; return nil }

// ClassifyError analyzes an error string and returns a structured MCPError
func ClassifyError(err error, context map[string]interface{}) *MCPError {
	_ = "STUB: not implemented"
	return nil
}

// Extract context values with defaults

// Classify based on error message patterns

// Generic error with context

// extractServiceName extracts the service name from a key like "myservice.namespace.context"
func extractServiceName(key string) string { _ = "STUB: not implemented"; return "" }
