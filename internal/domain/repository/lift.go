package repository

import (
	"context"

	"kheun-Lift-backend-go/internal/domain/entity"
)

type LiftRepository interface {
	ListByUser(ctx context.Context, userID int) ([]entity.Lift, error)
	ListVerifiedByUser(ctx context.Context, userID int) ([]entity.Lift, error)
	ListByStatus(ctx context.Context, status string) ([]entity.Lift, error)
	LockStatus(ctx context.Context, id int32) (string, error)
	UpdateStatus(ctx context.Context, id int32, status string, rejectCategory, rejectReason *string) (entity.Lift, error)
	GetByID(ctx context.Context, id int32, viewerID int) (entity.Lift, error)
	UpdateCaption(ctx context.Context, id int32, userID int, caption string) (entity.Lift, error)
	DeleteByID(ctx context.Context, id int32, userID int) error
	Exists(ctx context.Context, userID int, exerciseID int32, weight float64, reps int32) (bool, error)
	// Insert reads UserID, ExerciseID, WeightClassID, Weight, Reps, Caption, VideoURL and BodyWeight from the lift.
	Insert(ctx context.Context, lift entity.Lift) (entity.Lift, error)
}
