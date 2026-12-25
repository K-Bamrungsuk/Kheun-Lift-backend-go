package registration

import (
	"context"
	"errors"

	"kheun-Lift-backend-go/services/api/internal/domain/errs"
	"kheun-Lift-backend-go/services/api/internal/domain/repository"
	"kheun-Lift-backend-go/services/api/internal/infra/db"
	"kheun-Lift-backend-go/services/api/internal/infra/db/queries"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

var _ repository.RegistrationRepository = (*Repository)(nil)

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// The receiver is named store because "repository" would shadow the imported domain package.
func (store *Repository) Request(ctx context.Context, email string, otpHash [32]byte) (bool, error) {
	result, err := db.Executor(ctx, store.pool).Exec(ctx, queries.RequestRegistration, email, otpHash[:])
	if err != nil {
		return false, err
	}
	return result.RowsAffected() == 1, nil
}

func (store *Repository) ConsumeAttempt(ctx context.Context, email string) ([32]byte, error) {
	var stored []byte
	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.ConsumeRegistrationAttempt, email).Scan(&stored)
	if errors.Is(err, pgx.ErrNoRows) {
		return [32]byte{}, errs.ErrSignupOTPInvalid
	}
	if err != nil {
		return [32]byte{}, err
	}

	var otpHash [32]byte
	if len(stored) != len(otpHash) {
		return [32]byte{}, errors.New("stored sign-up OTP hash must be 32 bytes")
	}
	copy(otpHash[:], stored)
	return otpHash, nil
}

func (store *Repository) Delete(ctx context.Context, email string, otpHash [32]byte) error {
	result, err := db.Executor(ctx, store.pool).Exec(ctx, queries.DeleteRegistration, email, otpHash[:])
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return errs.ErrSignupOTPInvalid
	}
	return nil
}
