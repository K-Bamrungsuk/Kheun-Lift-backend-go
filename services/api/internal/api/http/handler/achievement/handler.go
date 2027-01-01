package achievement

import (
	achievementusecase "kheun-Lift-backend-go/services/api/internal/usecase/achievement"
)

type Handler struct {
	achievementUsecase *achievementusecase.Usecase
}

func New(achievementUsecase *achievementusecase.Usecase) *Handler {
	return &Handler{achievementUsecase: achievementUsecase}
}
