package command_test

import (
	"context"
	"log/slog"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	commonerrors "github.com/wreckitral/pinjamean/internal/common/errors"
	"github.com/wreckitral/pinjamean/internal/identity/adapters"
	"github.com/wreckitral/pinjamean/internal/identity/app/command"
	"github.com/wreckitral/pinjamean/internal/identity/domain/account"
)

var discardLogger = slog.New(slog.DiscardHandler)

func TestSaveAccount_Success(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := adapters.NewMemoryAccountRepository()
	h := command.NewSaveAccountHandler(repo, discardLogger)

	cmd := command.SaveAccount{
		UUID:     uuid.NewString(),
		Email:    "udin@gmail.com",
		Password: "password123",
		Role:     account.RoleOfficer,
	}

	require.NoError(t, h.Handle(ctx, cmd))

	saved, err := repo.GetAccountByEmail(ctx, cmd.Email)
	require.NoError(t, err)
	require.NotNil(t, saved)
	require.Equal(t, cmd.UUID, saved.UUID())
	require.Equal(t, cmd.Email, saved.Email())
	require.Equal(t, account.RoleOfficer, saved.Role())
	require.NotEqual(t, cmd.Password, saved.PasswordHash(), "password must be hashed, never stored as-is")
	require.True(t, saved.VerifyPassword(cmd.Password))
}

func TestSaveAccount_MissingPassword(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := adapters.NewMemoryAccountRepository()
	h := command.NewSaveAccountHandler(repo, discardLogger)

	err := h.Handle(ctx, command.SaveAccount{
		UUID:  uuid.NewString(),
		Email: "udin@gmail.com",
		Role:  account.RoleOfficer,
	})
	require.Error(t, err)

	_, err = repo.GetAccountByEmail(ctx, "udin@gmail.com")
	require.NoError(t, err)
}

func TestSaveAccount_InvalidRole(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := adapters.NewMemoryAccountRepository()
	h := command.NewSaveAccountHandler(repo, discardLogger)

	err := h.Handle(ctx, command.SaveAccount{
		UUID:     uuid.NewString(),
		Email:    "udin@gmail.com",
		Password: "password123",
		Role:     account.Role("not-a-real-role"),
	})
	require.Error(t, err)

	saved, err := repo.GetAccountByEmail(ctx, "udin@gmail.com")
	require.NoError(t, err)
	require.Nil(t, saved, "an invalid account must never be persisted")
}

func TestSaveAccount_DuplicateEmail(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := adapters.NewMemoryAccountRepository()
	h := command.NewSaveAccountHandler(repo, discardLogger)

	email := "udin@gmail.com"
	require.NoError(t, h.Handle(ctx, command.SaveAccount{
		UUID:     uuid.NewString(),
		Email:    email,
		Password: "password123",
		Role:     account.RoleOfficer,
	}))

	err := h.Handle(ctx, command.SaveAccount{
		UUID:     uuid.NewString(),
		Email:    email,
		Password: "another-password",
		Role:     account.RoleCreditAnalyst,
	})

	require.Error(t, err)
	var slugErr commonerrors.SlugErrorer
	require.ErrorAs(t, err, &slugErr)
	require.Equal(t, "account-already-exists", slugErr.Slug())
	require.Equal(t, commonerrors.ErrorTypeIncorrectInput, slugErr.ErrorType())
}
