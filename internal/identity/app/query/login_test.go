package query_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/wreckitral/pinjamean/internal/common/auth"
	commonerrors "github.com/wreckitral/pinjamean/internal/common/errors"
	"github.com/wreckitral/pinjamean/internal/identity/adapters"
	"github.com/wreckitral/pinjamean/internal/identity/app/query"
	"github.com/wreckitral/pinjamean/internal/identity/domain/account"
)

var testSecret = []byte("super-secret-key-for-test-32bytes!")

func TestLogin_Success(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := adapters.NewMemoryAccountRepository()
	h := query.NewLoginHandler(repo, testSecret, discardLogger)

	id := seedAccount(t, repo, "udin@gmail.com", "password123", account.RoleOfficer)

	view, err := h.Handle(ctx, query.Login{Email: "udin@gmail.com", Password: "password123"})
	require.NoError(t, err)
	require.NotEmpty(t, view.Token)

	claims, err := auth.VerifyJWT(view.Token, testSecret)
	require.NoError(t, err)
	require.Equal(t, id, claims.AccountUUID)
	require.Equal(t, string(account.RoleOfficer), claims.Role)
}

func TestLogin_WrongPassword(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := adapters.NewMemoryAccountRepository()
	h := query.NewLoginHandler(repo, testSecret, discardLogger)

	seedAccount(t, repo, "udin@gmail.com", "password123", account.RoleOfficer)

	_, err := h.Handle(ctx, query.Login{Email: "udin@gmail.com", Password: "wrong-password"})
	require.Error(t, err)

	var slugErr commonerrors.SlugErrorer
	require.ErrorAs(t, err, &slugErr)
	require.Equal(t, "invalid-credentials", slugErr.Slug())
	require.Equal(t, commonerrors.ErrorTypeIncorrectInput, slugErr.ErrorType())
}

func TestLogin_UnknownEmail(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := adapters.NewMemoryAccountRepository()
	h := query.NewLoginHandler(repo, testSecret, discardLogger)

	_, err := h.Handle(ctx, query.Login{Email: "ghost@gmail.com", Password: "password123"})
	require.Error(t, err)

	var slugErr commonerrors.SlugErrorer
	require.ErrorAs(t, err, &slugErr)
	require.Equal(t, "invalid-credentials", slugErr.Slug())
}
