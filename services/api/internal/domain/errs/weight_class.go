package errs

import "errors"

var (
	ErrWeightClassNotFound       = errors.New("Weight class not found.")
	ErrWeightClassGenderMismatch = errors.New("Weight class does not match gender")
	ErrWeightClassNotConfirmed   = errors.New("This changes your weight class and takes your lifts off the leaderboard. Confirm to save.")
)
