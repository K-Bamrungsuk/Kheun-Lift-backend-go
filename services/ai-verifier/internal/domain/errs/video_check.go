package errs

import "errors"

// ErrNotConfirmed comes with a usable observation: only the second question failed.
var ErrNotConfirmed = errors.New("unrelated video not confirmed")

var ErrVideoNotAccessible = errors.New("video is private or deleted")

// VideoAnalyzerError carries a short code that is safe to store and show to admins.
type VideoAnalyzerError struct {
	Code string
	Err  error
}

func (analyzerError *VideoAnalyzerError) Error() string {
	return analyzerError.Code + ": " + analyzerError.Err.Error()
}

func (analyzerError *VideoAnalyzerError) Unwrap() error {
	return analyzerError.Err
}
