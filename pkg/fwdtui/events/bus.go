package events

import (
	"sync"
)

// Handler is a function that handles events
type Handler func(Event)

// UnsubscribeFunc is returned by Subscribe and can be called to remove the handler
type UnsubscribeFunc func()

// handlerEntry wraps a handler with a unique ID for unsubscription
type handlerEntry struct {
	id      uint64
	handler Handler
}

// Bus is a thread-safe event bus for TUI updates
type Bus struct {
	mu        sync.RWMutex
	handlers  map[EventType][]handlerEntry
	allHandle []handlerEntry // handlers for all event types
	nextID    uint64         // monotonically increasing handler ID
	eventChan chan Event
	stopChan  chan struct{}
	wg        sync.WaitGroup
}

// NewBus creates a new event bus with the specified buffer size
func NewBus(bufferSize int) *Bus { _ = "STUB: not implemented"; return nil }

// Subscribe adds a handler for a specific event type and returns an unsubscribe function.
// Call the returned function to remove the handler and prevent memory leaks.
func (b *Bus) Subscribe(eventType EventType, handler Handler) UnsubscribeFunc {
	_ = "STUB: not implemented"
	return *new(UnsubscribeFunc)
}

// Remove by swapping with last element and truncating

// SubscribeAll adds a handler for all event types and returns an unsubscribe function.
// Call the returned function to remove the handler and prevent memory leaks.
func (b *Bus) SubscribeAll(handler Handler) UnsubscribeFunc {
	_ = "STUB: not implemented"
	return *new(UnsubscribeFunc)
}

// Remove by swapping with last element and truncating

// Publish sends an event to all subscribed handlers
// This is non-blocking - if the buffer is full, the event is dropped
func (b *Bus) Publish(event Event) { _ = "STUB: not implemented"; return }

// Buffer full, drop event to prevent blocking

// Start begins processing events in a background goroutine
func (b *Bus) Start() { _ = "STUB: not implemented"; return }

// Drain remaining events

// dispatch sends an event to all appropriate handlers
func (b *Bus) dispatch(event Event) { _ = "STUB: not implemented"; return }

// Call type-specific handlers

// Call handlers subscribed to all events

// safeCall invokes a handler with panic recovery to prevent one bad handler
// from crashing the entire event bus.
func (b *Bus) safeCall(handler Handler, event Event) { _ = "STUB: not implemented"; return }

// Stop stops the event bus and waits for pending events to be processed
func (b *Bus) Stop() { _ = "STUB: not implemented"; return }

// EventChan returns the event channel for direct access if needed
func (b *Bus) EventChan() <-chan Event { _ = "STUB: not implemented"; return nil }
