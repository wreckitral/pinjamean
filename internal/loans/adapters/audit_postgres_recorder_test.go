package adapters_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/wreckitral/pinjamean/internal/common/audit"
	"github.com/wreckitral/pinjamean/internal/loans/adapters"
)

func TestPostgresAuditRecorder_Record(t *testing.T) {
	t.Parallel()

	pool := testDB(t)
	recorder := adapters.NewPostgresAuditRecorder(pool)
	entityUUID := uuid.NewString()

	cases := []struct {
		name    string
		event   audit.Event
		wantErr error
	}{
		{
			name: "success outcome is recorded",
			event: audit.Event{
				ActorAccountUUID: uuid.NewString(),
				ActorRole:        "officer",
				Action:           "submit_loan",
				EntityType:       "loan",
				EntityUUID:       entityUUID,
				Outcome:          audit.OutcomeSuccess,
				Metadata:         map[string]string{"foo": "bar"},
			},
		},
		{
			name: "denied outcome is recorded",
			event: audit.Event{
				ActorAccountUUID: uuid.NewString(),
				ActorRole:        "officer",
				Action:           "approve_loan",
				EntityType:       "loan",
				EntityUUID:       entityUUID,
				Outcome:          audit.OutcomeDenied,
			},
		},
		{
			name: "invalid outcome is rejected",
			event: audit.Event{
				ActorAccountUUID: uuid.NewString(),
				ActorRole:        "officer",
				Action:           "approve_loan",
				EntityType:       "loan",
				EntityUUID:       entityUUID,
				Outcome:          "approved",
			},
			wantErr: audit.ErrInvalidOutcome,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := time.Now().UTC()

			err := recorder.Record(context.Background(), tc.event)

			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)

			rows, err := pool.Query(context.Background(),
				`SELECT occurred_at, actor_account_uuid, actor_role, action, entity_type, entity_uuid, outcome, metadata
				 FROM audit_events WHERE entity_type = $1 AND entity_uuid = $2 AND action = $3 ORDER BY id DESC LIMIT 1`,
				tc.event.EntityType, tc.event.EntityUUID, tc.event.Action,
			)
			require.NoError(t, err)
			defer rows.Close()

			require.True(t, rows.Next())

			var (
				occurredAt       time.Time
				actorAccountUUID uuid.UUID
				actorRole        string
				action           string
				entityType       string
				gotEntityUUID    uuid.UUID
				outcome          string
				metadata         []byte
			)
			require.NoError(t, rows.Scan(&occurredAt, &actorAccountUUID, &actorRole, &action, &entityType, &gotEntityUUID, &outcome, &metadata))
			require.NoError(t, rows.Err())

			// pgx decodes timestamptz using the host's local time.Location
			// (not necessarily UTC), so compare the instant rather than the
			// zone: the adapter itself always writes time.Now().UTC().
			require.WithinDuration(t, before, occurredAt, time.Second)
			require.Equal(t, tc.event.ActorAccountUUID, actorAccountUUID.String())
			require.Equal(t, tc.event.ActorRole, actorRole)
			require.Equal(t, tc.event.Action, action)
			require.Equal(t, tc.event.EntityType, entityType)
			require.Equal(t, tc.event.EntityUUID, gotEntityUUID.String())
			require.Equal(t, string(tc.event.Outcome), outcome)

			var gotMetadata map[string]string
			require.NoError(t, json.Unmarshal(metadata, &gotMetadata))
			require.Equal(t, tc.event.Metadata, gotMetadata)
		})
	}
}

func TestPostgresAuditRecorder_InvalidOutcomeDoesNotWriteRow(t *testing.T) {
	t.Parallel()

	pool := testDB(t)
	recorder := adapters.NewPostgresAuditRecorder(pool)
	entityUUID := uuid.NewString()

	err := recorder.Record(context.Background(), audit.Event{
		ActorAccountUUID: uuid.NewString(),
		ActorRole:        "officer",
		Action:           "submit_loan",
		EntityType:       "loan",
		EntityUUID:       entityUUID,
		Outcome:          "bogus",
	})
	require.ErrorIs(t, err, audit.ErrInvalidOutcome)

	var count int
	err = pool.QueryRow(context.Background(),
		`SELECT count(*) FROM audit_events WHERE entity_uuid = $1`, entityUUID,
	).Scan(&count)
	require.NoError(t, err)
	require.Zero(t, count)
}

func TestAuditEvents_AppendOnly(t *testing.T) {
	t.Parallel()

	pool := testDB(t)
	recorder := adapters.NewPostgresAuditRecorder(pool)
	ctx := context.Background()
	entityUUID := uuid.NewString()

	require.NoError(t, recorder.Record(ctx, audit.Event{
		ActorAccountUUID: uuid.NewString(),
		ActorRole:        "officer",
		Action:           "submit_loan",
		EntityType:       "loan",
		EntityUUID:       entityUUID,
		Outcome:          audit.OutcomeSuccess,
	}))

	_, err := pool.Exec(ctx, `UPDATE audit_events SET outcome = 'denied' WHERE entity_uuid = $1`, entityUUID)
	require.Error(t, err, "updating an audit event must be rejected by the database")

	_, err = pool.Exec(ctx, `DELETE FROM audit_events WHERE entity_uuid = $1`, entityUUID)
	require.Error(t, err, "deleting an audit event must be rejected by the database")

	var count int
	require.NoError(t, pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE entity_uuid = $1`, entityUUID).Scan(&count))
	require.Equal(t, 1, count)
}

func TestPostgresAuditRecorder_ImplementsAuditRecorder(t *testing.T) {
	t.Parallel()

	var _ audit.AuditRecorder = adapters.NewPostgresAuditRecorder(nil)
}
