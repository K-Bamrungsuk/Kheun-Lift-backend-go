package repository

import (
	"context"

	"kheun-Lift-backend-go/internal/domain/entity"
)

type LiftRepository interface {
	ListByUser(ctx context.Context, userID int) ([]entity.LiftRecord, error)
	ListVerifiedByUser(ctx context.Context, userID int) ([]entity.LiftRecord, error)
	GetByID(ctx context.Context, id int32, viewerID int) (entity.LiftRecord, error)
	UpdateCaption(ctx context.Context, id int32, userID int, caption string) (entity.LiftRecord, error)
	DeleteByID(ctx context.Context, id int32, userID int) error
	Exists(ctx context.Context, userID int, exerciseID int32, weight float64, reps int32) (bool, error)
	// Insert reads UserID, ExerciseID, WeightClassID, Weight, Reps, Caption, VideoURL and BodyWeight from the record.
	Insert(ctx context.Context, record entity.LiftRecord) (entity.LiftRecord, error)
}
