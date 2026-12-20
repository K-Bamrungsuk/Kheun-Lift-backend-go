package errs

import "errors"

var (
	ErrLiftNotFound      = errors.New("Lift not found.")
	ErrLiftDuplicate     = errors.New("This exercise, weight and reps were already posted.")
	ErrLiftNotPending    = errors.New("Only pending lifts can be verified or rejected.")
	ErrProfileIncomplete = errors.New("Body weight and gender are required.")
)
