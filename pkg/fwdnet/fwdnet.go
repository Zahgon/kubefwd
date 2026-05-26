package fwdnet

import (
	"net"

	"github.com/txn2/kubefwd/pkg/fwdip"
)

// ReadyInterface prepares a local IP address on
// the loopback interface.
func ReadyInterface(opts fwdip.ForwardIPOpts) (net.IP, error) {
	_ = "STUB: not implemented"
	return *new(net.IP), nil
}

// RemoveInterfaceAlias can remove the Interface alias after port forwarding.
// if -alias command get err, just print the error and continue.
func RemoveInterfaceAlias(ip net.IP) { _ = "STUB: not implemented"; return }

// ReadyInterface implements InterfaceManager for the default production implementation.
func (d *defaultInterfaceManager) ReadyInterface(opts fwdip.ForwardIPOpts) (net.IP, error) {
	_ = "STUB: not implemented"
	return *new(net.IP), nil
}

// lo means we are probably on linux and not mac

// if no error then check to see if the ip:port are in use

// check the addresses already assigned to the interface

// found a match

// found ip, now check for unused port

// ip is not in the list of addrs for networkInterface

// RemoveInterfaceAlias implements InterfaceManager for the default production implementation.
func (d *defaultInterfaceManager) RemoveInterfaceAlias(ip net.IP) {
	_ = "STUB: not implemented"
	return
}

// Log at debug level - alias removal errors are expected during cleanup
// when the alias was never created or already removed
