package adapters_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/wreckitral/pinjamean/internal/loans/adapters"
	"github.com/wreckitral/pinjamean/internal/loans/domain/loan"
)

func testLoanRepositoryContract(t *testing.T, repo loan.Repository) {
	t.Run("SaveAndGetPendingLoan", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()
		loanUUID := uuid.NewString()
		borrowerUUID := uuid.NewString()
		officerUUID := uuid.NewString()
		assignedToUUID := uuid.NewString()
		amountIDR := int64(100_000_000)
		termMonths := 24
		loanType := loan.TypeKTA

		expected, err := loan.NewLoan(
			loanUUID,
			borrowerUUID,
			officerUUID,
			assignedToUUID,
			amountIDR,
			termMonths,
			loanType,
		)
		require.NoError(t, err)

		err = repo.SaveLoan(ctx, expected)
		require.NoError(t, err)

		got, err := repo.GetLoanByID(ctx, loanUUID)
		require.NoError(t, err)
		require.NotNil(t, got)

		require.Equal(t, expected.UUID(), got.UUID())
		require.Equal(t, expected.BorrowerUUID(), got.BorrowerUUID())
		require.Equal(t, expected.OfficerUUID(), got.OfficerUUID())
		require.Equal(t, expected.AssignedToUUID(), got.AssignedToUUID())
		require.Equal(t, expected.AmountIDR(), got.AmountIDR())
		require.Equal(t, expected.TermMonths(), got.TermMonths())
		require.Equal(t, expected.Type(), got.Type())
		require.Equal(t, expected.InterestRateAPR(), got.InterestRateAPR())
		require.Equal(t, expected.Status(), got.Status())
		require.Equal(t, expected.AnalystUUID(), got.AnalystUUID())
		require.Equal(t, expected.RejectionReason(), got.RejectionReason())
		require.WithinDuration(t, expected.CreatedAt(), got.CreatedAt(), time.Microsecond)
		require.WithinDuration(t, expected.UpdatedAt(), got.UpdatedAt(), time.Microsecond)
	})

	t.Run("SaveApproveAndSaveAgain", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()
		loanUUID := uuid.NewString()
		borrowerUUID := uuid.NewString()
		officerUUID := uuid.NewString()
		assignedToUUID := uuid.NewString()
		amountIDR := int64(75_000_000)
		termMonths := 12
		loanType := loan.TypeKKB

		l, err := loan.NewLoan(
			loanUUID,
			borrowerUUID,
			officerUUID,
			assignedToUUID,
			amountIDR,
			termMonths,
			loanType,
		)
		require.NoError(t, err)

		err = repo.SaveLoan(ctx, l)
		require.NoError(t, err)

		analystUUID := uuid.NewString()
		err = l.Approve(analystUUID)
		require.NoError(t, err)

		err = repo.SaveLoan(ctx, l)
		require.NoError(t, err)

		got, err := repo.GetLoanByID(ctx, loanUUID)
		require.NoError(t, err)
		require.NotNil(t, got)

		require.Equal(t, loan.LoanStatusApproved, got.Status())
		require.Equal(t, analystUUID, got.AnalystUUID())
		require.Empty(t, got.RejectionReason())

		require.Equal(t, l.UUID(), got.UUID())
		require.Equal(t, l.BorrowerUUID(), got.BorrowerUUID())
		require.Equal(t, l.OfficerUUID(), got.OfficerUUID())
		require.Equal(t, l.AssignedToUUID(), got.AssignedToUUID())
		require.Equal(t, l.AmountIDR(), got.AmountIDR())
		require.Equal(t, l.TermMonths(), got.TermMonths())
		require.Equal(t, l.Type(), got.Type())
		require.Equal(t, l.InterestRateAPR(), got.InterestRateAPR())
		require.WithinDuration(t, l.CreatedAt(), got.CreatedAt(), time.Microsecond)
		require.WithinDuration(t, l.UpdatedAt(), got.UpdatedAt(), time.Microsecond)
	})

	t.Run("GetUnknownLoanReturnsErrNotFound", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()
		unknownUUID := uuid.NewString()
		got, err := repo.GetLoanByID(ctx, unknownUUID)
		require.ErrorIs(t, err, loan.ErrLoanNotFound)
		require.Nil(t, got)
	})

	t.Run("GetPendingLoansPaginationAndOrder", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()
		now := time.Now().Truncate(time.Microsecond)

		// Create 3 pending loans with ascending timestamps
		for i := 0; i < 3; i++ {
			loanUUID := uuid.NewString()
			l, err := loan.UnmarshalLoanFromDatabase(
				loanUUID,
				uuid.NewString(),
				uuid.NewString(),
				uuid.NewString(),
				"",
				int64(10_000_000*(i+1)),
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

		page1, total, err := repo.GetPendingLoans(ctx, 2, 0)
		require.NoError(t, err)
		require.GreaterOrEqual(t, total, int64(3))
		require.NotEmpty(t, page1)
		require.LessOrEqual(t, len(page1), 2)

		for _, item := range page1 {
			require.Equal(t, loan.LoanStatusPending, item.Status())
		}

		// Ensure sorted by CreatedAt ASC
		if len(page1) == 2 {
			require.True(t, page1[0].CreatedAt().Before(page1[1].CreatedAt()) || page1[0].CreatedAt().Equal(page1[1].CreatedAt()))
		}
	})

	t.Run("GetLoansByOfficerFilteringAndOrder", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()
		officerUUID := uuid.NewString()
		now := time.Now().Truncate(time.Microsecond)

		// Create 1 pending loan
		pendingLoan, err := loan.UnmarshalLoanFromDatabase(
			uuid.NewString(),
			uuid.NewString(),
			officerUUID,
			officerUUID,
			"",
			50_000_000,
			12,
			loan.TypeKKB,
			6.5,
			loan.LoanStatusPending,
			"",
			now.Add(1*time.Minute),
			now.Add(1*time.Minute),
		)
		require.NoError(t, err)
		require.NoError(t, repo.SaveLoan(ctx, pendingLoan))

		// Create 1 approved loan
		approvedLoan, err := loan.UnmarshalLoanFromDatabase(
			uuid.NewString(),
			uuid.NewString(),
			officerUUID,
			officerUUID,
			uuid.NewString(),
			60_000_000,
			24,
			loan.TypeKPR,
			8.5,
			loan.LoanStatusApproved,
			"",
			now.Add(2*time.Minute),
			now.Add(2*time.Minute),
		)
		require.NoError(t, err)
		require.NoError(t, repo.SaveLoan(ctx, approvedLoan))

		// Create 1 rejected loan
		rejectedLoan, err := loan.UnmarshalLoanFromDatabase(
			uuid.NewString(),
			uuid.NewString(),
			officerUUID,
			officerUUID,
			uuid.NewString(),
			70_000_000,
			36,
			loan.TypeKTA,
			18.0,
			loan.LoanStatusRejected,
			"insufficient score",
			now.Add(3*time.Minute),
			now.Add(3*time.Minute),
		)
		require.NoError(t, err)
		require.NoError(t, repo.SaveLoan(ctx, rejectedLoan))

		// Query all for this officer
		allLoans, total, err := repo.GetLoansByOfficer(ctx, officerUUID, nil, 10, 0)
		require.NoError(t, err)
		require.Equal(t, int64(3), total)
		require.Len(t, allLoans, 3)
		// LIFO: newest first
		require.Equal(t, rejectedLoan.UUID(), allLoans[0].UUID())
		require.Equal(t, approvedLoan.UUID(), allLoans[1].UUID())
		require.Equal(t, pendingLoan.UUID(), allLoans[2].UUID())

		// Query pending only
		pendingStatus := loan.LoanStatusPending
		pendingList, totalPending, err := repo.GetLoansByOfficer(ctx, officerUUID, &pendingStatus, 10, 0)
		require.NoError(t, err)
		require.Equal(t, int64(1), totalPending)
		require.Len(t, pendingList, 1)
		require.Equal(t, pendingLoan.UUID(), pendingList[0].UUID())

		// Query approved only
		approvedStatus := loan.LoanStatusApproved
		approvedList, totalApproved, err := repo.GetLoansByOfficer(ctx, officerUUID, &approvedStatus, 10, 0)
		require.NoError(t, err)
		require.Equal(t, int64(1), totalApproved)
		require.Len(t, approvedList, 1)
		require.Equal(t, approvedLoan.UUID(), approvedList[0].UUID())

		// Query with pagination limit = 1
		pagedList, totalPaged, err := repo.GetLoansByOfficer(ctx, officerUUID, nil, 1, 0)
		require.NoError(t, err)
		require.Equal(t, int64(3), totalPaged)
		require.Len(t, pagedList, 1)
		require.Equal(t, rejectedLoan.UUID(), pagedList[0].UUID())
	})
}

func TestMemoryLoanRepository(t *testing.T) {
	t.Parallel()

	repo := adapters.NewMemoryLoanRepository()
	testLoanRepositoryContract(t, repo)
}
