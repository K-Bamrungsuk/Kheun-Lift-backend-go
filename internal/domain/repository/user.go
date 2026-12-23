package repository

import (
	"context"

	"kheun-Lift-backend-go/internal/domain/entity"
)

type UserRepository interface {
	LockProfile(ctx context.Context, userID int) (bodyWeight *float64, gender *string, err error)
	// CreateUser returns errs.ErrUsernameTaken without aborting a surrounding transaction, so the caller can retry with another name.
	CreateUser(ctx context.Context, username, email, passwordHash string) (entity.User, error)
	FindLoginUser(ctx context.Context, email string) (user entity.LoginUser, passwordHash string, err error)
	GetByID(ctx context.Context, id int32) (entity.PublicUser, error)
	UpdatePassword(ctx context.Context, userID int, passwordHash string) error
	Update(ctx context.Context, userID int, update entity.UserUpdate) (entity.User, error)
	ClearProfileImage(ctx context.Context, userID int) error
	Delete(ctx context.Context, userID int) error

	// Admin only

	// ListForAdmin returns users newest first, with ids below cursor; an empty search matches everyone.
	ListForAdmin(ctx context.Context, search string, cursor *int32, limit int32) ([]entity.UserForAdmin, error)
	CountForAdmin(ctx context.Context, search string) (int, error)
}
