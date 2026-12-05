package repository

import (
	"context"
	"encoding/json"
	"errors"

	"kheun-Lift-backend-go/internal/leaderboards/model"
	"kheun-Lift-backend-go/internal/queries"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrExerciseNotFound    = errors.New("Exercise not found")
	ErrWeightClassNotFound = errors.New("Weight Class not found")
	ErrWeightClassGender   = errors.New("Weight class does not match gender")
)

func ValidateFilters(ctx context.Context, pool *pgxpool.Pool, exerciseID int32, weightClassID *int32, gender *string) error {
	var exists bool
	if err := pool.QueryRow(ctx, queries.LiftExerciseExists, exerciseID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrExerciseNotFound
	}
	if weightClassID == nil {
		return nil
	}

	var classGender string
	err := pool.QueryRow(ctx, queries.LeaderboardWeightClassGender, *weightClassID).Scan(&classGender)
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

func List(ctx context.Context, pool *pgxpool.Pool, exerciseID int32, weightClassID *int32, gender *string) ([]json.RawMessage, error) {
	rows, err := pool.Query(ctx, queries.ListLeaderboard, exerciseID, weightClassID, gender)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[json.RawMessage])
}

func Random(ctx context.Context, pool *pgxpool.Pool) ([]model.RandomLeaderboard, error) {
	rows, err := pool.Query(ctx, queries.RandomLeaderboardPairs)
	if err != nil {
		return nil, err
	}
	pairs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.RandomLeaderboard, error) {
		var r model.RandomLeaderboard
		err := row.Scan(&r.ExerciseID, &r.WeightClassID)
		return r, err
	})
	if err != nil {
		return nil, err
	}

	results := make([]model.RandomLeaderboard, 0, len(pairs))
	for _, r := range pairs {
		r.Leaderboards, err = List(ctx, pool, r.ExerciseID, &r.WeightClassID, nil)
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
