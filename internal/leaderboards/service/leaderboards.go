package service

import (
	"context"
	"errors"

	"kheun-Lift-backend-go/internal/leaderboards/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrExerciseNotFound    = errors.New("Exercise not found")
	ErrWeightClassNotFound = errors.New("Weight Class not found")
	ErrWeightClassGender   = errors.New("Weight class does not match gender")
)

func ValidateFilters(ctx context.Context, pool *pgxpool.Pool, exerciseID int32, weightClassID *int32, gender *string) error {
	exists, err := repository.ExerciseExists(ctx, pool, exerciseID)
	if err != nil {
		return err
	}
	if !exists {
		return ErrExerciseNotFound
	}
	if weightClassID == nil {
		return nil
	}

	classGender, err := repository.WeightClassGender(ctx, pool, *weightClassID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrWeightClassNotFound
	}
	if err != nil {
		return err
	}
	if gender != nil && *gender != classGender {
		return ErrWeightClassGender
	}
	return nil
}
