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

func scanLift(row pgx.Row) (entity.LiftRecord, error) {
	var record entity.LiftRecord
	err := row.Scan(
		&record.ID, &record.UserID, &record.ExerciseID, &record.WeightClassID,
		&record.Weight, &record.Reps, &record.BodyWeight, &record.Caption, &record.VideoURL,
		&record.Status, &record.CreatedAt, &record.UpdatedAt,
		&record.User.Username, &record.User.ProfileImage, &record.Exercise.Name,
		&record.WeightClass.Name, &record.WeightClass.Gender,
	)
	record.Exercise.ID = record.ExerciseID
	record.WeightClass.ID = record.WeightClassID
	return record, err
}

// The receiver is named store because "repository" would shadow the imported domain package.
func (store *Repository) ListByUser(ctx context.Context, userID int) ([]entity.LiftRecord, error) {
	return store.list(ctx, queries.ListLiftsByUser, userID)
}

func (store *Repository) ListVerifiedByUser(ctx context.Context, userID int) ([]entity.LiftRecord, error) {
	return store.list(ctx, queries.ListVerifiedLiftsByUser, userID)
}

func (store *Repository) list(ctx context.Context, query string, userID int) ([]entity.LiftRecord, error) {
	rows, err := db.Executor(ctx, store.pool).Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	records := make([]entity.LiftRecord, 0)
	for rows.Next() {
		record, err := scanLift(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, rows.Err()
}

func (store *Repository) GetByID(ctx context.Context, id int32, viewerID int) (entity.LiftRecord, error) {
	record, err := scanLift(db.Executor(ctx, store.pool).QueryRow(ctx, queries.GetLiftByID, id, viewerID))
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.LiftRecord{}, errs.ErrLiftNotFound
	}
	return record, err
}

func (store *Repository) UpdateCaption(ctx context.Context, id int32, userID int, caption string) (entity.LiftRecord, error) {
	record, err := scanLift(db.Executor(ctx, store.pool).QueryRow(ctx, queries.UpdateLiftCaption, id, userID, caption))
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.LiftRecord{}, errs.ErrLiftNotFound
	}
	return record, err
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

func (store *Repository) Insert(ctx context.Context, record entity.LiftRecord) (entity.LiftRecord, error) {
	return scanLift(db.Executor(ctx, store.pool).QueryRow(ctx, queries.InsertLift,
		record.UserID, record.ExerciseID, record.WeightClassID, record.Weight, record.Reps,
		record.Caption, record.VideoURL, record.BodyWeight,
	))
}
