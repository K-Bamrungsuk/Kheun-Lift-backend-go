package repository

import (
	"context"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
)

type ExerciseRepository interface {
	List(ctx context.Context) ([]entity.Exercise, error)
	GetByID(ctx context.Context, id int32) (entity.Exercise, error)
	Exists(ctx context.Context, id int32) (bool, error)
}
