package repository

import (
	"context"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
)

type WeightClassRepository interface {
	List(ctx context.Context, gender string) ([]entity.WeightClass, error)
	FindIDByProfile(ctx context.Context, gender string, bodyWeight float64) (int, error)
	FindByProfile(ctx context.Context, gender string, bodyWeight float64) (entity.WeightClass, error)
	FindGenderByID(ctx context.Context, id int32) (string, error)
}
