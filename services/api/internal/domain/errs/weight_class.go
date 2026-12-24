package errs

import "errors"

var (
	ErrWeightClassNotFound       = errors.New("Weight class not found.")
	ErrWeightClassGenderMismatch = errors.New("Weight class does not match gender")
)
