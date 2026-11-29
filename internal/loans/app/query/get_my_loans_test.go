package query_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/wreckitral/pinjamean/internal/loans/adapters"
	"github.com/wreckitral/pinjamean/internal/loans/app/query"
	"github.com/wreckitral/pinjamean/internal/loans/domain/loan"
)

func TestGetMyLoans(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := adapters.NewMemoryLoanRepository()
	h := query.NewGetMyLoansHandler(repo, discardLogger)

	officerA := uuid.NewString()
	officerB := uuid.NewString()
	now := time.Now()

	// Seed Officer A loans: 1 pending, 1 approved, 1 rejected
	l1, err := loan.UnmarshalLoanFromDatabase(
		uuid.NewString(),
		uuid.NewString(),
		officerA,
		officerA,
		"",
		10_000_000,
		12,
		loan.TypeKTA,
		18.0,
		loan.LoanStatusPending,
		"",
		now.Add(1*time.Minute),
		now.Add(1*time.Minute),
	)
	require.NoError(t, err)
	require.NoError(t, repo.SaveLoan(ctx, l1))

	l2, err := loan.UnmarshalLoanFromDatabase(
		uuid.NewString(),
		uuid.NewString(),
		officerA,
		officerA,
		uuid.NewString(),
		20_000_000,
		24,
		loan.TypeKKB,
		6.5,
		loan.LoanStatusApproved,
		"",
		now.Add(2*time.Minute),
		now.Add(2*time.Minute),
	)
	require.NoError(t, err)
	require.NoError(t, repo.SaveLoan(ctx, l2))

	l3, err := loan.UnmarshalLoanFromDatabase(
		uuid.NewString(),
		uuid.NewString(),
		officerA,
		officerA,
		uuid.NewString(),
		30_000_000,
		36,
		loan.TypeKPR,
		8.5,
		loan.LoanStatusRejected,
		"high debt",
		now.Add(3*time.Minute),
		now.Add(3*time.Minute),
	)
	require.NoError(t, err)
	require.NoError(t, repo.SaveLoan(ctx, l3))

	// Seed Officer B loan
	lB, err := loan.UnmarshalLoanFromDatabase(
		uuid.NewString(),
		uuid.NewString(),
		officerB,
		officerB,
		"",
		99_000_000,
		12,
		loan.TypeKUR,
		6.0,
		loan.LoanStatusPending,
		"",
		now.Add(4*time.Minute),
		now.Add(4*time.Minute),
	)
	require.NoError(t, err)
	require.NoError(t, repo.SaveLoan(ctx, lB))

	// Query officer A: all statuses, LIFO order
	resA, err := h.Handle(ctx, query.GetMyLoans{
		OfficerUUID: officerA,
		Page:        1,
		Limit:       10,
	})
	require.NoError(t, err)
	require.Equal(t, int64(3), resA.Total)
	require.Equal(t, 1, resA.TotalPages)
	require.Len(t, resA.Items, 3)
	require.Equal(t, l3.UUID(), resA.Items[0].UUID) // newest first
	require.Equal(t, l2.UUID(), resA.Items[1].UUID)
	require.Equal(t, l1.UUID(), resA.Items[2].UUID)

	// Filter officer A: pending only
	pendingStatus := loan.LoanStatusPending
	resPending, err := h.Handle(ctx, query.GetMyLoans{
		OfficerUUID: officerA,
		Status:      &pendingStatus,
		Page:        1,
		Limit:       10,
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), resPending.Total)
	require.Len(t, resPending.Items, 1)
	require.Equal(t, l1.UUID(), resPending.Items[0].UUID)

	// Query officer B
	resB, err := h.Handle(ctx, query.GetMyLoans{
		OfficerUUID: officerB,
		Page:        1,
		Limit:       10,
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), resB.Total)
	require.Len(t, resB.Items, 1)
	require.Equal(t, lB.UUID(), resB.Items[0].UUID)
}
