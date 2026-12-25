package leaderboard

import (
	"context"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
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

// The receiver is named store because "repository" would shadow the imported domain package.
func (store *Repository) List(ctx context.Context, exerciseID int32, weightClassID *int32, gender *string, page int32) ([]entity.LeaderboardEntry, error) {
	rows, err := db.Executor(ctx, store.pool).Query(ctx, queries.ListLeaderboard, exerciseID, weightClassID, gender, page)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[entity.LeaderboardEntry])
}

// Standings returns one row per exercise (all exercises when exerciseID is nil) with the user's place on that board.
func (store *Repository) Standings(ctx context.Context, exerciseID *int32, weightClassID *int32, gender *string, userID int) ([]entity.Standing, error) {
	rows, err := db.Executor(ctx, store.pool).Query(ctx, queries.LeaderboardStandings, exerciseID, weightClassID, gender, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[entity.Standing])
}
