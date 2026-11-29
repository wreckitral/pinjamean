package command_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/wreckitral/pinjamean/internal/common/audit"
	"github.com/wreckitral/pinjamean/internal/loans/adapters"
	"github.com/wreckitral/pinjamean/internal/loans/app/command"
)

func TestReassignLoan_RecordsAuditEventOnSuccess(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := adapters.NewMemoryLoanRepository()
	recorder := newRecorder()
	h := command.NewReassignLoanHandler(repo, recorder, discardLogger)

	l := seedPendingLoan(t, repo)
	newAssignee := uuid.NewString()
	supervisor := uuid.NewString()

	require.NoError(t, h.Handle(ctx, command.ReassignLoan{
		LoanUUID:         l.UUID(),
		ReassignToUUID:   newAssignee,
		ReassignedByUUID: supervisor,
		ActorRole:        "supervisor",
	}))

	got, err := repo.GetLoanByID(ctx, l.UUID())
	require.NoError(t, err)
	require.Equal(t, newAssignee, got.AssignedToUUID())

	events := recorder.Events()
	require.Len(t, events, 1)
	require.Equal(t, audit.OutcomeSuccess, events[0].Outcome)
	require.Equal(t, "reassign", events[0].Action)
	require.Equal(t, "loan", events[0].EntityType)
	require.Equal(t, l.UUID(), events[0].EntityUUID)
	require.Equal(t, supervisor, events[0].ActorAccountUUID)
	require.Equal(t, "supervisor", events[0].ActorRole)
}

func TestReassignLoan_UnknownLoanRecordsNoAuditEvent(t *testing.T) {
	t.Parallel()

	recorder := newRecorder()
	h := command.NewReassignLoanHandler(adapters.NewMemoryLoanRepository(), recorder, discardLogger)

	err := h.Handle(context.Background(), command.ReassignLoan{
		LoanUUID:         uuid.NewString(),
		ReassignToUUID:   uuid.NewString(),
		ReassignedByUUID: uuid.NewString(),
	})
	require.Error(t, err)
	require.Empty(t, recorder.Events())
}
