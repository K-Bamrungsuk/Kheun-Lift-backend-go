package repository

import (
	"context"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
)

type LeaderboardRepository interface {
	// List returns one page and the user's standing on the whole board; errs.ErrExerciseNotFound when there is no such exercise.
	// The standing has no weight class when weightClassID does not exist.
	List(ctx context.Context, exerciseID int32, weightClassID *int32, gender *string, page int32, userID int) (entries []entity.LeaderboardEntry, standing entity.Standing, err error)
	Standings(ctx context.Context, exerciseID *int32, weightClassID *int32, gender *string, userID int) ([]entity.Standing, error)
}
