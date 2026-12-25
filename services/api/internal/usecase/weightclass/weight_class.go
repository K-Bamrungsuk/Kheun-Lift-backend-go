package weightclass

import (
	"context"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	"kheun-Lift-backend-go/services/api/internal/domain/repository"
)

type Usecase struct {
	weightClassRepository repository.WeightClassRepository
}

func New(weightClassRepository repository.WeightClassRepository) *Usecase {
	return &Usecase{weightClassRepository: weightClassRepository}
}

func (usecase *Usecase) List(ctx context.Context, gender string) ([]entity.WeightClass, error) {
	return usecase.weightClassRepository.List(ctx, gender)
}
