package dispatch

import (
	"sort"
)

// RetryBook tracks dispatch attempts so a failed delivery can be retried
// without re-dispatching devices that already have tasks.
type RetryBook struct {
	attempts map[string]int
	failed   map[string]bool
}

// NewRetryBook creates an empty retry book.
func NewRetryBook() *RetryBook {
	return &RetryBook{attempts: make(map[string]int), failed: make(map[string]bool)}
}

// MarkFailure records one failed delivery attempt.
func (b *RetryBook) MarkFailure(deviceID string) {
	b.attempts[deviceID]++
	b.failed[deviceID] = true
}

// MarkSuccess clears the failure state of one device.
func (b *RetryBook) MarkSuccess(deviceID string) {
	delete(b.failed, deviceID)
}

// NeedsRetry reports whether a device still has a failed delivery pending.
func (b *RetryBook) NeedsRetry(deviceID string) bool {
	return b.failed[deviceID]
}

// Attempts returns how many attempts one device had.
func (b *RetryBook) Attempts(deviceID string) int {
	return b.attempts[deviceID]
}

// Pending returns the failed devices sorted by id.
func (b *RetryBook) Pending() []string {
	ids := make([]string, 0)
	for id, failed := range b.failed {
		if failed {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids
}

// Clear removes every failure record.
func (b *RetryBook) Clear() {
	b.failed = make(map[string]bool)
}

// Size returns the number of tracked devices.
func (b *RetryBook) Size() int {
	return len(b.attempts)
}
