package fwdnet

import (
	"net"
	"sync"

	"github.com/txn2/kubefwd/pkg/fwdip"
)

// MockInterfaceManager is a test double for InterfaceManager.
// It tracks all calls and allows configuring return values.
type MockInterfaceManager struct {
	mu sync.Mutex

	// ReadyInterfaceCalls tracks all calls to ReadyInterface
	ReadyInterfaceCalls []fwdip.ForwardIPOpts

	// RemoveInterfaceAliasCalls tracks all calls to RemoveInterfaceAlias
	RemoveInterfaceAliasCalls []net.IP

	// AllocatedIPs maps service keys (name.namespace) to allocated IPs
	// for consistent allocation across multiple calls
	AllocatedIPs map[string]net.IP

	// ReadyInterfaceErr is the error to return from ReadyInterface
	// Set this to simulate errors
	ReadyInterfaceErr error

	// ipCounter tracks the next IP octet to allocate
	ipCounter int
}

// NewMockInterfaceManager creates a new mock starting at 127.1.27.1
func NewMockInterfaceManager() *MockInterfaceManager { _ = "STUB: not implemented"; return nil }

// ReadyInterface implements InterfaceManager.
// It allocates unique IPs per service and tracks all calls.
func (m *MockInterfaceManager) ReadyInterface(opts fwdip.ForwardIPOpts) (net.IP, error) {
	_ = "STUB: not implemented"
	return *new(net.IP), nil
}

// Return consistent IP for same service

// Allocate new IP

// RemoveInterfaceAlias implements InterfaceManager.
// It tracks all calls without performing any system operations.
func (m *MockInterfaceManager) RemoveInterfaceAlias(ip net.IP) { _ = "STUB: not implemented"; return }

// GetReadyInterfaceCallCount returns the number of ReadyInterface calls
func (m *MockInterfaceManager) GetReadyInterfaceCallCount() int {
	_ = "STUB: not implemented"
	return 0
}

// GetRemoveAliasCallCount returns the number of RemoveInterfaceAlias calls
func (m *MockInterfaceManager) GetRemoveAliasCallCount() int { _ = "STUB: not implemented"; return 0 }

// Reset clears all recorded calls and allocated IPs
func (m *MockInterfaceManager) Reset() { _ = "STUB: not implemented"; return }
