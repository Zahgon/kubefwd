package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/txn2/kubefwd/pkg/fwdapi/types"
)

// KubernetesHandler handles Kubernetes resource discovery
type KubernetesHandler struct {
	discovery types.KubernetesDiscovery
}

// NewKubernetesHandler creates a new kubernetes discovery handler
func NewKubernetesHandler(discovery types.KubernetesDiscovery) *KubernetesHandler {
	_ = "STUB: not implemented"
	return nil
}

// ListNamespaces returns available namespaces in the cluster
// GET /v1/kubernetes/namespaces
func (h *KubernetesHandler) ListNamespaces(c *gin.Context) { _ = "STUB: not implemented"; return }

// Get context from query param (empty means current context)

// ListServices returns available services in a namespace
// GET /v1/kubernetes/services
func (h *KubernetesHandler) ListServices(c *gin.Context) { _ = "STUB: not implemented"; return }

// GetService returns details for a specific service
// GET /v1/kubernetes/services/:namespace/:name
func (h *KubernetesHandler) GetService(c *gin.Context) { _ = "STUB: not implemented"; return }

// ListContexts returns available Kubernetes contexts
// GET /v1/kubernetes/contexts
func (h *KubernetesHandler) ListContexts(c *gin.Context) { _ = "STUB: not implemented"; return }

// GetPodLogs returns logs from a pod
// GET /v1/kubernetes/pods/:namespace/:podName/logs
func (h *KubernetesHandler) GetPodLogs(c *gin.Context) { _ = "STUB: not implemented"; return }

// ListPods returns pods in a namespace
// GET /v1/kubernetes/pods/:namespace
func (h *KubernetesHandler) ListPods(c *gin.Context) { _ = "STUB: not implemented"; return }

// GetPod returns details for a specific pod
// GET /v1/kubernetes/pods/:namespace/:podName
func (h *KubernetesHandler) GetPod(c *gin.Context) { _ = "STUB: not implemented"; return }

// GetEvents returns Kubernetes events for a namespace
// GET /v1/kubernetes/events/:namespace
func (h *KubernetesHandler) GetEvents(c *gin.Context) { _ = "STUB: not implemented"; return }

// GetEndpoints returns endpoints for a service
// GET /v1/kubernetes/endpoints/:namespace/:serviceName
func (h *KubernetesHandler) GetEndpoints(c *gin.Context) { _ = "STUB: not implemented"; return }
