package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/wreckitral/pinjamean/internal/common/audit"
	"github.com/wreckitral/pinjamean/internal/loans/adapters/sqlcgen"
)

// PostgresAuditRecorder is a Postgres-backed audit.AuditRecorder. The
// audit_events table it writes to rejects UPDATE and DELETE at the database
// level (via a trigger), so the audit trail stays append-only even against
// direct SQL access.
type PostgresAuditRecorder struct {
	q *sqlcgen.Queries
}

// NewPostgresAuditRecorder returns a PostgresAuditRecorder backed by db.
func NewPostgresAuditRecorder(db *pgxpool.Pool) *PostgresAuditRecorder {
	return &PostgresAuditRecorder{
		q: sqlcgen.New(db),
	}
}

// Record appends event to the audit_events table, stamping OccurredAt with
// the current time in UTC regardless of any value already set on event. It
// returns audit.ErrInvalidOutcome without recording anything if event's
// Outcome is neither audit.OutcomeSuccess nor audit.OutcomeDenied.
func (r *PostgresAuditRecorder) Record(ctx context.Context, event audit.Event) error {
	if event.Outcome != audit.OutcomeSuccess && event.Outcome != audit.OutcomeDenied {
		return fmt.Errorf("%w: %q", audit.ErrInvalidOutcome, event.Outcome)
	}

	actorAccountUUID, err := uuid.Parse(event.ActorAccountUUID)
	if err != nil {
		return fmt.Errorf("invalid actor account UUID %q: %w", event.ActorAccountUUID, err)
	}
	entityUUID, err := uuid.Parse(event.EntityUUID)
	if err != nil {
		return fmt.Errorf("invalid entity UUID %q: %w", event.EntityUUID, err)
	}

	metadata, err := json.Marshal(event.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal audit event metadata: %w", err)
	}

	return r.q.InsertAuditEvent(ctx, sqlcgen.InsertAuditEventParams{
		OccurredAt:       time.Now().UTC(),
		ActorAccountUuid: actorAccountUUID,
		ActorRole:        event.ActorRole,
		Action:           event.Action,
		EntityType:       event.EntityType,
		EntityUuid:       entityUUID,
		Outcome:          string(event.Outcome),
		Metadata:         metadata,
	})
}

var _ audit.AuditRecorder = (*PostgresAuditRecorder)(nil)
