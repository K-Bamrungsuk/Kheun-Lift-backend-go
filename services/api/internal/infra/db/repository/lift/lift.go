package lift

import (
	"context"
	"errors"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"
	"kheun-Lift-backend-go/services/api/internal/domain/repository"
	"kheun-Lift-backend-go/services/api/internal/infra/db"
	"kheun-Lift-backend-go/services/api/internal/infra/db/queries"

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
		&lift.Status, &lift.RejectCategory, &lift.RejectReason, &lift.RetiredAt, &lift.CreatedAt, &lift.UpdatedAt,
		&lift.User.Username, &lift.User.ProfileImage, &lift.Exercise.Name,
		&lift.WeightClass.Name, &lift.WeightClass.Gender,
	}, extra...)...)
	lift.Exercise.ID = lift.ExerciseID
	lift.WeightClass.ID = lift.WeightClassID
	return lift, err
}

func scanLiftForAdmin(row pgx.Row, extra ...any) (entity.LiftForAdmin, error) {
	var lift entity.LiftForAdmin
	var reviewerID *int
	var reviewerUsername *string
	// Every column of a lift that was never queued is NULL.
	var videoCheck entity.LiftVideoCheck
	var videoCheckStatus *string
	var autoRejected *bool
	var attempts *int
	var err error
	lift.Lift, err = scanLift(row, append([]any{
		&lift.ReviewedAt, &reviewerID, &reviewerUsername, &lift.DeletedAt, &lift.Email,
		&videoCheckStatus, &videoCheck.Flags, &videoCheck.Observation, &videoCheck.ErrorCode, &autoRejected, &attempts, &videoCheck.CheckedAt,
	}, extra...)...)
	if reviewerID != nil {
		lift.Reviewer = &entity.Reviewer{ID: *reviewerID, Username: *reviewerUsername}
	}
	if videoCheckStatus != nil {
		videoCheck.Status, videoCheck.AutoRejected, videoCheck.Attempts = *videoCheckStatus, *autoRejected, *attempts
		lift.VideoCheck = &videoCheck
	}
	return lift, err
}

func (store *Repository) ListByUser(ctx context.Context, userID int) ([]entity.Lift, error) {
	return store.list(ctx, queries.ListLiftsByUser, userID)
}

func (store *Repository) ListVerifiedByUser(ctx context.Context, userID int) ([]entity.Lift, error) {
	return store.list(ctx, queries.ListVerifiedLiftsByUser, userID)
}

func (store *Repository) list(ctx context.Context, query string, args ...any) ([]entity.Lift, error) {
	return collect(ctx, store.pool, func(row pgx.Row) (entity.Lift, error) { return scanLift(row) }, query, args...)
}

// collect returns an empty slice, never nil, when there are no rows.
func collect[T any](ctx context.Context, pool *pgxpool.Pool, scan func(pgx.Row) (T, error), query string, args ...any) ([]T, error) {
	rows, err := db.Executor(ctx, pool).Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (T, error) { return scan(row) })
}

// Admin only

func (store *Repository) listForAdmin(ctx context.Context, query string, args ...any) ([]entity.LiftForAdmin, error) {
	return collect(ctx, store.pool, func(row pgx.Row) (entity.LiftForAdmin, error) { return scanLiftForAdmin(row) }, query, args...)
}

// liftFilterArgs are $1 to $7 of the queue's queries.
func liftFilterArgs(query entity.LiftQueryForAdmin) []any {
	return []any{query.Search, query.Status, query.ExerciseID, query.Gender, query.WeightClassID, query.AI, query.Retired}
}

func (store *Repository) ListForAdmin(ctx context.Context, query entity.LiftQueryForAdmin, limit int32, offset int64) ([]entity.LiftForAdmin, error) {
	return store.listForAdmin(ctx, queries.ListLiftsForAdmin[query.Sort], append(liftFilterArgs(query), limit, offset)...)
}

func (store *Repository) CountForAdmin(ctx context.Context, query entity.LiftQueryForAdmin) (int, error) {
	var total int
	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.CountLiftsForAdmin, liftFilterArgs(query)...).Scan(&total)
	return total, err
}

