package user

import (
	"context"
	"errors"
	"testing"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"
	"kheun-Lift-backend-go/services/api/internal/domain/repository/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type fakeProfileImageStorage struct{ deleteErr error }

func (storage fakeProfileImageStorage) Put(context.Context, int, string, []byte) (string, error) {
	return "", nil
}

func (storage fakeProfileImageStorage) Delete(context.Context, int) error { return storage.deleteErr }

func TestDeleteAccount(t *testing.T) {
	t.Run("photo delete fails, account stays", func(t *testing.T) {
		storageErr := errors.New("r2 is down")
		// No Delete expectation: the mock fails the test if the account is deleted.
		userRepository := mocks.NewMockUserRepository(t)

		err := New(nil, userRepository, nil, nil, fakeProfileImageStorage{deleteErr: storageErr}).DeleteAccount(context.Background(), 9)

		assert.ErrorIs(t, err, storageErr)
	})

	t.Run("photo is gone, account is deleted", func(t *testing.T) {
		userRepository := mocks.NewMockUserRepository(t)
		userRepository.EXPECT().Delete(mock.Anything, 9).Return(nil)

		err := New(nil, userRepository, nil, nil, fakeProfileImageStorage{}).DeleteAccount(context.Background(), 9)

		assert.NoError(t, err)
	})
}

func TestUpdateWeightClass(t *testing.T) {
	male, female := "male", "female"
	weight := func(value float64) *float64 { return &value }

	tests := []struct {
		name        string
		oldWeight   *float64
		newWeight   *float64
		newGender   *string // nil = unchanged
		confirmed   bool
		wantErr     error
		wantRetired bool
	}{
		{name: "new class, confirmed", oldWeight: weight(74), newWeight: weight(80), confirmed: true, wantRetired: true},
		{name: "new class, not confirmed", oldWeight: weight(74), newWeight: weight(80), wantErr: errs.ErrWeightClassNotConfirmed},
		{name: "new gender, confirmed", oldWeight: weight(74), newWeight: weight(74), newGender: &female, confirmed: true, wantRetired: true},
		{name: "new gender, not confirmed", oldWeight: weight(74), newWeight: weight(74), newGender: &female, wantErr: errs.ErrWeightClassNotConfirmed},
		{name: "same class", oldWeight: weight(70), newWeight: weight(74)},
		{name: "first class", newWeight: weight(80)},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			transactor := mocks.NewMockTransactor(t)
			transactor.EXPECT().WithinTransaction(mock.Anything, mock.Anything).RunAndReturn(
				func(ctx context.Context, fn func(ctx context.Context) error) error { return fn(ctx) },
			)
			update := entity.UserUpdate{BodyWeight: test.newWeight, Gender: test.newGender}
			updated := entity.User{ID: 9, Gender: &male, BodyWeight: test.newWeight}
			if test.newGender != nil {
				updated.Gender = test.newGender
			}
			userRepository := mocks.NewMockUserRepository(t)
			userRepository.EXPECT().LockProfile(mock.Anything, 9).Return(test.oldWeight, &male, nil)
			userRepository.EXPECT().Update(mock.Anything, 9, update).Return(updated, nil)
			weightClassRepository := mocks.NewMockWeightClassRepository(t)
			weightClassRepository.EXPECT().FindByProfile(mock.Anything, mock.Anything, mock.Anything).RunAndReturn(
				func(_ context.Context, gender string, bodyWeight float64) (entity.WeightClass, error) {
					if gender == female {
						return entity.WeightClass{ID: 3}, nil
					}
					if bodyWeight <= 74 {
						return entity.WeightClass{ID: 1}, nil
					}
					return entity.WeightClass{ID: 2}, nil
				},
			)
			// Without this expectation the mock fails the test if lifts are retired.
			liftRepository := mocks.NewMockLiftRepository(t)
			if test.wantRetired {
				liftRepository.EXPECT().RetireByUser(mock.Anything, 9).Return(nil)
			}

			_, err := New(transactor, userRepository, liftRepository, weightClassRepository, nil).Update(context.Background(), 9, update, test.confirmed)

			assert.ErrorIs(t, err, test.wantErr)
		})
	}
}
