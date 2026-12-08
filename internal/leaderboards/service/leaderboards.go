package service

import (
	"context"
	"errors"

	"kheun-Lift-backend-go/internal/leaderboards/model"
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

func Random(ctx context.Context, pool *pgxpool.Pool) ([]model.RandomLeaderboard, error) {
	pairs, err := repository.RandomPairs(ctx, pool)
	if err != nil {
		return nil, err
	}

	results := make([]model.RandomLeaderboard, 0, len(pairs))
	for _, r := range pairs {
		r.Leaderboards, err = repository.List(ctx, pool, r.ExerciseID, &r.WeightClassID, nil)
		if err != nil {
			return nil, err
		}
		r.Leaderboards = r.Leaderboards[:min(5, len(r.Leaderboards))]
		if len(r.Leaderboards) > 0 {
			results = append(results, r)
		}
	}
	return results, nil
}
