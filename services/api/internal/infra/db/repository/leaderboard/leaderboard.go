package leaderboard

import (
	"context"
	"errors"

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

var _ repository.LeaderboardRepository = (*Repository)(nil)

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (store *Repository) List(ctx context.Context, exerciseID int32, weightClassID *int32, gender *string, page int32, userID int) (entries []entity.LeaderboardEntry, standing entity.Standing, err error) {
	// One batch, so the page waits for one database round trip.
	batch := &pgx.Batch{}
	batch.Queue(queries.ListLeaderboard, exerciseID, weightClassID, gender, page).Query(func(rows pgx.Rows) error {
		entries, err = pgx.CollectRows(rows, pgx.RowTo[entity.LeaderboardEntry])
		return err
	})
	batch.Queue(queries.LeaderboardStandings, exerciseID, weightClassID, gender, userID).QueryRow(func(row pgx.Row) error {
		return row.Scan(&standing)
	})
	err = db.Executor(ctx, store.pool).SendBatch(ctx, batch).Close()
	// Standings has one row per exercise, so no row means no such exercise.
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.Standing{}, errs.ErrExerciseNotFound
	}
	return entries, standing, err
}

// Standings returns one row per exercise (all exercises when exerciseID is nil) with the user's place on that board.
func (store *Repository) Standings(ctx context.Context, exerciseID *int32, weightClassID *int32, gender *string, userID int) ([]entity.Standing, error) {
	rows, err := db.Executor(ctx, store.pool).Query(ctx, queries.LeaderboardStandings, exerciseID, weightClassID, gender, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[entity.Standing])
}
