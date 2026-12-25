package weightclass

import (
	weightclassusecase "kheun-Lift-backend-go/services/api/internal/usecase/weightclass"
)

type Handler struct {
	weightClassUsecase *weightclassusecase.Usecase
}

func New(weightClassUsecase *weightclassusecase.Usecase) *Handler {
	return &Handler{weightClassUsecase: weightClassUsecase}
}
