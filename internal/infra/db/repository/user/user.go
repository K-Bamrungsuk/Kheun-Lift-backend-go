package user

import (
	"context"
	"errors"

	"kheun-Lift-backend-go/internal/domain/entity"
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

func (store *Repository) CreateUser(ctx context.Context, username, email, passwordHash string) (entity.User, error) {
	var user entity.User
	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.CreateUser, username, email, passwordHash).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.ProfileImage,
		&user.BodyWeight,
		&user.Height,
		&user.Gender,
		&user.DateOfBirth,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if db.IsUniqueViolation(err) {
		return entity.User{}, errs.ErrUserAlreadyRegistered
	}
	return user, err
}

func (store *Repository) FindLoginUser(ctx context.Context, email string) (entity.LoginUser, string, error) {
	var user entity.LoginUser
	var passwordHash string
	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.FindLoginUser, email).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&passwordHash,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.LoginUser{}, "", errs.ErrUserNotFound
	}
	return user, passwordHash, err
}
