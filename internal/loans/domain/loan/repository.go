package loan

import "context"

type Repository interface {
	SaveLoan(ctx context.Context, loan *Loan) error
	GetLoanByID(ctx context.Context, LoanUUID string) (*Loan, error)
	GetPendingLoans(ctx context.Context, limit, offset int) ([]*Loan, int64, error)
	GetLoansByOfficer(ctx context.Context, officerUUID string, status *LoanStatus, limit, offset int) ([]*Loan, int64, error)
}
