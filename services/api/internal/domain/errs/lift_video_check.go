package errs

import "errors"

var ErrNoLiftVideoCheck = errors.New("no lift video check is due")

// VideoCheckError carries a short code that is safe to store and show to admins.
type VideoCheckError struct {
	Code      string
	Permanent bool // trying again cannot help
	Err       error
}

func (checkError *VideoCheckError) Error() string {
	return checkError.Code + ": " + checkError.Err.Error()
}

func (checkError *VideoCheckError) Unwrap() error {
	return checkError.Err
}
