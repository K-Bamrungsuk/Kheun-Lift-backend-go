package errs

import "errors"

var (
	ErrLiftNotFound      = errors.New("Lift record not found.")
	ErrLiftDuplicate     = errors.New("This exercise, weight and reps were already posted.")
	ErrProfileIncomplete = errors.New("Body weight and gender are required.")
)
