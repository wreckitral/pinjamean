package adapters

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/wreckitral/pinjamean/internal/loans/adapters/sqlcgen"
	"github.com/wreckitral/pinjamean/internal/loans/domain/loan"
)

type PostgresLoanRepository struct {
	q *sqlcgen.Queries
}

func NewPostgresLoanRepository(db *pgxpool.Pool) *PostgresLoanRepository {
	return &PostgresLoanRepository{
		q: sqlcgen.New(db),
	}
}

func (r *PostgresLoanRepository) SaveLoan(ctx context.Context, l *loan.Loan) error {
	loanUuid, err := uuid.Parse(l.UUID())
	if err != nil {
		return fmt.Errorf("invalid loan UUID %q: %w", l.UUID(), err)
	}

	borrowerUuid, err := uuid.Parse(l.BorrowerUUID())
	if err != nil {
		return fmt.Errorf("invalid borrower UUID %q: %w", l.BorrowerUUID(), err)
	}
	officerUuid, err := uuid.Parse(l.OfficerUUID())
	if err != nil {
		return fmt.Errorf("invalid officer UUID %q: %w", l.OfficerUUID(), err)
	}
	assignedToUuid, err := uuid.Parse(l.AssignedToUUID())
	if err != nil {
		return fmt.Errorf("invalid assigned-to UUID %q: %w", l.AssignedToUUID(), err)
	}
	var analystUuid pgtype.UUID
	if l.AnalystUUID() != "" {
		parsed, err := uuid.Parse(l.AnalystUUID())
		if err != nil {
			return fmt.Errorf("invalid analyst UUID %q: %w", l.AnalystUUID(), err)
		}
		analystUuid = pgtype.UUID{Bytes: parsed, Valid: true}
	}

	return r.q.SaveLoan(ctx, sqlcgen.SaveLoanParams{
		Uuid:            loanUuid,
		BorrowerUuid:    borrowerUuid,
		OfficerUuid:     officerUuid,
		AssignedToUuid:  assignedToUuid,
		AmountIdr:       l.AmountIDR(),
		TermMonths:      int32(l.TermMonths()),
		LoanType:        string(l.Type()),
		InterestRateApr: l.InterestRateAPR(),
		Status:          string(l.Status()),
		CreatedAt:       l.CreatedAt(),
		UpdatedAt:       l.UpdatedAt(),
		AnalystUuid:     analystUuid,
		RejectionReason: pgtype.Text{String: l.RejectionReason(), Valid: l.RejectionReason() != ""},
	})
}

func (r *PostgresLoanRepository) GetLoanByID(ctx context.Context, loanUUID string) (*loan.Loan, error) {
	loanUuid, err := uuid.Parse(loanUUID)
	if err != nil {
		return nil, fmt.Errorf("invalid loan UUID %q: %w", loanUUID, err)
	}

	row, err := r.q.GetLoanByID(ctx, loanUuid)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, loan.ErrLoanNotFound
		}
		return nil, err
	}

	return rowToDomainLoan(row)
}

func (r *PostgresLoanRepository) GetPendingLoans(ctx context.Context, limit, offset int) ([]*loan.Loan, int64, error) {
	total, err := r.q.CountPendingLoans(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count pending loans: %w", err)
	}

	rows, err := r.q.ListPendingLoans(ctx, sqlcgen.ListPendingLoansParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list pending loans: %w", err)
	}

	loans := make([]*loan.Loan, 0, len(rows))
	for _, row := range rows {
		l, err := rowToDomainLoan(row)
		if err != nil {
			return nil, 0, err
		}
		loans = append(loans, l)
	}

	return loans, total, nil
}

func (r *PostgresLoanRepository) GetLoansByOfficer(ctx context.Context, officerUUID string, status *loan.LoanStatus, limit, offset int) ([]*loan.Loan, int64, error) {
	officerUuid, err := uuid.Parse(officerUUID)
	if err != nil {
		return nil, 0, fmt.Errorf("invalid officer UUID %q: %w", officerUUID, err)
	}

	var statusParam pgtype.Text
	if status != nil && *status != "" {
		statusParam = pgtype.Text{String: string(*status), Valid: true}
	}

	total, err := r.q.CountLoansByOfficer(ctx, sqlcgen.CountLoansByOfficerParams{
		OfficerUuid: officerUuid,
		Status:      statusParam,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count loans by officer: %w", err)
	}

	rows, err := r.q.ListLoansByOfficer(ctx, sqlcgen.ListLoansByOfficerParams{
		OfficerUuid: officerUuid,
		Limit:       int32(limit),
		Offset:      int32(offset),
		Status:      statusParam,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list loans by officer: %w", err)
	}

	loans := make([]*loan.Loan, 0, len(rows))
	for _, row := range rows {
		l, err := rowToDomainLoan(row)
		if err != nil {
			return nil, 0, err
		}
		loans = append(loans, l)
	}

	return loans, total, nil
}

func rowToDomainLoan(row sqlcgen.Loan) (*loan.Loan, error) {
	return loan.UnmarshalLoanFromDatabase(
		row.Uuid.String(),
		row.BorrowerUuid.String(),
		row.OfficerUuid.String(),
		row.AssignedToUuid.String(),
		nullableUUIDString(row.AnalystUuid),
		row.AmountIdr,
		int(row.TermMonths),
		loan.LoanType(row.LoanType),
		row.InterestRateApr,
		loan.LoanStatus(row.Status),
		nullableTextString(row.RejectionReason),
		row.CreatedAt,
		row.UpdatedAt,
	)
}

func nullableUUIDString(value pgtype.UUID) string {
	if !value.Valid {
		return ""
	}
	return uuid.UUID(value.Bytes).String()
}

func nullableTextString(value pgtype.Text) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func NewPostgresSQLConnection() (*pgxpool.Pool, error) {
	ctx := context.Background()
	return pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
}
