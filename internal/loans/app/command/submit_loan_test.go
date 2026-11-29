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

func TestSubmitLoan_RecordsAuditEventOnSuccess(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := adapters.NewMemoryLoanRepository()
	recorder := newRecorder()
	h := command.NewSubmitLoanHandler(repo, recorder, discardLogger)

	loanUUID := uuid.NewString()
	officer := uuid.NewString()

	require.NoError(t, h.Handle(ctx, command.SubmitLoan{
		LoanUUID:      loanUUID,
		BorrowerUUID:  uuid.NewString(),
		OfficerUUID:   officer,
		LoanAmountIDR: 50_000_000,
		TermMonths:    12,
		LoanType:      loan.TypeKTA,
		ActorRole:     "officer",
	}))

	got, err := repo.GetLoanByID(ctx, loanUUID)
	require.NoError(t, err)
	require.Equal(t, loan.LoanStatusPending, got.Status())

	events := recorder.Events()
	require.Len(t, events, 1)
	require.Equal(t, audit.OutcomeSuccess, events[0].Outcome)
	require.Equal(t, "submit", events[0].Action)
	require.Equal(t, "loan", events[0].EntityType)
	require.Equal(t, loanUUID, events[0].EntityUUID)
	require.Equal(t, officer, events[0].ActorAccountUUID)
	require.Equal(t, "officer", events[0].ActorRole)
}

func TestSubmitLoan_InvalidInputRecordsNoAuditEvent(t *testing.T) {
	t.Parallel()

	recorder := newRecorder()
	h := command.NewSubmitLoanHandler(adapters.NewMemoryLoanRepository(), recorder, discardLogger)

	err := h.Handle(context.Background(), command.SubmitLoan{
		LoanUUID:      uuid.NewString(),
		BorrowerUUID:  "",
		OfficerUUID:   uuid.NewString(),
		LoanAmountIDR: 50_000_000,
		TermMonths:    12,
		LoanType:      loan.TypeKTA,
	})
	require.Error(t, err)
	require.Empty(t, recorder.Events())
}
