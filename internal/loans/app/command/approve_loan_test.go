package command_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/wreckitral/pinjamean/internal/common/audit"
	"github.com/wreckitral/pinjamean/internal/loans/adapters"
	"github.com/wreckitral/pinjamean/internal/loans/app/command"
	"github.com/wreckitral/pinjamean/internal/loans/domain/loan"
)

func TestApproveLoan_ApprovePendingLoan(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := adapters.NewMemoryLoanRepository()
	recorder := newRecorder()
	h := command.NewApproveLoanHandler(repo, recorder, discardLogger)

	l := seedPendingLoan(t, repo)
	approver := uuid.NewString()

	require.NoError(t, h.Handle(ctx, command.ApproveLoan{
		LoanUUID: l.UUID(),

		ApproverUUID: approver,
		ActorRole:    "credit_analyst",
	}))

	got, err := repo.GetLoanByID(ctx, l.UUID())
	require.NoError(t, err)
	require.Equal(t, loan.LoanStatusApproved, got.Status())
	require.Equal(t, approver, got.AnalystUUID())

	events := recorder.Events()
	require.Len(t, events, 1)
	require.Equal(t, audit.OutcomeSuccess, events[0].Outcome)
	require.Equal(t, "approve", events[0].Action)
	require.Equal(t, "loan", events[0].EntityType)
	require.Equal(t, l.UUID(), events[0].EntityUUID)
	require.Equal(t, approver, events[0].ActorAccountUUID)
	require.Equal(t, "credit_analyst", events[0].ActorRole)
}

func TestApproveLoan_AlreadyDecidedLeavesLoanUnchanged(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := adapters.NewMemoryLoanRepository()
	h := command.NewApproveLoanHandler(repo, newRecorder(), discardLogger)

	l := seedPendingLoan(t, repo)
	firstAnalyst := uuid.NewString()
	require.NoError(t, h.Handle(ctx, command.ApproveLoan{LoanUUID: l.UUID(), ApproverUUID: firstAnalyst}))

	err := h.Handle(ctx, command.ApproveLoan{LoanUUID: l.UUID(), ApproverUUID: uuid.NewString()})
	require.ErrorIs(t, err, loan.ErrLoanStatusNotPending)

	got, err := repo.GetLoanByID(ctx, l.UUID())
	require.NoError(t, err)
	require.Equal(t, loan.LoanStatusApproved, got.Status())
	require.Equal(t, firstAnalyst, got.AnalystUUID(), "a failed approval must not overwrite the first decision")
}

func TestApproveLoan_MakerCannotApproveOwnLoan(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := adapters.NewMemoryLoanRepository()
	recorder := newRecorder()
	h := command.NewApproveLoanHandler(repo, recorder, discardLogger)

	l := seedPendingLoan(t, repo)

	err := h.Handle(ctx, command.ApproveLoan{
		LoanUUID:     l.UUID(),
		ApproverUUID: l.OfficerUUID(),
		ActorRole:    "credit_analyst",
	})
	require.ErrorIs(t, err, loan.ErrMakerCannotBeChecker)

	got, err := repo.GetLoanByID(ctx, l.UUID())
	require.NoError(t, err)
	require.Equal(t, loan.LoanStatusPending, got.Status())

	events := recorder.Events()
	require.Len(t, events, 1)
	require.Equal(t, audit.OutcomeDenied, events[0].Outcome)
	require.Equal(t, "approve", events[0].Action)
	require.Equal(t, l.UUID(), events[0].EntityUUID)
	require.Equal(t, l.OfficerUUID(), events[0].ActorAccountUUID)
}

func TestApproveLoan_UnknownLoan(t *testing.T) {
	t.Parallel()

	recorder := newRecorder()
	h := command.NewApproveLoanHandler(adapters.NewMemoryLoanRepository(), recorder, discardLogger)

	err := h.Handle(context.Background(), command.ApproveLoan{
		LoanUUID:     uuid.NewString(),
		ApproverUUID: uuid.NewString(),
	})
	require.Error(t, err)
	require.Empty(t, recorder.Events(), "a not-found loan has nothing to audit")
}
