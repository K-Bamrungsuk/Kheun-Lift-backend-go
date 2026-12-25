package session

import (
	"context"
	"errors"
	"time"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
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

var _ repository.SessionRepository = (*Repository)(nil)

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// The receiver is named store because "repository" would shadow the imported domain package.
func (store *Repository) CreateSession(ctx context.Context, tokenHash [32]byte, userID int, expiresAt time.Time) error {
	_, err := db.Executor(ctx, store.pool).Exec(ctx, queries.CreateSession, tokenHash[:], userID, expiresAt)
	return err
}

func (store *Repository) FindSession(ctx context.Context, tokenHash [32]byte) (entity.Session, error) {
	session := entity.Session{TokenHash: tokenHash}
	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.FindSessionUser, tokenHash[:]).Scan(
		&session.User.ID,
		&session.User.Username,
		&session.User.Email,
		&session.User.Role,
		&session.User.ProfileImage,
		&session.User.BodyWeight,
		&session.User.Height,
		&session.User.Gender,
		&session.User.DateOfBirth,
		&session.User.CreatedAt,
		&session.User.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Session{}, errs.ErrSessionNotFound
	}
	return session, err
}

func (store *Repository) DeleteSession(ctx context.Context, tokenHash [32]byte) error {
	_, err := db.Executor(ctx, store.pool).Exec(ctx, queries.DeleteSession, tokenHash[:])
	return err
}

func (store *Repository) DeleteByUser(ctx context.Context, userID int) error {
	_, err := db.Executor(ctx, store.pool).Exec(ctx, queries.DeleteSessionsByUser, userID)
	return err
}
