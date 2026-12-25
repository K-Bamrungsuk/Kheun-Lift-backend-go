package repository

import (
	"context"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
)

type LeaderboardRepository interface {
	List(ctx context.Context, exerciseID int32, weightClassID *int32, gender *string, page int32) ([]entity.LeaderboardEntry, error)
	Standings(ctx context.Context, exerciseID *int32, weightClassID *int32, gender *string, userID int) ([]entity.Standing, error)
}
