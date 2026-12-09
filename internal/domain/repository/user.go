package repository

import (
	"context"

	"kheun-Lift-backend-go/internal/domain/entity"
)

type UserRepository interface {
	LockProfile(ctx context.Context, userID int) (bodyWeight *float64, gender *string, err error)
	CreateUser(ctx context.Context, username, email, passwordHash string) (entity.User, error)
	FindLoginUser(ctx context.Context, email string) (user entity.LoginUser, passwordHash string, err error)
}
