package adapters

import (
	"context"
	"sync"

	"github.com/wreckitral/pinjamean/internal/identity/domain/account"
)

type MemoryAccountRepository struct {
	mu       sync.RWMutex
	accounts map[string]account.Account
}

func NewMemoryAccountRepository() *MemoryAccountRepository {
	return &MemoryAccountRepository{
		accounts: make(map[string]account.Account),
	}
}

func (r *MemoryAccountRepository) SaveAccount(ctx context.Context, a *account.Account) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.accounts[a.Email()] = *a
	return nil
}

func (r *MemoryAccountRepository) GetAccountByEmail(ctx context.Context, email string) (*account.Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if a, exists := r.accounts[email]; exists {
		accountCopy := a
		return &accountCopy, nil
	}

	return nil, nil
}
