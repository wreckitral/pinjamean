// Package audit defines the append-only audit trail port used to record
// every access to, and state change of, audited entities.
package audit

import (
	"context"
	"errors"
	"time"
)

// Outcome is the result of an audited action.
type Outcome string

const (
	// OutcomeSuccess means the action was allowed and carried out.
	OutcomeSuccess Outcome = "success"
	// OutcomeDenied means the action was refused, e.g. by an authorization check.
	OutcomeDenied Outcome = "denied"
)

// ErrInvalidOutcome is returned when an Event's Outcome is neither
// OutcomeSuccess nor OutcomeDenied.
var ErrInvalidOutcome = errors.New("invalid audit outcome")

// Event is a single audit record of an access to, or state change of, an entity.
type Event struct {
	OccurredAt       time.Time
	ActorAccountUUID string
	ActorRole        string
	Action           string
	EntityType       string
	EntityUUID       string
	Outcome          Outcome
	Metadata         map[string]string
}

// AuditRecorder appends audit events. Implementations must be append-only:
// no method may update or delete a previously recorded event.
type AuditRecorder interface {
	// Record appends event to the audit log, stamping OccurredAt with the
	// current time in UTC regardless of any value already set on event.
	Record(ctx context.Context, event Event) error
}
