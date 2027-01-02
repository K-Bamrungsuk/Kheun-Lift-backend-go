package achievement

import (
	"time"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
)

type UpdateShownRequest struct {
	ShownIDs []int `json:"shownIds"`
}

type AchievementResponse struct {
	ID          int        `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	UnlockedAt  *time.Time `json:"unlockedAt"`
}

type UserAchievementsResponse struct {
	Achievements []AchievementResponse `json:"achievements"`
	Total        int                   `json:"total"`
}

func newUserAchievementsResponse(user entity.UserAchievements) UserAchievementsResponse {
	achievements := make([]AchievementResponse, 0, len(user.Achievements))
	for _, achievement := range user.Achievements {
		achievements = append(achievements, AchievementResponse(achievement))
	}
	return UserAchievementsResponse{Achievements: achievements, Total: user.Total}
}
