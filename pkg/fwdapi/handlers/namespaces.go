package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/txn2/kubefwd/pkg/fwdapi/types"
)

// NamespacesHandler handles namespace CRUD operations
type NamespacesHandler struct {
	controller types.NamespaceController
}

// NewNamespacesHandler creates a new namespaces handler
func NewNamespacesHandler(controller types.NamespaceController) *NamespacesHandler {
	_ = "STUB: not implemented"
	return nil
}

// List returns all watched namespaces
// GET /v1/namespaces
func (h *NamespacesHandler) List(c *gin.Context) { _ = "STUB: not implemented"; return }

// Get returns details for a specific watched namespace
// GET /v1/namespaces/:key
func (h *NamespacesHandler) Get(c *gin.Context) { _ = "STUB: not implemented"; return }

// Parse key as namespace.context

// Add starts watching a namespace
// POST /v1/namespaces
func (h *NamespacesHandler) Add(c *gin.Context) { _ = "STUB: not implemented"; return }

// Use provided context (empty means current context will be used)

// Services will be discovered asynchronously

// Remove stops watching a namespace
// DELETE /v1/namespaces/:key
func (h *NamespacesHandler) Remove(c *gin.Context) { _ = "STUB: not implemented"; return }

// Parse key as namespace.context

// parseNamespaceKey parses "namespace.context" into namespace and context
func parseNamespaceKey(key string) (namespace, context string) {
	_ = "STUB: not implemented"
	// Find the first dot
	return "", ""
}
