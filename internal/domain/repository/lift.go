package repository

import (
	"context"

	"kheun-Lift-backend-go/internal/domain/entity"
)

type LiftRepository interface {
	ListByUser(ctx context.Context, userID int) ([]entity.Lift, error)
	ListVerifiedByUser(ctx context.Context, userID int) ([]entity.Lift, error)

	// Admin only

	// ListForAdmin returns pending lifts oldest first, otherwise newest first; an empty search or nil filter matches all, a nil cursor is the first page.
	ListForAdmin(ctx context.Context, search string, status *string, exerciseID, cursor *int32, limit int32) ([]entity.LiftForAdmin, error)
	CountForAdmin(ctx context.Context, search string, status *string, exerciseID *int32) (int, error)
	// ListByUserForAdmin returns every status, deleted lifts included, newest first.
	ListByUserForAdmin(ctx context.Context, userID int, cursor *int32, limit int32) ([]entity.LiftForAdmin, error)
	CountByUserForAdmin(ctx context.Context, userID int) (int, error)
	LockStatus(ctx context.Context, id int32) (string, error)
	UpdateStatus(ctx context.Context, id int32, status string, rejectCategory, rejectReason *string, reviewerID int) (entity.LiftForAdmin, error)

	// All users

	GetByID(ctx context.Context, id int32, viewerID int) (entity.Lift, error)
	UpdateCaption(ctx context.Context, id int32, userID int, caption string) (entity.Lift, error)
	DeleteByID(ctx context.Context, id int32, userID int) error
	Exists(ctx context.Context, userID int, exerciseID int32, weight float64, reps int32) (bool, error)
	// Insert reads UserID, ExerciseID, WeightClassID, Weight, Reps, Caption, VideoURL and BodyWeight from the lift.
	Insert(ctx context.Context, lift entity.Lift) (entity.Lift, error)
}
