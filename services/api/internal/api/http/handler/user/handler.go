package user

import (
	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"
	userusecase "kheun-Lift-backend-go/services/api/internal/usecase/user"
)

type Handler struct {
	userUsecase   *userusecase.Usecase
	sessionCookie middleware.SessionCookie
}

func New(userUsecase *userusecase.Usecase, sessionCookie middleware.SessionCookie) *Handler {
	return &Handler{userUsecase: userUsecase, sessionCookie: sessionCookie}
}
