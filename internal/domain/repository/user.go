package repository

import "context"

type UserRepository interface {
	LockProfile(ctx context.Context, userID int) (bodyWeight *float64, gender *string, err error)
}
