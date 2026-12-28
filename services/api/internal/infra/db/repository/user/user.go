package user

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

var _ repository.UserRepository = (*Repository)(nil)

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (store *Repository) LockProfile(ctx context.Context, userID int) (*float64, *string, error) {
	var bodyWeight *float64
	var gender *string
	// shortcut: serialize Go creates per user; add a unique constraint before allowing other writers.
	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.LockUserProfile, userID).Scan(&bodyWeight, &gender)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, errs.ErrUserNotFound
	}
	return bodyWeight, gender, err
}

func (store *Repository) CreateUser(ctx context.Context, username, email, passwordHash string) (entity.User, error) {
	user, err := db.QueryOne[entity.User](ctx, store.pool, queries.CreateUser, username, email, passwordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.User{}, errs.ErrUsernameTaken
	}
	if db.IsUniqueViolationOn(err, "Users_email_key") {
		return entity.User{}, errs.ErrUserAlreadyRegistered
	}
	return user, err
}

func (store *Repository) FindLoginUser(ctx context.Context, email string) (entity.LoginUser, string, error) {
	var user entity.LoginUser
	var passwordHash string
	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.FindLoginUser, email).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&passwordHash,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.LoginUser{}, "", errs.ErrUserNotFound
	}
	return user, passwordHash, err
}

func (store *Repository) GetByID(ctx context.Context, id int32) (entity.PublicUser, error) {
	user, err := db.QueryOne[entity.PublicUser](ctx, store.pool, queries.GetUserByID, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.PublicUser{}, errs.ErrUserNotFound
	}
	return user, err
}

func (store *Repository) Update(ctx context.Context, userID int, update entity.UserUpdate) (entity.User, error) {
	user, err := db.QueryOne[entity.User](
		ctx, store.pool, queries.UpdateUser, userID,
		update.Username, update.BodyWeight, update.Height,
		update.Gender, update.DateOfBirth, update.ProfileImage,
		update.ClearHeight, update.ClearDateOfBirth,
	)
	if db.IsUniqueViolationOn(err, "Users_username_key") {
		return entity.User{}, errs.ErrUsernameTaken
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.User{}, errs.ErrUserNotFound
	}
	return user, err
}

func (store *Repository) ClearProfileImage(ctx context.Context, userID int) error {
	result, err := db.Executor(ctx, store.pool).Exec(ctx, queries.ClearProfileImage, userID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return errs.ErrUserNotFound
	}
	return nil
}

func (store *Repository) Delete(ctx context.Context, userID int) error {
	result, err := db.Executor(ctx, store.pool).Exec(ctx, queries.DeleteUser, userID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return errs.ErrUserNotFound
	}
	return nil
}

func (store *Repository) UpdatePassword(ctx context.Context, userID int, passwordHash string) error {
	result, err := db.Executor(ctx, store.pool).Exec(ctx, queries.UpdatePassword, userID, passwordHash)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return errs.ErrUserNotFound
	}
	return nil
}

// Admin only

func scanUserForAdmin(row pgx.Row) (entity.UserForAdmin, error) {
	var user entity.UserForAdmin
	var classID *int
	var className, classGender *string
	counts := &user.LiftCounts
	err := row.Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.ProfileImage,
		&user.Role,
		&user.Gender,
		&user.BodyWeight,
		&user.CreatedAt,
		&classID, &className, &classGender,
		&counts.Pending, &counts.Verified, &counts.Rejected, &counts.Revoked, &counts.Deleted,
	)
	if classID != nil {
		user.WeightClass = &struct {
			ID     int
			Name   string
			Gender string
		}{*classID, *className, *classGender}
	}
	return user, err
}

// userFilterArgs are $1 to $6 of the user list's queries.
func userFilterArgs(query entity.UserQueryForAdmin) []any {
	return []any{query.Search, query.Gender, query.WeightClassID, query.NoWeightClass, query.LiftStatus, query.Role}
}

func (store *Repository) ListForAdmin(ctx context.Context, query entity.UserQueryForAdmin, limit int32, offset int64) ([]entity.UserForAdmin, error) {
	rows, err := db.Executor(ctx, store.pool).Query(ctx, queries.ListUsersForAdmin[query.Sort], append(userFilterArgs(query), limit, offset)...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (entity.UserForAdmin, error) { return scanUserForAdmin(row) })
}

func (store *Repository) GetByIDForAdmin(ctx context.Context, id int32) (entity.UserForAdmin, error) {
	user, err := scanUserForAdmin(db.Executor(ctx, store.pool).QueryRow(ctx, queries.GetUserForAdmin, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.UserForAdmin{}, errs.ErrUserNotFound
	}
	return user, err
}

func (store *Repository) CountForAdmin(ctx context.Context, query entity.UserQueryForAdmin) (int, error) {
	var total int
	err := db.Executor(ctx, store.pool).QueryRow(ctx, queries.CountUsersForAdmin, userFilterArgs(query)...).Scan(&total)
	return total, err
}

func (store *Repository) CountByWeightClassForAdmin(ctx context.Context, query entity.UserQueryForAdmin) ([]entity.WeightClassCount, error) {
	rows, err := db.Executor(ctx, store.pool).Query(ctx, queries.CountUsersByWeightClassForAdmin, userFilterArgs(query)...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[entity.WeightClassCount])
}
