package liftvideocheck

import (
	"context"
	"errors"
	"time"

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

var _ repository.LiftVideoCheckRepository = (*Repository)(nil)

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (store *Repository) Queue(ctx context.Context, liftID int) error {
	_, err := db.Executor(ctx, store.pool).Exec(ctx, queries.QueueLiftVideoCheck, liftID)
	return err
}

func (store *Repository) Claim(ctx context.Context) (entity.LiftVideoCheckJob, error) {
	var job entity.LiftVideoCheckJob
	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.ClaimLiftVideoCheck).Scan(
		&job.LiftID, &job.UserID, &job.Attempt, &job.VideoURL, &job.Exercise, &job.Weight, &job.Reps, &job.LiftPending,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.LiftVideoCheckJob{}, errs.ErrNoLiftVideoCheck
	}
	return job, err
}

func (store *Repository) NextDue(ctx context.Context) (*time.Duration, error) {
	var seconds *float64
	if err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.NextLiftVideoCheckDelay).Scan(&seconds); err != nil {
		return nil, err
	}
	if seconds == nil {
		return nil, nil
	}
	delay := time.Duration(*seconds * float64(time.Second))
	return &delay, nil
}

func (store *Repository) SaveResult(ctx context.Context, job entity.LiftVideoCheckJob, result entity.VideoCheckResult, autoRejected bool) (bool, error) {
	tag, err := db.Executor(ctx, store.pool).Exec(ctx, queries.SaveLiftVideoCheckResult,
		job.LiftID, job.Attempt, result.Flags, []byte(result.Observation), result.Model, result.PromptVersion, autoRejected,
	)
	return tag.RowsAffected() == 1, err
}

func (store *Repository) SaveUnchecked(ctx context.Context, job entity.LiftVideoCheckJob, status string, errorCode *string, retryIn time.Duration) (bool, error) {
	tag, err := db.Executor(ctx, store.pool).Exec(ctx, queries.SaveUncheckedLiftVideoCheck,
		job.LiftID, job.Attempt, status, errorCode, retryIn.Seconds(),
	)
	return tag.RowsAffected() == 1, err
}

func (store *Repository) AddLog(ctx context.Context, entry entity.LiftVideoCheckLog) error {
	_, err := db.Executor(ctx, store.pool).Exec(ctx, queries.AddLiftVideoCheckLog,
		entry.LiftID, entry.Attempt, entry.Outcome, entry.Duration.Milliseconds(), entry.Model, entry.PromptVersion,
	)
	return err
}

func (store *Repository) AutoRejectedBefore(ctx context.Context, userID int, videoID string) (bool, error) {
	var rejected bool
	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.LiftVideoAutoRejectedBefore, userID, videoID).Scan(&rejected)
	return rejected, err
}

// Admin only

func (store *Repository) StatsForAdmin(ctx context.Context) (stats entity.LiftVideoCheckStats, err error) {
	// One batch, so the page waits for one database round trip.
	batch := &pgx.Batch{}
	batch.Queue(queries.CountLiftVideoCheckResultsForAdmin).QueryRow(func(row pgx.Row) error {
		return row.Scan(
			&stats.Flagged.Lifts, &stats.Flagged.Verified, &stats.Flagged.Rejected, &stats.Flagged.Pending,
			&stats.Unflagged.Lifts, &stats.Unflagged.Verified, &stats.Unflagged.Rejected, &stats.Unflagged.Pending,
			&stats.AutoRejected, &stats.Overturned, &stats.Missed, &stats.CantOpen, &stats.Failed, &stats.Waiting,
			&stats.Unclear.OutOf, &stats.Unclear.Exercise, &stats.Unclear.Reps, &stats.Unclear.Weight, &stats.Unclear.SpotterTouch,
		)
	})
	batch.Queue(queries.CountLiftVideoCheckFlagsForAdmin).Query(func(rows pgx.Rows) error {
		stats.Flags, err = pgx.CollectRows(rows, pgx.RowToStructByPos[entity.LiftVideoCheckFlagStats])
		return err
	})
	err = db.Executor(ctx, store.pool).SendBatch(ctx, batch).Close()
	return stats, err
}
