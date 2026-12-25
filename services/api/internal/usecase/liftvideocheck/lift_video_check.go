package liftvideocheck

import (
	"context"
	"errors"
	"time"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"
	"kheun-Lift-backend-go/services/api/internal/domain/gateway"
	"kheun-Lift-backend-go/services/api/internal/domain/repository"
)

const databaseTimeout = 5 * time.Second

type Usecase struct {
	transactor               repository.Transactor
	liftRepository           repository.LiftRepository
	liftVideoCheckRepository repository.LiftVideoCheckRepository
	videoChecker             gateway.VideoChecker
	autoReject               bool
}

func New(
	transactor repository.Transactor,
	liftRepository repository.LiftRepository,
	liftVideoCheckRepository repository.LiftVideoCheckRepository,
	videoChecker gateway.VideoChecker,
	autoReject bool,
) *Usecase {
	return &Usecase{
		transactor:               transactor,
		liftRepository:           liftRepository,
		liftVideoCheckRepository: liftVideoCheckRepository,
		videoChecker:             videoChecker,
		autoReject:               autoReject,
	}
}

// ProcessOne checks one queued lift video. found is false when no job is due.
func (usecase *Usecase) ProcessOne(ctx context.Context) (found bool, err error) {
	// 1. Take a job. Other workers cannot take it for 5 minutes.
	job, err := usecase.claim(ctx)
	if errors.Is(err, errs.ErrNoLiftVideoCheck) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	// 2. Some jobs end without asking the AI.
	if !job.LiftPending {
		return true, usecase.saveSkipped(ctx, job)
	}
	if job.Attempt > maxAttempts {
		return true, usecase.saveExhausted(ctx, job)
	}

	// 3. Ask ai-verifier. This can take minutes, so no database connection is held.
	start := time.Now()
	result, err := usecase.videoChecker.Check(ctx, job)
	duration := time.Since(start)

	// 4. Save the answer or the failure. A shutdown must not throw away an answer we already have.
	if err == nil {
		return true, usecase.saveResult(context.WithoutCancel(ctx), job, result, duration)
	}
	if ctx.Err() != nil {
		return true, ctx.Err() // shutting down is not a failure: the job comes back after its 5 minutes
	}
	return true, usecase.saveFailure(ctx, job, err, duration)
}

// NextDue returns the time until the nearest queued job, or nil when the queue is empty.
func (usecase *Usecase) NextDue(ctx context.Context) (*time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, databaseTimeout)
	defer cancel()
	return usecase.liftVideoCheckRepository.NextDue(ctx)
}

func (usecase *Usecase) claim(ctx context.Context) (entity.LiftVideoCheckJob, error) {
	ctx, cancel := context.WithTimeout(ctx, databaseTimeout)
	defer cancel()
	return usecase.liftVideoCheckRepository.Claim(ctx)
}
