package repository

import (
	"context"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
)

type AchievementRepository interface {
	ListRules(ctx context.Context) ([]entity.AchievementRule, error)
	// ListByUser returns every achievement: the user's unlocked ones first, the chosen ones before the newest.
	ListByUser(ctx context.Context, userID int) ([]entity.Achievement, error)
	// UpdateShown replaces the achievements the user chose for the profile card, in this order.
	UpdateShown(ctx context.Context, userID int, achievementIDs []int) error
	// Unlock skips the ones the user already has, so they keep their first date.
	Unlock(ctx context.Context, userID int, achievementIDs []int) error
}
