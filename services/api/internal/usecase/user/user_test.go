package user

import (
	"context"
	"errors"
	"testing"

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

		err := New(userRepository, nil, fakeProfileImageStorage{deleteErr: storageErr}).DeleteAccount(context.Background(), 9)

		assert.ErrorIs(t, err, storageErr)
	})

	t.Run("photo is gone, account is deleted", func(t *testing.T) {
		userRepository := mocks.NewMockUserRepository(t)
		userRepository.EXPECT().Delete(mock.Anything, 9).Return(nil)

		err := New(userRepository, nil, fakeProfileImageStorage{}).DeleteAccount(context.Background(), 9)

		assert.NoError(t, err)
	})
}
