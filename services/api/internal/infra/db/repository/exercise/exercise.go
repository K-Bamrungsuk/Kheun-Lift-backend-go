package exercise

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

var _ repository.ExerciseRepository = (*Repository)(nil)

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// The receiver is named store because "repository" would shadow the imported domain package.
func (store *Repository) List(ctx context.Context) ([]entity.Exercise, error) {
	rows, err := db.Executor(ctx, store.pool).Query(ctx, queries.ListExercises)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	exercises := make([]entity.Exercise, 0)

	for rows.Next() {
		var exercise entity.Exercise

		if err := rows.Scan(
			&exercise.ID,
			&exercise.Name,
			&exercise.Description,
		); err != nil {
			return nil, err
		}

		exercises = append(exercises, exercise)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return exercises, nil
}

func (store *Repository) GetByID(ctx context.Context, id int32) (entity.Exercise, error) {
	var exercise entity.Exercise

	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.GetExerciseByID, id).Scan(
		&exercise.ID,
		&exercise.Name,
		&exercise.Description,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Exercise{}, errs.ErrExerciseNotFound
	}

	return exercise, err
}

func (store *Repository) Exists(ctx context.Context, id int32) (bool, error) {
	var exists bool
	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.ExerciseExists, id).Scan(&exists)
	return exists, err
}
