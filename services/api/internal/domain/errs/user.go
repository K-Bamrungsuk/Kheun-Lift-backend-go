package errs

import "errors"

var (
	ErrUserNotFound  = errors.New("User not found.")
	ErrUsernameTaken = errors.New("Username is already registered.")
)
