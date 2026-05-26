package fwdtui

import (
	"sync"
	"time"

	"github.com/txn2/kubefwd/pkg/fwdtui/events"
)

// EventCollector captures events for test assertions.
// It is thread-safe and can be used to verify event emission in tests.
type EventCollector struct {
	mu     sync.Mutex
	events []events.Event
}

// NewEventCollector creates a new event collector
func NewEventCollector() *EventCollector { _ = "STUB: not implemented"; return nil }

// Collect adds an event to the collector (implements events.Handler)
func (c *EventCollector) Collect(e events.Event) { _ = "STUB: not implemented"; return }

// Events returns a copy of all collected events
func (c *EventCollector) Events() []events.Event { _ = "STUB: not implemented"; return nil }

// EventsOfType returns all events of a specific type
func (c *EventCollector) EventsOfType(t events.EventType) []events.Event {
	_ = "STUB: not implemented"
	return nil
}

// Count returns the total number of collected events
func (c *EventCollector) Count() int { _ = "STUB: not implemented"; return 0 }

// CountOfType returns the count of events of a specific type
func (c *EventCollector) CountOfType(t events.EventType) int { _ = "STUB: not implemented"; return 0 }

// Clear removes all collected events
func (c *EventCollector) Clear() { _ = "STUB: not implemented"; return }

// WaitForEvents waits until at least n events are collected or timeout
func (c *EventCollector) WaitForEvents(n int, timeout time.Duration) bool {
	_ = "STUB: not implemented"
	return false
}

// WaitForEventType waits until at least n events of type t are collected or timeout
func (c *EventCollector) WaitForEventType(t events.EventType, n int, timeout time.Duration) bool {
	_ = "STUB: not implemented"
	return false
}

// EnableTestMode initializes the TUI system in test mode with event collection.
// It sets up a minimal event bus and enables TUI mode so that Emit() calls work.
// Returns an EventCollector that captures all emitted events and a cleanup function.
func EnableTestMode() (*EventCollector, func()) { _ = "STUB: not implemented"; return nil, nil }

// Create a minimal event bus for testing

// Set up the global TUI state for testing

// Return cleanup function
