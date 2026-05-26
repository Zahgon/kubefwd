package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/txn2/kubefwd/pkg/fwdapi/types"
)

// ServicesCRUDHandler handles service add/remove operations
type ServicesCRUDHandler struct {
	serviceCRUD types.ServiceCRUD
}

// NewServicesCRUDHandler creates a new services CRUD handler
func NewServicesCRUDHandler(serviceCRUD types.ServiceCRUD) *ServicesCRUDHandler {
	_ = "STUB: not implemented"
	return nil
}

// Add forwards a specific service
// POST /v1/services
func (h *ServicesCRUDHandler) Add(c *gin.Context) { _ = "STUB: not implemented"; return }

// Remove stops forwarding a service
// DELETE /v1/services/:key
func (h *ServicesCRUDHandler) Remove(c *gin.Context) { _ = "STUB: not implemented"; return }
