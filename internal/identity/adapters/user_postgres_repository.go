package adapters

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/wreckitral/pinjamean/internal/identity/adapters/sqlcgen"
	"github.com/wreckitral/pinjamean/internal/identity/domain/account"
)

type PostgresUserRepository struct {
	q *sqlcgen.Queries
}

func NewPostgresUserRepository(db *pgxpool.Pool) *PostgresUserRepository {
	return &PostgresUserRepository{
		q: sqlcgen.New(db),
	}
}

func (r *PostgresUserRepository) SaveAccount(ctx context.Context, a *account.Account) error {
	userUUID, err := uuid.Parse(a.UUID())
	if err != nil {
		return fmt.Errorf("invalid user UUID %q: %w", a.UUID(), err)
	}

	return r.q.SaveAccount(ctx, sqlcgen.SaveAccountParams{
		Uuid:           userUUID,
		Email:          a.Email(),
		Passwordhashed: a.PasswordHash(),
		Role:           string(a.Role()),
		CreatedAt:      pgtype.Timestamptz{Time: time.Now(), Valid: true},
		UpdatedAt:      pgtype.Timestamptz{Time: time.Now(), Valid: true},
	})
}

func (r *PostgresUserRepository) GetAccountByEmail(ctx context.Context, email string) (*account.Account, error) {
	row, err := r.q.GetAccountByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return account.NewAccount(row.Uuid.String(), row.Email, row.Passwordhashed, account.Role(row.Role))
}
