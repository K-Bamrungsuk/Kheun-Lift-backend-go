package repository

import (
	"context"

	"kheun-Lift-backend-go/internal/domain/entity"
)

type WeightClassRepository interface {
	List(ctx context.Context, gender string) ([]entity.WeightClass, error)
}
