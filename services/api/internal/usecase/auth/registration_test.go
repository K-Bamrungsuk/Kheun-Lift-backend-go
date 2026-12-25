package auth

import (
	"context"
	"crypto/sha256"
	"regexp"
	"testing"
	"time"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"
	"kheun-Lift-backend-go/services/api/internal/domain/repository/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Also covers ForgotPassword: both only call sendOTP.
func TestRegister(t *testing.T) {
	tests := []struct {
		name     string
		sent     bool
		wantMail bool
	}{
		// Registered email, cooldown and daily cap all come back as sent=false and must look the same.
		{name: "not sent", sent: false},
		{name: "sent", sent: true, wantMail: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var savedHash [32]byte
			registrationRepository := mocks.NewMockRegistrationRepository(t)
			registrationRepository.EXPECT().Request(mock.Anything, "lifter@example.com", mock.Anything).RunAndReturn(
				func(ctx context.Context, email string, otpHash [32]byte) (bool, error) {
					savedHash = otpHash
					return test.sent, nil
				},
			)
			mailer := &fakeMailer{}

			err := New(nil, nil, nil, registrationRepository, nil, mailer).Register(context.Background(), "lifter@example.com")

			assert.NoError(t, err)
			if !test.wantMail {
				assert.Empty(t, mailer.otps)
				return
			}
			if assert.Len(t, mailer.otps, 1) {
				assert.Regexp(t, regexp.MustCompile(`^\d{6}$`), mailer.otps[0])
				assert.Equal(t, sha256.Sum256([]byte(mailer.otps[0])), savedHash)
			}
		})
	}
}

func TestVerifyRegistration(t *testing.T) {
	const email, password = "lifter@example.com", "correct horse"
	storedHash := sha256.Sum256([]byte("123456"))
	usernamePattern := regexp.MustCompile(`^lifter\d{6}$`)

	tests := []struct {
		name       string
		consumeErr error
		otp        string
		taken      int // CreateUser answers ErrUsernameTaken this many times first
		wantErr    error
	}{
		{name: "no usable OTP", consumeErr: errs.ErrSignupOTPInvalid, otp: "123456", wantErr: errs.ErrSignupOTPInvalid},
		{name: "wrong OTP", otp: "654321", wantErr: errs.ErrSignupOTPInvalid},
		{name: "success", otp: "123456"},
		{name: "username clash", otp: "123456", taken: 2},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			registrationRepository := mocks.NewMockRegistrationRepository(t)
			registrationRepository.EXPECT().ConsumeAttempt(mock.Anything, email).Return(storedHash, test.consumeErr)

			transactor := mocks.NewMockTransactor(t)
			userRepository := mocks.NewMockUserRepository(t)
			sessionRepository := mocks.NewMockSessionRepository(t)

			createdUser := entity.User{ID: 9, Email: email}
			var calls, savedUserID int
			var savedTokenHash [32]byte
			if test.wantErr == nil {
				transactor.EXPECT().WithinTransaction(mock.Anything, mock.Anything).RunAndReturn(
					func(ctx context.Context, fn func(ctx context.Context) error) error { return fn(ctx) },
				)
				registrationRepository.EXPECT().Delete(mock.Anything, email, storedHash).Return(nil)
				userRepository.EXPECT().CreateUser(mock.Anything, mock.Anything, email, mock.Anything).RunAndReturn(
					func(ctx context.Context, username, email, passwordHash string) (entity.User, error) {
						calls++
						assert.Regexp(t, usernamePattern, username)
						if calls <= test.taken {
							return entity.User{}, errs.ErrUsernameTaken
						}
						assert.NotEmpty(t, passwordHash)
						assert.NotEqual(t, password, passwordHash)
						createdUser.Username = username
						return createdUser, nil
					},
				)
				sessionRepository.EXPECT().CreateSession(mock.Anything, mock.Anything, createdUser.ID, mock.Anything).RunAndReturn(
					func(ctx context.Context, tokenHash [32]byte, userID int, expiresAt time.Time) error {
						savedTokenHash, savedUserID = tokenHash, userID
						return nil
					},
				)
			}

			result, err := New(transactor, userRepository, sessionRepository, registrationRepository, nil, &fakeMailer{}).
				VerifyRegistration(context.Background(), email, test.otp, password)

			assert.ErrorIs(t, err, test.wantErr)
			if test.wantErr != nil {
				return
			}
			assert.Equal(t, test.taken+1, calls)
			assert.Equal(t, createdUser.ID, savedUserID)
			assert.Equal(t, entity.LoginUser{ID: createdUser.ID, Username: createdUser.Username, Email: email}, result.User)
			assert.Equal(t, sha256.Sum256([]byte(result.Token)), savedTokenHash)
		})
	}
}
