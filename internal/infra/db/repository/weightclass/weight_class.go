package weightclass

import (
	"context"

	"kheun-Lift-backend-go/internal/domain/entity"
	"kheun-Lift-backend-go/internal/domain/repository"
	"kheun-Lift-backend-go/internal/infra/db/queries"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

var _ repository.WeightClassRepository = (*Repository)(nil)

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// The receiver is named store because "repository" would shadow the imported domain package.
func (store *Repository) List(ctx context.Context, gender string) ([]entity.WeightClass, error) {
	rows, err := store.pool.Query(ctx, queries.ListWeightClasses, gender)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	weightClasses := make([]entity.WeightClass, 0)

	for rows.Next() {
		var weightClass entity.WeightClass

		if err := rows.Scan(
			&weightClass.ID,
			&weightClass.Gender,
			&weightClass.Name,
			&weightClass.MinWeight,
			&weightClass.MaxWeight,
			&weightClass.CreatedAt,
			&weightClass.UpdatedAt,
		); err != nil {
			return nil, err
		}

		weightClasses = append(weightClasses, weightClass)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return weightClasses, nil
}
