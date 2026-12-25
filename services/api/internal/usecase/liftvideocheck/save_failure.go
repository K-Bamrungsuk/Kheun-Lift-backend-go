package liftvideocheck

import (
	"context"
	"errors"
	"log"
	"time"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"
)

// retryDelays[n-1] is the wait after failed attempt n; the attempt after the last delay is the final one.
var retryDelays = []time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute, 2 * time.Hour, 24 * time.Hour}

var maxAttempts = len(retryDelays) + 1

// saveFailure queues the job for another try, or gives up. It never touches the lift.
func (usecase *Usecase) saveFailure(ctx context.Context, job entity.LiftVideoCheckJob, checkErr error, duration time.Duration) error {
	log.Printf("Check lift video failed: lift %d, attempt %d: %v", job.LiftID, job.Attempt, checkErr)
	code, permanent := "internal", false
	var videoCheckError *errs.VideoCheckError
	if errors.As(checkErr, &videoCheckError) {
		code, permanent = videoCheckError.Code, videoCheckError.Permanent
	}
	status, retryIn := "failed", time.Duration(0)
	if !permanent && job.Attempt < maxAttempts {
		status, retryIn = "queued", retryDelays[job.Attempt-1]
	}

	ctx, cancel := context.WithTimeout(ctx, databaseTimeout)
	defer cancel()
	return usecase.transactor.WithinTransaction(ctx, func(ctx context.Context) error {
		saved, err := usecase.liftVideoCheckRepository.SaveUnchecked(ctx, job, status, &code, retryIn)
		if err != nil || !saved {
			return err
		}
		return usecase.liftVideoCheckRepository.AddLog(ctx, entity.LiftVideoCheckLog{
			LiftID: job.LiftID, Attempt: job.Attempt, Outcome: code, Duration: duration,
		})
	})
}

// saveSkipped ends a job whose lift was already reviewed or deleted.
func (usecase *Usecase) saveSkipped(ctx context.Context, job entity.LiftVideoCheckJob) error {
	ctx, cancel := context.WithTimeout(ctx, databaseTimeout)
	defer cancel()
	_, err := usecase.liftVideoCheckRepository.SaveUnchecked(ctx, job, "skipped", nil, 0)
	return err
}

// saveExhausted ends a job that used all its attempts, when the API stopped during the last one.
func (usecase *Usecase) saveExhausted(ctx context.Context, job entity.LiftVideoCheckJob) error {
	ctx, cancel := context.WithTimeout(ctx, databaseTimeout)
	defer cancel()
	code := "attempts_exhausted"
	_, err := usecase.liftVideoCheckRepository.SaveUnchecked(ctx, job, "failed", &code, 0)
	return err
}
