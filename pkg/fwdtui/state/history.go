package state

import (
	"sync"
)

// ForwardHistory stores rate history samples for a single port forward
type ForwardHistory struct {
	RateIn  []float64
	RateOut []float64
	maxSize int
}

// RateHistory stores rate history for all port forwards
type RateHistory struct {
	mu       sync.RWMutex
	forwards map[string]*ForwardHistory
	maxSize  int
}

// NewRateHistory creates a new rate history store with specified max samples
func NewRateHistory(maxSize int) *RateHistory { _ = "STUB: not implemented"; return nil }

// Default to 60 seconds of history

// AddSample adds a rate sample for a forward
func (h *RateHistory) AddSample(forwardKey string, rateIn, rateOut float64) {
	_ = "STUB: not implemented"
	return
}

// Append new sample

// Trim if exceeding max size

// GetHistory returns the last 'count' rate samples for a forward
// Returns copies to prevent concurrent modification issues
func (h *RateHistory) GetHistory(forwardKey string, count int) (rateIn, rateOut []float64) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Calculate start index for requested count

// Create copies

// GetAllHistory returns the full history for a forward
func (h *RateHistory) GetAllHistory(forwardKey string) (rateIn, rateOut []float64) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Create copies

// Remove removes history for a forward
func (h *RateHistory) Remove(forwardKey string) { _ = "STUB: not implemented"; return }

// Clear removes all history
func (h *RateHistory) Clear() { _ = "STUB: not implemented"; return }

// Size returns the number of forwards being tracked
func (h *RateHistory) Size() int { _ = "STUB: not implemented"; return 0 }
