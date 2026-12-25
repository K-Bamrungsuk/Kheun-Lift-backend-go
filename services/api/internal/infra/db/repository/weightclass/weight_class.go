package weightclass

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

var _ repository.WeightClassRepository = (*Repository)(nil)

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// The receiver is named store because "repository" would shadow the imported domain package.
func (store *Repository) List(ctx context.Context, gender string) ([]entity.WeightClass, error) {
	rows, err := db.Executor(ctx, store.pool).Query(ctx, queries.ListWeightClasses, gender)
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

func (store *Repository) FindIDByProfile(ctx context.Context, gender string, bodyWeight float64) (int, error) {
	var id int
	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.FindWeightClassIDByProfile, gender, bodyWeight).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, errs.ErrWeightClassNotFound
	}
	return id, err
}

func (store *Repository) FindGenderByID(ctx context.Context, id int32) (string, error) {
	var gender string
	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.FindWeightClassGender, id).Scan(&gender)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errs.ErrWeightClassNotFound
	}
	return gender, err
}

func (store *Repository) FindByProfile(ctx context.Context, gender string, bodyWeight float64) (entity.WeightClass, error) {
	var weightClass entity.WeightClass
	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.FindUserWeightClass, gender, bodyWeight).Scan(
		&weightClass.ID,
		&weightClass.Gender,
		&weightClass.Name,
		&weightClass.MinWeight,
		&weightClass.MaxWeight,
		&weightClass.CreatedAt,
		&weightClass.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.WeightClass{}, errs.ErrWeightClassNotFound
	}
	return weightClass, err
}
