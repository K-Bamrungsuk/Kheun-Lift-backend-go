package achievement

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

var _ repository.AchievementRepository = (*Repository)(nil)

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (store *Repository) ListRules(ctx context.Context) ([]entity.AchievementRule, error) {
	rows, _ := db.Executor(ctx, store.pool).Query(ctx, queries.ListAchievementRules) // CollectRows returns this error too
	return pgx.CollectRows(rows, pgx.RowToStructByPos[entity.AchievementRule])
}

func (store *Repository) ListByUser(ctx context.Context, userID int) ([]entity.Achievement, error) {
	rows, _ := db.Executor(ctx, store.pool).Query(ctx, queries.ListAchievementsByUser, userID) // CollectRows returns this error too
	return pgx.CollectRows(rows, pgx.RowToStructByPos[entity.Achievement])
}

func (store *Repository) UpdateShown(ctx context.Context, userID int, achievementIDs []int) error {
	_, err := db.Executor(ctx, store.pool).Exec(ctx, queries.UpdateShownAchievements, userID, achievementIDs)
	return err
}

func (store *Repository) Unlock(ctx context.Context, userID int, achievementIDs []int) error {
	_, err := db.Executor(ctx, store.pool).Exec(ctx, queries.UnlockAchievements, userID, achievementIDs)
	return err
}
