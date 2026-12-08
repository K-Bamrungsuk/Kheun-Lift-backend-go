package repository

import (
	"context"

	"kheun-Lift-backend-go/internal/leaderboards/model"
	"kheun-Lift-backend-go/internal/queries"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func ExerciseExists(ctx context.Context, pool *pgxpool.Pool, exerciseID int32) (bool, error) {
	var exists bool
	err := pool.QueryRow(ctx, queries.LiftExerciseExists, exerciseID).Scan(&exists)
	return exists, err
}

// WeightClassGender returns the raw pgx error; pgx.ErrNoRows means the class does not exist.
func WeightClassGender(ctx context.Context, pool *pgxpool.Pool, weightClassID int32) (string, error) {
	var gender string
	err := pool.QueryRow(ctx, queries.LeaderboardWeightClassGender, weightClassID).Scan(&gender)
	return gender, err
}

func List(ctx context.Context, pool *pgxpool.Pool, exerciseID int32, weightClassID *int32, gender *string) ([]model.LeaderboardEntry, error) {
	rows, err := pool.Query(ctx, queries.ListLeaderboard, exerciseID, weightClassID, gender)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[model.LeaderboardEntry])
}

// Standings returns one row per exercise (all exercises when exerciseID is nil) with the user's place on that board.
func Standings(ctx context.Context, pool *pgxpool.Pool, exerciseID *int32, weightClassID *int32, gender *string, userID int) ([]model.Standing, error) {
	rows, err := pool.Query(ctx, queries.LeaderboardStandings, exerciseID, weightClassID, gender, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[model.Standing])
}

func RandomPairs(ctx context.Context, pool *pgxpool.Pool) ([]model.RandomLeaderboard, error) {
	rows, err := pool.Query(ctx, queries.RandomLeaderboardPairs)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.RandomLeaderboard, error) {
		var r model.RandomLeaderboard
		err := row.Scan(&r.ExerciseID, &r.WeightClassID)
		return r, err
	})
}
