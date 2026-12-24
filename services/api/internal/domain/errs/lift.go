package errs

import "errors"

var (
	ErrLiftNotFound         = errors.New("Lift not found.")
	ErrLiftDuplicate        = errors.New("This exercise, weight and reps were already posted.")
	ErrLiftStatusNotAllowed = errors.New("A lift can only go from pending to verified, pending to rejected, or verified to revoked.")
	ErrLiftStatusChanged    = errors.New("This lift's status has changed. Refresh and try again.")
	ErrProfileIncomplete    = errors.New("Body weight and gender are required.")
)
