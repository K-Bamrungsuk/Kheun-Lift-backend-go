package achievement

import (
	"context"
	"slices"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	"kheun-Lift-backend-go/services/api/internal/domain/repository"
)

type Usecase struct {
	achievementRepository repository.AchievementRepository
}

func New(achievementRepository repository.AchievementRepository) *Usecase {
	return &Usecase{achievementRepository: achievementRepository}
}

// ListByUser leaves the locked ones out, because their names are a secret: the web app shows them as ???.
func (usecase *Usecase) ListByUser(ctx context.Context, userID int) (entity.UserAchievements, error) {
	all, err := usecase.achievementRepository.ListByUser(ctx, userID)
	total := len(all)
	unlocked := slices.DeleteFunc(all, func(achievement entity.Achievement) bool { return achievement.UnlockedAt == nil })
	return entity.UserAchievements{Achievements: unlocked, Total: total}, err
}

func (usecase *Usecase) UpdateShown(ctx context.Context, userID int, achievementIDs []int) error {
	return usecase.achievementRepository.UpdateShown(ctx, userID, achievementIDs)
}