func (store *Repository) CountByStatusForAdmin(ctx context.Context, query entity.LiftQueryForAdmin) (entity.LiftStatusCounts, error) {
	query.Status = nil // every status is counted, whichever one is being listed
	var counts entity.LiftStatusCounts
	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.CountLiftsByStatusForAdmin, liftFilterArgs(query)...).
		Scan(&counts.Pending, &counts.Verified, &counts.Rejected, &counts.Revoked)
	return counts, err
}

func (store *Repository) CountByWeightClassForAdmin(ctx context.Context, query entity.LiftQueryForAdmin) ([]entity.WeightClassCount, error) {
	rows, err := db.Executor(ctx, store.pool).Query(ctx, queries.CountLiftsByWeightClassForAdmin, liftFilterArgs(query)...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[entity.WeightClassCount])
}

func (store *Repository) ListByUserForAdmin(ctx context.Context, userID int, status string, limit int32, offset int64) ([]entity.LiftForAdmin, error) {
	return store.listForAdmin(ctx, queries.ListLiftsByUserForAdmin, userID, status, limit, offset)
}

func (store *Repository) CountByUserForAdmin(ctx context.Context, userID int, status string) (int, entity.UserLiftCounts, error) {
	var total int
	var counts entity.UserLiftCounts
	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.CountLiftsByUserForAdmin, userID, status).
		Scan(&total, &counts.Pending, &counts.Verified, &counts.Rejected, &counts.Revoked, &counts.Deleted)
	return total, counts, err
}

func (store *Repository) ListVideoCheckLogsForAdmin(ctx context.Context, outcome string, limit int32, offset int64) ([]entity.LiftVideoCheckLogForAdmin, error) {
	return collect(ctx, store.pool, func(row pgx.Row) (entity.LiftVideoCheckLogForAdmin, error) {
		var entry entity.LiftVideoCheckLogForAdmin
		var err error
		entry.Lift, err = scanLiftForAdmin(row,
			&entry.ID, &entry.Attempt, &entry.Outcome, &entry.DurationMs, &entry.Model, &entry.PromptVersion, &entry.CreatedAt,
		)
		return entry, err
	}, queries.ListLiftVideoCheckLogsForAdmin, outcome, limit, offset)
}

func (store *Repository) CountVideoCheckLogsForAdmin(ctx context.Context, outcome string) (int, entity.LiftVideoCheckLogCounts, error) {
	var total int
	var counts entity.LiftVideoCheckLogCounts
	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.CountLiftVideoCheckLogsForAdmin, outcome).
		Scan(&total, &counts.Checked, &counts.AutoRejected, &counts.Failed)
	return total, counts, err
}

func (store *Repository) LockStatus(ctx context.Context, id int32) (string, error) {
	var status string
	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.LockLiftStatus, id).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errs.ErrLiftNotFound
	}
	return status, err
}

func (store *Repository) UpdateStatus(ctx context.Context, id int32, status string, rejectCategory, rejectReason *string, reviewerID *int) (entity.LiftForAdmin, error) {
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

func (store *Repository) RetiredVideoExists(ctx context.Context, userID int, exerciseID int32, videoID string) (bool, error) {
	var exists bool
	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.RetiredLiftVideoExists, userID, exerciseID, videoID).Scan(&exists)
	return exists, err
}

func (store *Repository) RetireByUser(ctx context.Context, userID int) error {
	_, err := db.Executor(ctx, store.pool).Exec(ctx, queries.RetireLiftsByUser, userID)
	return err
}

func (store *Repository) Insert(ctx context.Context, lift entity.Lift) (entity.Lift, error) {
	return scanLift(db.Executor(ctx, store.pool).QueryRow(ctx, queries.InsertLift,
		lift.UserID, lift.ExerciseID, lift.WeightClassID, lift.Weight, lift.Reps,
		lift.Caption, lift.VideoURL, lift.BodyWeight,
	))
}
