package auth

import (
	"context"
	"crypto/sha256"
	"regexp"
	"testing"

	"kheun-Lift-backend-go/internal/domain/errs"
	"kheun-Lift-backend-go/internal/domain/repository/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type fakeMailer struct{ codes []string }

func (mailer *fakeMailer) SendSignupCode(ctx context.Context, to, code string) error {
	mailer.codes = append(mailer.codes, code)
	return nil
}

func (mailer *fakeMailer) SendPasswordReset(ctx context.Context, to, code string) error {
	mailer.codes = append(mailer.codes, code)
	return nil
}

func TestForgotPassword(t *testing.T) {
	tests := []struct {
		name     string
		sent     bool
		wantMail bool
	}{
		// Unknown email, cooldown and daily cap all come back as sent=false and must look the same.
		{name: "not sent", sent: false},
		{name: "sent", sent: true, wantMail: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var savedHash [32]byte
			passwordResetRepository := mocks.NewMockPasswordResetRepository(t)
			passwordResetRepository.EXPECT().Request(mock.Anything, "lifter@example.com", mock.Anything).RunAndReturn(
				func(ctx context.Context, email string, codeHash [32]byte) (bool, error) {
					savedHash = codeHash
					return test.sent, nil
				},
			)
			mailer := &fakeMailer{}

			err := New(nil, nil, nil, nil, passwordResetRepository, mailer).ForgotPassword(context.Background(), "lifter@example.com")

			assert.NoError(t, err)
			if !test.wantMail {
				assert.Empty(t, mailer.codes)
				return
			}
			if assert.Len(t, mailer.codes, 1) {
				assert.Regexp(t, regexp.MustCompile(`^\d{6}$`), mailer.codes[0])
				assert.Equal(t, sha256.Sum256([]byte(mailer.codes[0])), savedHash)
			}
		})
	}
}

func TestResetPassword(t *testing.T) {
	const userID = 7
	storedHash := sha256.Sum256([]byte("123456"))

	tests := []struct {
		name        string
		consumeErr  error
		code        string
		deleteErr   error
		wantErr     error
		wantUpdated bool
	}{
		{name: "no usable code", consumeErr: errs.ErrResetCodeInvalid, code: "123456", wantErr: errs.ErrResetCodeInvalid},
		{name: "wrong code", code: "000000", wantErr: errs.ErrResetCodeInvalid},
		// Another request already used the code: nothing may change.
		{name: "replay", code: "123456", deleteErr: errs.ErrResetCodeInvalid, wantErr: errs.ErrResetCodeInvalid},
		{name: "success", code: "123456", wantUpdated: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			passwordResetRepository := mocks.NewMockPasswordResetRepository(t)
			passwordResetRepository.EXPECT().ConsumeAttempt(mock.Anything, "lifter@example.com").Return(userID, storedHash, test.consumeErr)

			var calls []string
			transactor := mocks.NewMockTransactor(t)
			userRepository := mocks.NewMockUserRepository(t)
			sessionRepository := mocks.NewMockSessionRepository(t)
			if test.consumeErr == nil && test.code == "123456" {
				transactor.EXPECT().WithinTransaction(mock.Anything, mock.Anything).RunAndReturn(
					func(ctx context.Context, fn func(ctx context.Context) error) error { return fn(ctx) },
				)
				passwordResetRepository.EXPECT().Delete(mock.Anything, userID, storedHash).RunAndReturn(
					func(ctx context.Context, userID int, codeHash [32]byte) error {
						calls = append(calls, "delete")
						return test.deleteErr
					},
				)
			}
			if test.wantUpdated {
				userRepository.EXPECT().UpdatePassword(mock.Anything, userID, mock.Anything).RunAndReturn(
					func(ctx context.Context, userID int, passwordHash string) error {
						calls = append(calls, "update")
						return nil
					},
				)
				sessionRepository.EXPECT().DeleteByUser(mock.Anything, userID).RunAndReturn(
					func(ctx context.Context, userID int) error {
						calls = append(calls, "sessions")
						return nil
					},
				)
			}

			err := New(transactor, userRepository, sessionRepository, nil, passwordResetRepository, &fakeMailer{}).
				ResetPassword(context.Background(), "lifter@example.com", test.code, "new password")

			assert.ErrorIs(t, err, test.wantErr)
			if test.wantUpdated {
				assert.Equal(t, []string{"delete", "update", "sessions"}, calls)
			}
		})
	}
}
