package fwdapi

import (
	"net"

	"github.com/txn2/kubefwd/pkg/fwdport"
	"github.com/txn2/txeh"
)

// SetupAPINetwork configures the loopback IP alias and hosts entry for the API
func SetupAPINetwork(hostFile *fwdport.HostFileWithLock) error {
	_ = "STUB: not implemented"
	return nil
}

// Add IP alias to loopback interface

// Add hosts entry for kubefwd.internal

// CleanupAPINetwork removes the API network configuration
func CleanupAPINetwork(hostFile *txeh.Hosts) error {
	_ = "STUB: not implemented"
	// Remove hosts entry
	return nil
}

// Remove IP alias from loopback interface

// addLoopbackAlias adds an IP alias to the loopback interface
func addLoopbackAlias(ip net.IP) error { _ = "STUB: not implemented"; return nil }

// macOS: ifconfig lo0 alias <ip> up

// Linux: ip addr add <ip>/32 dev lo

// Ignore "RTNETLINK answers: File exists" - IP already added

// Windows: netsh interface ip add address "Loopback" <ip> 255.255.255.255

// removeLoopbackAlias removes an IP alias from the loopback interface
func removeLoopbackAlias(ip net.IP) error { _ = "STUB: not implemented"; return nil }

// macOS: ifconfig lo0 -alias <ip>

// Linux: ip addr del <ip>/32 dev lo

// Ignore "RTNETLINK answers: Cannot assign requested address" - IP not found

// Windows: netsh interface ip delete address "Loopback" <ip>
