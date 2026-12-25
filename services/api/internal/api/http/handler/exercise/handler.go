package exercise

import (
	exerciseusecase "kheun-Lift-backend-go/services/api/internal/usecase/exercise"
)

type Handler struct {
	exerciseUsecase *exerciseusecase.Usecase
}

func New(exerciseUsecase *exerciseusecase.Usecase) *Handler {
	return &Handler{exerciseUsecase: exerciseUsecase}
}
