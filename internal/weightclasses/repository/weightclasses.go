package repository

import (
	"context"
	"errors"

	"kheun-Lift-backend-go/internal/infra/db/queries"
	"kheun-Lift-backend-go/internal/weightclasses/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func FindForUser(ctx context.Context, pool *pgxpool.Pool, gender *string, bodyWeight *float64) (*model.WeightClass, error) {
	if gender == nil || bodyWeight == nil {
		return nil, nil
	}
	var weightClass model.WeightClass
	err := pool.QueryRow(ctx, queries.FindUserWeightClass, *gender, *bodyWeight).Scan(
		&weightClass.ID, &weightClass.Gender, &weightClass.Name,
		&weightClass.MinWeight, &weightClass.MaxWeight,
		&weightClass.CreatedAt, &weightClass.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &weightClass, nil
}
