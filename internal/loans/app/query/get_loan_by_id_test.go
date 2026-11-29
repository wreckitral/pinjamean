package query_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/wreckitral/pinjamean/internal/common/audit"
	"github.com/wreckitral/pinjamean/internal/loans/adapters"
	"github.com/wreckitral/pinjamean/internal/loans/app/query"
	"github.com/wreckitral/pinjamean/internal/loans/domain/loan"
)

func seedViewableLoan(t *testing.T, repo loan.Repository, officerUUID string) *loan.Loan {
	t.Helper()

	now := time.Now()
	l, err := loan.UnmarshalLoanFromDatabase(
		uuid.NewString(),
		uuid.NewString(),
		officerUUID,
		officerUUID,
		"",
		30_000_000,
		12,
		loan.TypeKTA,
		18.0,
		loan.LoanStatusPending,
		"",
		now,
		now,
	)
	require.NoError(t, err)
	require.NoError(t, repo.SaveLoan(context.Background(), l))

	return l
}

func TestGetLoanByID_OwnerCanViewAndAuditsSuccess(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := adapters.NewMemoryLoanRepository()
	recorder := audit.NewMemoryRecorder()
	h := query.NewGetLoanByIDHandler(repo, recorder, discardLogger)

	officer := uuid.NewString()
	l := seedViewableLoan(t, repo, officer)

	view, err := h.Handle(ctx, query.GetLoan{
		LoanUUID:  l.UUID(),
		ActorUUID: officer,
		ActorRole: "officer",
	})
	require.NoError(t, err)
	require.Equal(t, l.UUID(), view.UUID)

	events := recorder.Events()
	require.Len(t, events, 1)
	require.Equal(t, audit.OutcomeSuccess, events[0].Outcome)
	require.Equal(t, "view", events[0].Action)
	require.Equal(t, "loan", events[0].EntityType)
	require.Equal(t, l.UUID(), events[0].EntityUUID)
	require.Equal(t, officer, events[0].ActorAccountUUID)
	require.Equal(t, "officer", events[0].ActorRole)
}

func TestGetLoanByID_OtherOfficerDeniedAndAudited(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := adapters.NewMemoryLoanRepository()
	recorder := audit.NewMemoryRecorder()
	h := query.NewGetLoanByIDHandler(repo, recorder, discardLogger)

	owner := uuid.NewString()
	otherOfficer := uuid.NewString()
	l := seedViewableLoan(t, repo, owner)

	_, err := h.Handle(ctx, query.GetLoan{
		LoanUUID:  l.UUID(),
		ActorUUID: otherOfficer,
		ActorRole: "officer",
	})
	require.ErrorIs(t, err, loan.ErrLoanNotFound)

	events := recorder.Events()
	require.Len(t, events, 1)
	require.Equal(t, audit.OutcomeDenied, events[0].Outcome)
	require.Equal(t, "view", events[0].Action)
	require.Equal(t, l.UUID(), events[0].EntityUUID)
	require.Equal(t, otherOfficer, events[0].ActorAccountUUID)
}

func TestGetLoanByID_UnknownRoleDeniedAndAudited(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := adapters.NewMemoryLoanRepository()
	recorder := audit.NewMemoryRecorder()
	h := query.NewGetLoanByIDHandler(repo, recorder, discardLogger)

	l := seedViewableLoan(t, repo, uuid.NewString())

	_, err := h.Handle(ctx, query.GetLoan{
		LoanUUID:  l.UUID(),
		ActorUUID: uuid.NewString(),
		ActorRole: "borrower",
	})
	require.ErrorIs(t, err, loan.ErrLoanNotFound)

	events := recorder.Events()
	require.Len(t, events, 1)
	require.Equal(t, audit.OutcomeDenied, events[0].Outcome)
}

func TestGetLoanByID_AnalystAndSupervisorCanViewAnyLoan(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := adapters.NewMemoryLoanRepository()
	recorder := audit.NewMemoryRecorder()
	h := query.NewGetLoanByIDHandler(repo, recorder, discardLogger)

	l := seedViewableLoan(t, repo, uuid.NewString())

	for _, role := range []string{"credit_analyst", "supervisor"} {
		view, err := h.Handle(ctx, query.GetLoan{
			LoanUUID:  l.UUID(),
			ActorUUID: uuid.NewString(),
			ActorRole: role,
		})
		require.NoError(t, err)
		require.Equal(t, l.UUID(), view.UUID)
	}

	events := recorder.Events()
	require.Len(t, events, 2)
	for _, e := range events {
		require.Equal(t, audit.OutcomeSuccess, e.Outcome)
	}
}

func TestGetLoanByID_UnknownLoanRecordsNoAuditEvent(t *testing.T) {
	t.Parallel()

	recorder := audit.NewMemoryRecorder()
	h := query.NewGetLoanByIDHandler(adapters.NewMemoryLoanRepository(), recorder, discardLogger)

	_, err := h.Handle(context.Background(), query.GetLoan{
		LoanUUID:  uuid.NewString(),
		ActorUUID: uuid.NewString(),
		ActorRole: "supervisor",
	})
	require.Error(t, err)
	require.Empty(t, recorder.Events())
}
