package repository

import (
	"context"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
)

type LiftRepository interface {
	ListByUser(ctx context.Context, userID int) ([]entity.Lift, error)
	ListVerifiedByUser(ctx context.Context, userID int) ([]entity.Lift, error)

	// Admin only

	ListForAdmin(ctx context.Context, query entity.LiftQueryForAdmin, limit int32, offset int64) ([]entity.LiftForAdmin, error)
	CountForAdmin(ctx context.Context, query entity.LiftQueryForAdmin) (int, error)
	// CountByStatusForAdmin applies every filter except query.Status.
	CountByStatusForAdmin(ctx context.Context, query entity.LiftQueryForAdmin) (entity.LiftStatusCounts, error)
	// CountByWeightClassForAdmin counts the lifts matching query by the class they were posted in.
	CountByWeightClassForAdmin(ctx context.Context, query entity.LiftQueryForAdmin) ([]entity.WeightClassCount, error)
	// ListByUserForAdmin returns newest first; status is all, deleted or a lift status, and only the first two include deleted lifts.
	ListByUserForAdmin(ctx context.Context, userID int, status string, limit int32, offset int64) ([]entity.LiftForAdmin, error)
	// CountByUserForAdmin returns the total for status, and counts that ignore it.
	CountByUserForAdmin(ctx context.Context, userID int, status string) (total int, counts entity.UserLiftCounts, err error)
	// ListVideoCheckLogsForAdmin returns newest first, deleted lifts included; outcome is all, checked, auto_rejected or failed.
	ListVideoCheckLogsForAdmin(ctx context.Context, outcome string, limit int32, offset int64) ([]entity.LiftVideoCheckLogForAdmin, error)
	// CountVideoCheckLogsForAdmin returns the total for outcome, and counts that ignore it.
	CountVideoCheckLogsForAdmin(ctx context.Context, outcome string) (total int, counts entity.LiftVideoCheckLogCounts, err error)
	LockStatus(ctx context.Context, id int32) (string, error)
	// UpdateStatus takes a nil reviewer when no admin decided.
	UpdateStatus(ctx context.Context, id int32, status string, rejectCategory, rejectReason *string, reviewerID *int) (entity.LiftForAdmin, error)

	// All users

	GetByID(ctx context.Context, id int32, viewerID int) (entity.Lift, error)
	UpdateCaption(ctx context.Context, id int32, userID int, caption string) (entity.Lift, error)
	DeleteByID(ctx context.Context, id int32, userID int) error
	Exists(ctx context.Context, userID int, exerciseID int32, weight float64, reps int32) (bool, error)
	// RetiredVideoExists includes deleted lifts.
	RetiredVideoExists(ctx context.Context, userID int, exerciseID int32, videoID string) (bool, error)
	// RetireByUser takes the user's pending and verified lifts off the leaderboard for good.
	RetireByUser(ctx context.Context, userID int) error
	// Insert reads UserID, ExerciseID, WeightClassID, Weight, Reps, Caption, VideoURL and BodyWeight from the lift.
	Insert(ctx context.Context, lift entity.Lift) (entity.Lift, error)
}
