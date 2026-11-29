package audit

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// MemoryRecorder is an in-memory, append-only AuditRecorder. It is safe for
// concurrent use and intended for tests and local development.
type MemoryRecorder struct {
	mu     sync.Mutex
	events []Event
}

// NewMemoryRecorder returns an empty MemoryRecorder.
func NewMemoryRecorder() *MemoryRecorder {
	return &MemoryRecorder{}
}

// Record appends event to the log, stamping OccurredAt with the current UTC
// time. It returns ErrInvalidOutcome without recording anything if event's
// Outcome is neither OutcomeSuccess nor OutcomeDenied.
func (r *MemoryRecorder) Record(ctx context.Context, event Event) error {
	if event.Outcome != OutcomeSuccess && event.Outcome != OutcomeDenied {
		return fmt.Errorf("%w: %q", ErrInvalidOutcome, event.Outcome)
	}

	event.OccurredAt = time.Now().UTC()

	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, event)

	return nil
}

// Events returns a copy of all recorded events, oldest first.
func (r *MemoryRecorder) Events() []Event {
	r.mu.Lock()
	defer r.mu.Unlock()

	out := make([]Event, len(r.events))
	copy(out, r.events)

	return out
}

var _ AuditRecorder = (*MemoryRecorder)(nil)
