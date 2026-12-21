package repository

import "context"

type RegistrationRepository interface {
	// Request stores the code hash. sent is false for an email that already has a User, the 60s cooldown or the daily cap, so callers cannot tell them apart.
	Request(ctx context.Context, email string, codeHash [32]byte) (sent bool, err error)
	// ConsumeAttempt counts one try and returns the stored hash; errs.ErrSignupCodeInvalid when no usable code is left.
	ConsumeAttempt(ctx context.Context, email string) (codeHash [32]byte, err error)
	// Delete makes the code single-use; errs.ErrSignupCodeInvalid when it is already gone.
	Delete(ctx context.Context, email string, codeHash [32]byte) error
}
