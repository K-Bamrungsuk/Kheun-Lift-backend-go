package repository

import (
	"context"
	"time"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
)

// LiftVideoCheckRepository is the queue of lift videos to check, and their results.
// The Save methods write only while the job's claim is still the newest one, and report whether they wrote.
type LiftVideoCheckRepository interface {
	Queue(ctx context.Context, liftID int) error
	// Claim takes the oldest due job and hides it for the lease time; errs.ErrNoLiftVideoCheck when none is due.
	Claim(ctx context.Context) (entity.LiftVideoCheckJob, error)
	// NextDue returns the time until the nearest queued job, or nil when the queue is empty.
	NextDue(ctx context.Context) (*time.Duration, error)
	SaveResult(ctx context.Context, job entity.LiftVideoCheckJob, result entity.VideoCheckResult, autoRejected bool) (bool, error)
	// SaveUnchecked stores a job that has no result; retryIn matters only when status stays queued.
	SaveUnchecked(ctx context.Context, job entity.LiftVideoCheckJob, status string, errorCode *string, retryIn time.Duration) (bool, error)
	AddLog(ctx context.Context, entry entity.LiftVideoCheckLog) error
	// AutoRejectedBefore includes deleted lifts, so deleting and posting again does not reset it.
	AutoRejectedBefore(ctx context.Context, userID int, videoID string) (bool, error)

	// Admin only

	// StatsForAdmin includes deleted lifts, because an owner may delete a rejected one.
	StatsForAdmin(ctx context.Context) (entity.LiftVideoCheckStats, error)
}
