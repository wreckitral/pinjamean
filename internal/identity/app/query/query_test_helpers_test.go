package query_test

import (
	"context"
	"log/slog"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/wreckitral/pinjamean/internal/identity/adapters"
	"github.com/wreckitral/pinjamean/internal/identity/domain/account"
	"golang.org/x/crypto/bcrypt"
)

var discardLogger = slog.New(slog.DiscardHandler)

func seedAccount(t *testing.T, repo *adapters.MemoryAccountRepository, email, password string, role account.Role) string {
	t.Helper()

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	require.NoError(t, err)

	id := uuid.NewString()
	a, err := account.NewAccount(id, email, string(passwordHash), role)
	require.NoError(t, err)
	require.NoError(t, repo.SaveAccount(context.Background(), a))

	return id
}
