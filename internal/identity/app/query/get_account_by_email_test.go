package query_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	commonerrors "github.com/wreckitral/pinjamean/internal/common/errors"
	"github.com/wreckitral/pinjamean/internal/identity/adapters"
	"github.com/wreckitral/pinjamean/internal/identity/app/query"
	"github.com/wreckitral/pinjamean/internal/identity/domain/account"
)

func TestGetAccountByEmail_Found(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := adapters.NewMemoryAccountRepository()
	h := query.NewGetAccountByEmailHandler(repo, discardLogger)

	id := seedAccount(t, repo, "udin@gmail.com", "password123", account.RoleOfficer)

	view, err := h.Handle(ctx, query.GetAccountByEmail{Email: "udin@gmail.com"})
	require.NoError(t, err)
	require.Equal(t, id, view.UUID)
	require.Equal(t, "udin@gmail.com", view.Email)
	require.Equal(t, account.RoleOfficer, view.Role)
}

func TestGetAccountByEmail_NotFound(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := adapters.NewMemoryAccountRepository()
	h := query.NewGetAccountByEmailHandler(repo, discardLogger)

	_, err := h.Handle(ctx, query.GetAccountByEmail{Email: "ghost@gmail.com"})
	require.Error(t, err)

	var slugErr commonerrors.SlugErrorer
	require.ErrorAs(t, err, &slugErr)
	require.Equal(t, commonerrors.ErrorTypeNotFound, slugErr.ErrorType())
}
