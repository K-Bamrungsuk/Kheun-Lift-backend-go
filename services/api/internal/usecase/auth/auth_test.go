package auth

import (
	"context"
	"crypto/sha256"
	"testing"
	"time"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"
	"kheun-Lift-backend-go/services/api/internal/domain/repository/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestLogin(t *testing.T) {
	storedHash := hashPassword("correct horse") // one slow hash, reused below
	user := entity.LoginUser{ID: 7, Username: "lifter", Email: "lifter@example.com"}

	tests := []struct {
		name        string
		findError   error
		password    string
		wantErr     error
		wantSession bool
	}{
		// Must match the wrong-password case: a different error would reveal which emails exist.
		{name: "unknown email", findError: errs.ErrUserNotFound, password: "correct horse", wantErr: errs.ErrInvalidCredentials},
		{name: "wrong password", password: "wrong", wantErr: errs.ErrInvalidCredentials},
		{name: "success", password: "correct horse", wantSession: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			userRepository := mocks.NewMockUserRepository(t)
			if test.findError != nil {
				userRepository.EXPECT().FindLoginUser(mock.Anything, user.Email).Return(entity.LoginUser{}, "", test.findError)
			} else {
				userRepository.EXPECT().FindLoginUser(mock.Anything, user.Email).Return(user, storedHash, nil)
			}

			var savedTokenHash [32]byte
			var savedExpiresAt time.Time
			sessionRepository := mocks.NewMockSessionRepository(t)
			if test.wantSession {
				sessionRepository.EXPECT().CreateSession(mock.Anything, mock.Anything, user.ID, mock.Anything).RunAndReturn(
					func(ctx context.Context, tokenHash [32]byte, userID int, expiresAt time.Time) error {
						savedTokenHash, savedExpiresAt = tokenHash, expiresAt
						return nil
					},
				)
			}

			result, err := New(nil, userRepository, sessionRepository, nil, nil, nil).Login(context.Background(), LoginInput{Email: user.Email, Password: test.password})

			assert.ErrorIs(t, err, test.wantErr)
			if test.wantSession {
				assert.Equal(t, user, result.User)
				assert.Equal(t, sha256.Sum256([]byte(result.Token)), savedTokenHash)
				assert.Equal(t, result.ExpiresAt, savedExpiresAt)
				assert.Equal(t, time.UTC, savedExpiresAt.Location())
				assert.WithinDuration(t, time.Now().Add(24*time.Hour), savedExpiresAt, time.Minute)
			}
		})
	}
}
