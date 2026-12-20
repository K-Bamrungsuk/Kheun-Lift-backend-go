package passwordreset

import (
	"context"
	"errors"

	"kheun-Lift-backend-go/internal/domain/errs"
	"kheun-Lift-backend-go/internal/domain/repository"
	"kheun-Lift-backend-go/internal/infra/db"
	"kheun-Lift-backend-go/internal/infra/db/queries"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

var _ repository.PasswordResetRepository = (*Repository)(nil)

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// The receiver is named store because "repository" would shadow the imported domain package.
func (store *Repository) Request(ctx context.Context, email string, codeHash [32]byte) (bool, error) {
	result, err := db.Executor(ctx, store.pool).Exec(ctx, queries.RequestPasswordReset, email, codeHash[:])
	if err != nil {
		return false, err
	}
	return result.RowsAffected() == 1, nil
}

func (store *Repository) ConsumeAttempt(ctx context.Context, email string) (int, [32]byte, error) {
	var userID int
	var stored []byte
	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.ConsumeResetAttempt, email).Scan(&userID, &stored)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, [32]byte{}, errs.ErrResetCodeInvalid
	}
	if err != nil {
		return 0, [32]byte{}, err
	}

	var codeHash [32]byte
	if len(stored) != len(codeHash) {
		return 0, [32]byte{}, errors.New("stored reset code hash must be 32 bytes")
	}
	copy(codeHash[:], stored)
	return userID, codeHash, nil
}

func (store *Repository) Delete(ctx context.Context, userID int, codeHash [32]byte) error {
	result, err := db.Executor(ctx, store.pool).Exec(ctx, queries.DeletePasswordReset, userID, codeHash[:])
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return errs.ErrResetCodeInvalid
	}
	return nil
}
