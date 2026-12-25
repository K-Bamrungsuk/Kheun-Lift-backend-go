// Package worker runs background jobs inside the API process.
package worker

import (
	"context"
	"fmt"
	"log"
	"time"

	liftvideocheckusecase "kheun-Lift-backend-go/services/api/internal/usecase/liftvideocheck"
)

const (
	errorPause = time.Minute
	secondLook = 6 * time.Minute // longer than the 5 minutes a job is reserved
)

// LiftVideoCheckWorker decides when queued lift videos are checked; the usecase decides what happens to them.
type LiftVideoCheckWorker struct {
	liftVideoCheckUsecase *liftvideocheckusecase.Usecase
	wake                  chan struct{}
}

func NewLiftVideoCheckWorker(liftVideoCheckUsecase *liftvideocheckusecase.Usecase) *LiftVideoCheckWorker {
	return &LiftVideoCheckWorker{
		liftVideoCheckUsecase: liftVideoCheckUsecase,
		wake:                  make(chan struct{}, 1),
	}
}

// Start runs the worker in the background. The returned stop function ends it and waits until it is done.
func (worker *LiftVideoCheckWorker) Start(ctx context.Context) (stop func()) {
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	// In a deploy the old API can leave a job behind after this one found the queue empty: look once more.
	time.AfterFunc(secondLook, worker.Wake)
	go func() {
		defer close(done)
		worker.run(ctx)
	}()
	return func() {
		cancel()
		<-done
	}
}

// Wake tells the worker that a lift was queued. It never blocks.
func (worker *LiftVideoCheckWorker) Wake() {
	select {
	case worker.wake <- struct{}{}:
	default: // already told
	}
}

// run repeats: do every due job, then sleep until the next one. It never polls, so an idle database can sleep.
func (worker *LiftVideoCheckWorker) run(ctx context.Context) {
	for ctx.Err() == nil {
		wait, err := worker.processDueJobs(ctx)
		if err != nil && ctx.Err() == nil {
			log.Printf("Lift video check failed: %v", err)
			pause := errorPause
			wait = &pause
		}
		worker.sleep(ctx, wait)
	}
}

// processDueJobs returns the time until the next job, or nil when the queue is empty.
func (worker *LiftVideoCheckWorker) processDueJobs(ctx context.Context) (wait *time.Duration, err error) {
	// A panic must not kill the API. The job comes back after its 5 minutes.
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("panic: %v", recovered)
		}
	}()
	for {
		found, err := worker.liftVideoCheckUsecase.ProcessOne(ctx)
		if err != nil {
			return nil, err
		}
		if !found {
			return worker.liftVideoCheckUsecase.NextDue(ctx)
		}
	}
}

// sleep ends after wait, on Wake or on shutdown. A nil wait has no time limit.
func (worker *LiftVideoCheckWorker) sleep(ctx context.Context, wait *time.Duration) {
	var timer <-chan time.Time
	if wait != nil {
		// At least a second: a due job locked by another API instance must not make the loop spin.
		timer = time.After(max(*wait, time.Second))
	}
	select {
	case <-timer:
	case <-worker.wake:
	case <-ctx.Done():
	}
}
