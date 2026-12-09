package lift_test

import (
	"context"
	"testing"

	"kheun-Lift-backend-go/internal/domain/entity"
	"kheun-Lift-backend-go/internal/domain/errs"
	"kheun-Lift-backend-go/internal/domain/repository/mocks"
	liftusecase "kheun-Lift-backend-go/internal/usecase/lift"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreate(t *testing.T) {
	bodyWeight := 80.5
	gender := "male"
	input := liftusecase.CreateInput{ExerciseID: 1, Weight: 100, Reps: 5}

	tests := []struct {
		name       string
		bodyWeight *float64
		duplicate  bool
		classErr   error
		wantErr    error
		wantInsert bool
	}{
		{name: "success", bodyWeight: &bodyWeight, wantInsert: true},
		{name: "profile incomplete", wantErr: errs.ErrProfileIncomplete},
		{name: "duplicate", bodyWeight: &bodyWeight, duplicate: true, wantErr: errs.ErrLiftDuplicate},
		{name: "weight class not found", bodyWeight: &bodyWeight, classErr: errs.ErrWeightClassNotFound, wantErr: errs.ErrWeightClassNotFound},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			transactor := mocks.NewMockTransactor(t)
			transactor.EXPECT().WithinTransaction(mock.Anything, mock.Anything).RunAndReturn(
				func(ctx context.Context, fn func(ctx context.Context) error) error { return fn(ctx) },
			)
			userRepository := mocks.NewMockUserRepository(t)
			userRepository.EXPECT().LockProfile(mock.Anything, 7).Return(test.bodyWeight, &gender, nil)
			exerciseRepository := mocks.NewMockExerciseRepository(t)
			liftRepository := mocks.NewMockLiftRepository(t)
			weightClassRepository := mocks.NewMockWeightClassRepository(t)

			if test.bodyWeight != nil {
				exerciseRepository.EXPECT().Exists(mock.Anything, int32(1)).Return(true, nil)
				liftRepository.EXPECT().Exists(mock.Anything, 7, int32(1), 100.0, int32(5)).Return(test.duplicate, nil)
			}
			if test.bodyWeight != nil && !test.duplicate {
				weightClassRepository.EXPECT().FindIDByProfile(mock.Anything, gender, bodyWeight).Return(3, test.classErr)
			}
			if test.wantInsert {
				liftRepository.EXPECT().Insert(mock.Anything, entity.LiftRecord{
					UserID: 7, ExerciseID: 1, WeightClassID: 3, Weight: 100, Reps: 5, BodyWeight: &bodyWeight,
				}).Return(entity.LiftRecord{ID: 9}, nil)
			}

			usecase := liftusecase.New(transactor, liftRepository, userRepository, exerciseRepository, weightClassRepository)
			record, err := usecase.Create(context.Background(), 7, input)

			assert.ErrorIs(t, err, test.wantErr)
			if test.wantInsert {
				assert.Equal(t, 9, record.ID)
			}
		})
	}
}
