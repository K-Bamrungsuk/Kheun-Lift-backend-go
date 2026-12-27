package weightclass

import (
	"context"
	"errors"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"
	"kheun-Lift-backend-go/services/api/internal/domain/repository"
)

type Usecase struct {
	weightClassRepository repository.WeightClassRepository
}

func New(weightClassRepository repository.WeightClassRepository) *Usecase {
	return &Usecase{weightClassRepository: weightClassRepository}
}

// List returns every class of a gender, or only the one that fits bodyWeight when it is given.
func (usecase *Usecase) List(ctx context.Context, gender string, bodyWeight *float64) ([]entity.WeightClass, error) {
	if bodyWeight == nil {
		return usecase.weightClassRepository.List(ctx, gender)
	}
	weightClass, err := usecase.weightClassRepository.FindByProfile(ctx, gender, *bodyWeight)
	if errors.Is(err, errs.ErrWeightClassNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return []entity.WeightClass{weightClass}, nil
}
