package errs

import "errors"

var (
	ErrSessionNotFound       = errors.New("Session not found.")
	ErrUserAlreadyRegistered = errors.New("Email is already registered.")
	ErrInvalidCredentials    = errors.New("invalid email or password")
	ErrResetCodeInvalid      = errors.New("Invalid or expired code.")
	ErrSignupCodeInvalid     = errors.New("Invalid or expired code.")
)
