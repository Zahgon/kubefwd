package fwdsvcregistry

import (
	"sync"

	"github.com/txn2/kubefwd/pkg/fwdservice"
	_ "k8s.io/client-go/plugin/pkg/client/auth"
)

// ServicesRegistry is a structure to hold all of the kubernetes
// services to do port-forwarding for.
type ServicesRegistry struct {
	mutex          *sync.Mutex
	services       map[string]*fwdservice.ServiceFWD
	shutDownSignal <-chan struct{}
	doneSignal     chan struct{} // indicates when all services were successfully shutdown
}

var svcRegistry *ServicesRegistry

func Init(shutDownSignal <-chan struct{}) { _ = "STUB: not implemented"; return }

func Done() <-chan struct{} { _ = "STUB: not implemented"; return nil }

// No registry initialized, return a dummy channel then and close it ourselves

// Get retrieves a service from the registry by its key (name.namespace.context)
func Get(key string) *fwdservice.ServiceFWD { _ = "STUB: not implemented"; return nil }

// GetAll returns a slice of all services in the registry
func GetAll() []*fwdservice.ServiceFWD { _ = "STUB: not implemented"; return nil }

// GetByNamespace returns all services for a given namespace and context
func GetByNamespace(namespace, context string) []*fwdservice.ServiceFWD {
	_ = "STUB: not implemented"
	return nil
}

// Add will add this service to the registry of services configured to do forwarding
// (if it wasn't already configured) and start the port-forwarding process.
func Add(serviceFwd *fwdservice.ServiceFWD) {
	_ = "STUB: not implemented"
	// If we are already shutting down, don't add a new service anymore.
	return
}

// Emit event for TUI

// Start port forwarding

// ShutDownAll will shutdown all active services and remove them from the registry
func ShutDownAll() {
	_ = "STUB: not implemented"
	// Get a snapshot of service names while holding the lock
	return
}

// Now remove them (RemoveByName handles its own locking)

// Stop all global pod informers

// RemoveByName will shutdown and remove the service, identified by svcName.svcNamespace,
// from the inventory of services, if it was currently being configured to do forwarding.
func RemoveByName(name string) { _ = "STUB: not implemented"; return }

// Pop the service from the registry

// Signal shutdown BEFORE stopping pods so goroutines know not to reconnect

// Emit event for TUI

// Synchronously stop the forwarding of all active pods in it
