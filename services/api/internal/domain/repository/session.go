package repository

import (
	"context"
	"time"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
)

type SessionRepository interface {
	CreateSession(ctx context.Context, tokenHash [32]byte, userID int, expiresAt time.Time) error
	FindSession(ctx context.Context, tokenHash [32]byte) (entity.Session, error)
	DeleteSession(ctx context.Context, tokenHash [32]byte) error
	DeleteByUser(ctx context.Context, userID int) error
}
