package errs

import "errors"

var (
	ErrUserNotFound  = errors.New("User not found.")
	ErrUsernameTaken = errors.New("Username is already registered.")
)

// ProfileImageStorageError marks a failure of the image storage, so callers can tell it from a database failure.
type ProfileImageStorageError struct {
	Err error
}

func (storageError *ProfileImageStorageError) Error() string {
	return storageError.Err.Error()
}

func (storageError *ProfileImageStorageError) Unwrap() error {
	return storageError.Err
}
