package adapters

import (
	"context"
	"sort"
	"sync"

	"github.com/wreckitral/pinjamean/internal/loans/domain/loan"
)

type MemoryLoanRepository struct {
	mu    sync.RWMutex
	loans map[string]loan.Loan
}

func NewMemoryLoanRepository() *MemoryLoanRepository {
	return &MemoryLoanRepository{
		loans: make(map[string]loan.Loan),
	}
}

func (r *MemoryLoanRepository) SaveLoan(ctx context.Context, l *loan.Loan) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.loans[l.UUID()] = *l
	return nil
}

func (r *MemoryLoanRepository) GetLoanByID(ctx context.Context, LoanUUID string) (*loan.Loan, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if l, exists := r.loans[LoanUUID]; exists {
		loanCopy := l
		return &loanCopy, nil
	}

	return nil, loan.ErrLoanNotFound
}

func (r *MemoryLoanRepository) GetPendingLoans(ctx context.Context, limit, offset int) ([]*loan.Loan, int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var pending []*loan.Loan
	for _, l := range r.loans {
		if l.Status() == loan.LoanStatusPending {
			loanCopy := l
			pending = append(pending, &loanCopy)
		}
	}

	sort.Slice(pending, func(i, j int) bool {
		if pending[i].CreatedAt().Equal(pending[j].CreatedAt()) {
			return pending[i].UUID() < pending[j].UUID()
		}
		return pending[i].CreatedAt().Before(pending[j].CreatedAt())
	})

	total := int64(len(pending))
	if offset >= len(pending) {
		return []*loan.Loan{}, total, nil
	}

	end := offset + limit
	if end > len(pending) {
		end = len(pending)
	}

	return pending[offset:end], total, nil
}

func (r *MemoryLoanRepository) GetLoansByOfficer(ctx context.Context, officerUUID string, status *loan.LoanStatus, limit, offset int) ([]*loan.Loan, int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var matching []*loan.Loan
	for _, l := range r.loans {
		if l.OfficerUUID() != officerUUID {
			continue
		}
		if status != nil && *status != "" && l.Status() != *status {
			continue
		}
		loanCopy := l
		matching = append(matching, &loanCopy)
	}

	sort.Slice(matching, func(i, j int) bool {
		if matching[i].CreatedAt().Equal(matching[j].CreatedAt()) {
			return matching[i].UUID() < matching[j].UUID()
		}
		return matching[i].CreatedAt().After(matching[j].CreatedAt())
	})

	total := int64(len(matching))
	if offset >= len(matching) {
		return []*loan.Loan{}, total, nil
	}

	end := offset + limit
	if end > len(matching) {
		end = len(matching)
	}

	return matching[offset:end], total, nil
}
