package query_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/wreckitral/pinjamean/internal/loans/adapters"
	"github.com/wreckitral/pinjamean/internal/loans/app/query"
	"github.com/wreckitral/pinjamean/internal/loans/domain/loan"
)

var discardLogger = slog.New(slog.DiscardHandler)

func TestGetPendingLoans(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := adapters.NewMemoryLoanRepository()
	h := query.NewGetPendingLoansHandler(repo, discardLogger)

	// Empty queue
	emptyView, err := h.Handle(ctx, query.GetPendingLoans{Page: 1, Limit: 10})
	require.NoError(t, err)
	require.Empty(t, emptyView.Items)
	require.Equal(t, int64(0), emptyView.Total)
	require.Equal(t, 0, emptyView.TotalPages)
	require.Equal(t, 1, emptyView.Page)
	require.Equal(t, 10, emptyView.Limit)

	// Seed 3 pending loans and 1 approved loan
	now := time.Now()
	for i := 0; i < 3; i++ {
		l, err := loan.UnmarshalLoanFromDatabase(
			uuid.NewString(),
			uuid.NewString(),
			uuid.NewString(),
			uuid.NewString(),
			"",
			int64(20_000_000*(i+1)),
			12,
			loan.TypeKTA,
			18.0,
			loan.LoanStatusPending,
			"",
			now.Add(time.Duration(i)*time.Minute),
			now.Add(time.Duration(i)*time.Minute),
		)
		require.NoError(t, err)
		require.NoError(t, repo.SaveLoan(ctx, l))
	}

	approvedLoan, err := loan.UnmarshalLoanFromDatabase(
		uuid.NewString(),
		uuid.NewString(),
		uuid.NewString(),
		uuid.NewString(),
		uuid.NewString(),
		50_000_000,
		12,
		loan.TypeKKB,
		6.5,
		loan.LoanStatusApproved,
		"",
		now.Add(10*time.Minute),
		now.Add(10*time.Minute),
	)
	require.NoError(t, err)
	require.NoError(t, repo.SaveLoan(ctx, approvedLoan))

	// Page 1 with limit 2
	p1, err := h.Handle(ctx, query.GetPendingLoans{Page: 1, Limit: 2})
	require.NoError(t, err)
	require.Equal(t, int64(3), p1.Total)
	require.Equal(t, 2, p1.TotalPages)
	require.Len(t, p1.Items, 2)
	require.Equal(t, int64(20_000_000), p1.Items[0].LoanAmountIDR)
	require.Equal(t, int64(40_000_000), p1.Items[1].LoanAmountIDR)

	// Page 2 with limit 2
	p2, err := h.Handle(ctx, query.GetPendingLoans{Page: 2, Limit: 2})
	require.NoError(t, err)
	require.Equal(t, int64(3), p2.Total)
	require.Equal(t, 2, p2.TotalPages)
	require.Len(t, p2.Items, 1)
	require.Equal(t, int64(60_000_000), p2.Items[0].LoanAmountIDR)

	// Defaults when invalid bounds passed
	defaultView, err := h.Handle(ctx, query.GetPendingLoans{Page: 0, Limit: -5})
	require.NoError(t, err)
	require.Equal(t, 1, defaultView.Page)
	require.Equal(t, 10, defaultView.Limit)
}
