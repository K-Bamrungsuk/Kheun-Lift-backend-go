package repository

import "context"

type PasswordResetRepository interface {
	// Request stores the OTP hash. sent is false for an unknown email, the 60s cooldown or the daily cap, so callers cannot tell them apart.
	Request(ctx context.Context, email string, otpHash [32]byte) (sent bool, err error)
	// ConsumeAttempt counts one try and returns the stored hash; errs.ErrResetOTPInvalid when no usable OTP is left.
	ConsumeAttempt(ctx context.Context, email string) (userID int, otpHash [32]byte, err error)
	// Delete makes the OTP single-use; errs.ErrResetOTPInvalid when it is already gone.
	Delete(ctx context.Context, userID int, otpHash [32]byte) error
}
