package user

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

var _ repository.UserRepository = (*Repository)(nil)

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// The receiver is named store because "repository" would shadow the imported domain package.
func (store *Repository) LockProfile(ctx context.Context, userID int) (*float64, *string, error) {
	var bodyWeight *float64
	var gender *string
	// shortcut: serialize Go creates per user; add a unique constraint before allowing other writers.
	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.LockLiftUser, userID).Scan(&bodyWeight, &gender)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, errs.ErrUserNotFound
	}
	return bodyWeight, gender, err
}
