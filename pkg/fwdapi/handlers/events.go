package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/txn2/kubefwd/pkg/fwdapi/types"
	"github.com/txn2/kubefwd/pkg/fwdtui/events"
)

// EventsHandler handles event streaming endpoints
type EventsHandler struct {
	streamer types.EventStreamer
}

// NewEventsHandler creates a new events handler
func NewEventsHandler(streamer types.EventStreamer) *EventsHandler {
	_ = "STUB: not implemented"
	return nil
}

// Stream provides Server-Sent Events for real-time event updates
func (h *EventsHandler) Stream(c *gin.Context) { _ = "STUB: not implemented"; return }

// Get optional event type filter

// Subscribe to events

// Check if channel is already closed (indicates no event bus available)

// If we received an event, we need to handle it - but this shouldn't happen
// since we haven't set up the stream yet

// Channel is open and ready, continue

// Set SSE headers

// Disable nginx buffering

// Send initial comment to flush headers and confirm connection

// Send keepalive every 30 seconds

// Skip malformed events

// mapEventToResponse converts an event to an API response
func mapEventToResponse(e events.Event) types.EventResponse {
	_ = "STUB: not implemented"
	return *new(types.EventResponse)
}

// parseEventType converts a string to an EventType
func parseEventType(s string) events.EventType {
	_ = "STUB: not implemented"
	return *new(events.EventType)
}

// Return PodStatusChanged as default for unknown types
