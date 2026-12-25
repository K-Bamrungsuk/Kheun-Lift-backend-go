package liftvideocheck

import (
	"context"
	"errors"
	"slices"
	"time"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"
)

// The owner reads this, so it does not say who decided.
const autoRejectReason = "This video doesn't show a lift. If this is a mistake, log the lift again and an admin will review it."

// saveResult stores what the AI saw and rejects the lift when shouldReject says so, all or nothing.
func (usecase *Usecase) saveResult(ctx context.Context, job entity.LiftVideoCheckJob, result entity.VideoCheckResult, duration time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, databaseTimeout)
	defer cancel()
	return usecase.transactor.WithinTransaction(ctx, func(ctx context.Context) error {
		reject, err := usecase.shouldReject(ctx, job, result.Flags)
		if err != nil {
			return err
		}
		saved, err := usecase.liftVideoCheckRepository.SaveResult(ctx, job, result, reject)
		if err != nil || !saved {
			return err
		}
		outcome := "checked"
		if reject {
			outcome = "auto_rejected"
			category, reason := "video_problem", autoRejectReason
			if _, err := usecase.liftRepository.UpdateStatus(ctx, int32(job.LiftID), "rejected", &category, &reason, nil); err != nil {
				return err
			}
		}
		return usecase.liftVideoCheckRepository.AddLog(ctx, entity.LiftVideoCheckLog{
			LiftID: job.LiftID, Attempt: job.Attempt, Outcome: outcome, Duration: duration,
			Model: result.Model, PromptVersion: result.PromptVersion,
		})
	})
}

// shouldReject is true only for a clearly unrelated video on a lift that no admin has decided on.
// It locks the lift, so an admin cannot decide until the transaction ends.
func (usecase *Usecase) shouldReject(ctx context.Context, job entity.LiftVideoCheckJob, flags []string) (bool, error) {
	if !usecase.autoReject || !slices.Contains(flags, "unrelated_video") {
		return false, nil
	}

	status, err := usecase.liftRepository.LockStatus(ctx, int32(job.LiftID))
	if errors.Is(err, errs.ErrLiftNotFound) { // deleted meanwhile
		return false, nil
	}
	if err != nil || status != "pending" {
		return false, err
	}

	// Once per video: posting it again is how the owner asks for an admin.
	videoID, ok := entity.YouTubeVideoID(job.VideoURL)
	if !ok {
		return false, nil
	}
	rejectedBefore, err := usecase.liftVideoCheckRepository.AutoRejectedBefore(ctx, job.UserID, videoID)
	return !rejectedBefore, err
}
