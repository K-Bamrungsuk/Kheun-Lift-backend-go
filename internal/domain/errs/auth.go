package errs

import "errors"

var (
	ErrSessionNotFound       = errors.New("Session not found.")
	ErrUserAlreadyRegistered = errors.New("Username or email is already registered.")
	ErrInvalidCredentials    = errors.New("invalid email or password")
	ErrResetCodeInvalid      = errors.New("Invalid or expired code.")
)
