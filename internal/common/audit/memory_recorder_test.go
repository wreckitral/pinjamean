package audit_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/wreckitral/pinjamean/internal/common/audit"
)

func TestMemoryRecorder_Record(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		event   audit.Event
		wantErr error
	}{
		{
			name: "success outcome is recorded",
			event: audit.Event{
				ActorAccountUUID: "account-1",
				ActorRole:        "officer",
				Action:           "submit_loan",
				EntityType:       "loan",
				EntityUUID:       "loan-1",
				Outcome:          audit.OutcomeSuccess,
			},
		},
		{
			name: "denied outcome is recorded",
			event: audit.Event{
				ActorAccountUUID: "account-2",
				ActorRole:        "officer",
				Action:           "approve_loan",
				EntityType:       "loan",
				EntityUUID:       "loan-2",
				Outcome:          audit.OutcomeDenied,
			},
		},
		{
			name: "invalid outcome is rejected",
			event: audit.Event{
				ActorAccountUUID: "account-3",
				ActorRole:        "officer",
				Action:           "approve_loan",
				EntityType:       "loan",
				EntityUUID:       "loan-3",
				Outcome:          "approved",
			},
			wantErr: audit.ErrInvalidOutcome,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := audit.NewMemoryRecorder()
			before := time.Now().UTC()

			err := r.Record(context.Background(), tc.event)

			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				require.Empty(t, r.Events())
				return
			}

			require.NoError(t, err)
			events := r.Events()
			require.Len(t, events, 1)

			got := events[0]
			require.Equal(t, tc.event.ActorAccountUUID, got.ActorAccountUUID)
			require.Equal(t, tc.event.ActorRole, got.ActorRole)
			require.Equal(t, tc.event.Action, got.Action)
			require.Equal(t, tc.event.EntityType, got.EntityType)
			require.Equal(t, tc.event.EntityUUID, got.EntityUUID)
			require.Equal(t, tc.event.Outcome, got.Outcome)
			require.WithinDuration(t, before, got.OccurredAt, time.Second)
			require.Equal(t, time.UTC, got.OccurredAt.Location())
		})
	}
}

func TestMemoryRecorder_IsAppendOnly(t *testing.T) {
	t.Parallel()

	r := audit.NewMemoryRecorder()
	ctx := context.Background()

	first := audit.Event{
		ActorAccountUUID: "account-1",
		ActorRole:        "officer",
		Action:           "submit_loan",
		EntityType:       "loan",
		EntityUUID:       "loan-1",
		Outcome:          audit.OutcomeSuccess,
	}
	second := audit.Event{
		ActorAccountUUID: "account-2",
		ActorRole:        "credit_analyst",
		Action:           "approve_loan",
		EntityType:       "loan",
		EntityUUID:       "loan-1",
		Outcome:          audit.OutcomeSuccess,
	}

	require.NoError(t, r.Record(ctx, first))
	require.NoError(t, r.Record(ctx, second))

	events := r.Events()
	require.Len(t, events, 2)
	require.Equal(t, first.Action, events[0].Action)
	require.Equal(t, second.Action, events[1].Action)

	// Mutating the returned slice must not affect the recorder's own state.
	events[0].Action = "tampered"
	require.Equal(t, first.Action, r.Events()[0].Action)
}

func TestMemoryRecorder_ImplementsAuditRecorder(t *testing.T) {
	t.Parallel()

	var _ audit.AuditRecorder = audit.NewMemoryRecorder()
}
