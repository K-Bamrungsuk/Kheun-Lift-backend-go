package lift

import (
	"context"
	"errors"

	"kheun-Lift-backend-go/internal/domain/entity"
	"kheun-Lift-backend-go/internal/domain/errs"
	"kheun-Lift-backend-go/internal/domain/repository"
	"kheun-Lift-backend-go/internal/infra/db"
	"kheun-Lift-backend-go/internal/infra/db/queries"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

var _ repository.LiftRepository = (*Repository)(nil)

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func scanLift(row pgx.Row, extra ...any) (entity.Lift, error) {
	var lift entity.Lift
	err := row.Scan(append([]any{
		&lift.ID, &lift.UserID, &lift.ExerciseID, &lift.WeightClassID,
		&lift.Weight, &lift.Reps, &lift.BodyWeight, &lift.Caption, &lift.VideoURL,
		&lift.Status, &lift.RejectCategory, &lift.RejectReason, &lift.CreatedAt, &lift.UpdatedAt,
		&lift.User.Username, &lift.User.ProfileImage, &lift.Exercise.Name,
		&lift.WeightClass.Name, &lift.WeightClass.Gender,
	}, extra...)...)
	lift.Exercise.ID = lift.ExerciseID
	lift.WeightClass.ID = lift.WeightClassID
	return lift, err
}

func scanLiftForAdmin(row pgx.Row) (entity.LiftForAdmin, error) {
	var lift entity.LiftForAdmin
	var reviewerID *int
	var reviewerUsername *string
	var err error
	lift.Lift, err = scanLift(row, &lift.ReviewedAt, &reviewerID, &reviewerUsername)
	if reviewerID != nil {
		lift.Reviewer = &entity.Reviewer{ID: *reviewerID, Username: *reviewerUsername}
	}
	return lift, err
}

// The receiver is named store because "repository" would shadow the imported domain package.
func (store *Repository) ListByUser(ctx context.Context, userID int) ([]entity.Lift, error) {
	return store.list(ctx, queries.ListLiftsByUser, userID)
}

func (store *Repository) ListVerifiedByUser(ctx context.Context, userID int) ([]entity.Lift, error) {
	return store.list(ctx, queries.ListVerifiedLiftsByUser, userID)
}

func (store *Repository) list(ctx context.Context, query string, args ...any) ([]entity.Lift, error) {
	rows, err := db.Executor(ctx, store.pool).Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lifts := make([]entity.Lift, 0)
	for rows.Next() {
		lift, err := scanLift(rows)
		if err != nil {
			return nil, err
		}
		lifts = append(lifts, lift)
	}
	return lifts, rows.Err()
}

// Admin only

func (store *Repository) ListByStatus(ctx context.Context, status string, cursor *int32, limit int32) ([]entity.LiftForAdmin, error) {
	query := queries.ListReviewedLifts
	if status == "pending" {
		query = queries.ListPendingLifts
	}
	rows, err := db.Executor(ctx, store.pool).Query(ctx, query, status, cursor, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lifts := make([]entity.LiftForAdmin, 0)
	for rows.Next() {
		lift, err := scanLiftForAdmin(rows)
		if err != nil {
			return nil, err
		}
		lifts = append(lifts, lift)
	}
	return lifts, rows.Err()
}

func (store *Repository) CountByStatus(ctx context.Context, status string) (int, error) {
	var total int
	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.CountLiftsByStatus, status).Scan(&total)
	return total, err
}

func (store *Repository) LockStatus(ctx context.Context, id int32) (string, error) {
	var status string
	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.LockLiftStatus, id).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errs.ErrLiftNotFound
	}
	return status, err
}

func (store *Repository) UpdateStatus(ctx context.Context, id int32, status string, rejectCategory, rejectReason *string, reviewerID int) (entity.LiftForAdmin, error) {
	lift, err := scanLiftForAdmin(db.Executor(ctx, store.pool).QueryRow(ctx, queries.UpdateLiftStatus, id, status, rejectCategory, rejectReason, reviewerID))
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.LiftForAdmin{}, errs.ErrLiftNotFound
	}
	return lift, err
}

// All users

func (store *Repository) GetByID(ctx context.Context, id int32, viewerID int) (entity.Lift, error) {
	lift, err := scanLift(db.Executor(ctx, store.pool).QueryRow(ctx, queries.GetLiftByID, id, viewerID))
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Lift{}, errs.ErrLiftNotFound
	}
	return lift, err
}

func (store *Repository) UpdateCaption(ctx context.Context, id int32, userID int, caption string) (entity.Lift, error) {
	lift, err := scanLift(db.Executor(ctx, store.pool).QueryRow(ctx, queries.UpdateLiftCaption, id, userID, caption))
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Lift{}, errs.ErrLiftNotFound
	}
	return lift, err
}

func (store *Repository) DeleteByID(ctx context.Context, id int32, userID int) error {
	result, err := db.Executor(ctx, store.pool).Exec(ctx, queries.DeleteLift, id, userID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return errs.ErrLiftNotFound
	}
	return nil
}

func (store *Repository) Exists(ctx context.Context, userID int, exerciseID int32, weight float64, reps int32) (bool, error) {
	var exists bool
	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.LiftExists, userID, exerciseID, weight, reps).Scan(&exists)
	return exists, err
}

func (store *Repository) Insert(ctx context.Context, lift entity.Lift) (entity.Lift, error) {
	return scanLift(db.Executor(ctx, store.pool).QueryRow(ctx, queries.InsertLift,
		lift.UserID, lift.ExerciseID, lift.WeightClassID, lift.Weight, lift.Reps,
		lift.Caption, lift.VideoURL, lift.BodyWeight,
	))
}
