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

func TestRejectLoan_RejectsPendingLoan(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := adapters.NewMemoryLoanRepository()
	recorder := newRecorder()
	h := command.NewRejectLoanHandler(repo, recorder, discardLogger)

	l := seedPendingLoan(t, repo)
	analyst := uuid.NewString()

	require.NoError(t, h.Handle(ctx, command.RejectLoan{
		LoanUUID:    l.UUID(),
		AnalystUUID: analyst,
		Reason:      "insufficient income",
		ActorRole:   "credit_analyst",
	}))

	got, err := repo.GetLoanByID(ctx, l.UUID())
	require.NoError(t, err)
	require.Equal(t, loan.LoanStatusRejected, got.Status())
	require.Equal(t, analyst, got.AnalystUUID())
	require.Equal(t, "insufficient income", got.RejectionReason())

	events := recorder.Events()
	require.Len(t, events, 1)
	require.Equal(t, audit.OutcomeSuccess, events[0].Outcome)
	require.Equal(t, "reject", events[0].Action)
	require.Equal(t, "loan", events[0].EntityType)
	require.Equal(t, l.UUID(), events[0].EntityUUID)
	require.Equal(t, analyst, events[0].ActorAccountUUID)
	require.Equal(t, "credit_analyst", events[0].ActorRole)
}

func TestRejectLoan_AlreadyDecidedLeavesLoanUnchanged(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := adapters.NewMemoryLoanRepository()
	approve := command.NewApproveLoanHandler(repo, newRecorder(), discardLogger)
	reject := command.NewRejectLoanHandler(repo, newRecorder(), discardLogger)

	l := seedPendingLoan(t, repo)
	firstAnalyst := uuid.NewString()
	require.NoError(t, approve.Handle(ctx, command.ApproveLoan{LoanUUID: l.UUID(), ApproverUUID: firstAnalyst}))

	err := reject.Handle(ctx, command.RejectLoan{
		LoanUUID:    l.UUID(),
		AnalystUUID: uuid.NewString(),
		Reason:      "changed my mind",
	})
	require.ErrorIs(t, err, loan.ErrLoanStatusNotPending)

	got, err := repo.GetLoanByID(ctx, l.UUID())
	require.NoError(t, err)
	require.Equal(t, loan.LoanStatusApproved, got.Status())
	require.Equal(t, firstAnalyst, got.AnalystUUID())
	require.Empty(t, got.RejectionReason())
}

func TestRejectLoan_MissingReasonLeavesLoanPending(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := adapters.NewMemoryLoanRepository()
	h := command.NewRejectLoanHandler(repo, newRecorder(), discardLogger)

	l := seedPendingLoan(t, repo)

	err := h.Handle(ctx, command.RejectLoan{
		LoanUUID:    l.UUID(),
		AnalystUUID: uuid.NewString(),
		Reason:      "",
	})
	require.ErrorIs(t, err, loan.ErrMissingRejectionReason)

	got, err := repo.GetLoanByID(ctx, l.UUID())
	require.NoError(t, err)
	require.Equal(t, loan.LoanStatusPending, got.Status())
}

func TestRejectLoan_MakerCannotRejectOwnLoan(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := adapters.NewMemoryLoanRepository()
	recorder := newRecorder()
	h := command.NewRejectLoanHandler(repo, recorder, discardLogger)

	l := seedPendingLoan(t, repo)

	err := h.Handle(ctx, command.RejectLoan{
		LoanUUID:    l.UUID(),
		AnalystUUID: l.OfficerUUID(),
		Reason:      "changed my mind",
		ActorRole:   "credit_analyst",
	})
	require.ErrorIs(t, err, loan.ErrMakerCannotBeChecker)

	got, err := repo.GetLoanByID(ctx, l.UUID())
	require.NoError(t, err)
	require.Equal(t, loan.LoanStatusPending, got.Status())

	events := recorder.Events()
	require.Len(t, events, 1)
	require.Equal(t, audit.OutcomeDenied, events[0].Outcome)
	require.Equal(t, "reject", events[0].Action)
	require.Equal(t, l.UUID(), events[0].EntityUUID)
	require.Equal(t, l.OfficerUUID(), events[0].ActorAccountUUID)
}

func TestRejectLoan_UnknownLoan(t *testing.T) {
	t.Parallel()

	recorder := newRecorder()
	h := command.NewRejectLoanHandler(adapters.NewMemoryLoanRepository(), recorder, discardLogger)

	err := h.Handle(context.Background(), command.RejectLoan{
		LoanUUID:    uuid.NewString(),
		AnalystUUID: uuid.NewString(),
		Reason:      "whatever",
	})
	require.Error(t, err)
	require.Empty(t, recorder.Events(), "a not-found loan has nothing to audit")
}
