package errs

import "errors"

var (
	ErrSessionNotFound       = errors.New("Session not found.")
	ErrUserAlreadyRegistered = errors.New("Email is already registered.")
	ErrInvalidCredentials    = errors.New("invalid email or password")
	ErrResetOTPInvalid       = errors.New("Invalid or expired OTP.")
	ErrSignupOTPInvalid      = errors.New("Invalid or expired OTP.")
)
