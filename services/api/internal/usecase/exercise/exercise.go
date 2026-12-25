package exercise

import (
	"context"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	"kheun-Lift-backend-go/services/api/internal/domain/repository"
)

type Usecase struct {
	exerciseRepository repository.ExerciseRepository
}

func New(exerciseRepository repository.ExerciseRepository) *Usecase {
	return &Usecase{exerciseRepository: exerciseRepository}
}

func (usecase *Usecase) List(ctx context.Context) ([]entity.Exercise, error) {
	return usecase.exerciseRepository.List(ctx)
}

func (usecase *Usecase) GetByID(ctx context.Context, id int32) (entity.Exercise, error) {
	return usecase.exerciseRepository.GetByID(ctx, id)
}
