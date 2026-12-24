package user

import (
	"kheun-Lift-backend-go/internal/api/http/middleware"
	userusecase "kheun-Lift-backend-go/internal/usecase/user"
)

type Handler struct {
	userUsecase   *userusecase.Usecase
	sessionCookie middleware.SessionCookie
}

func New(userUsecase *userusecase.Usecase, sessionCookie middleware.SessionCookie) *Handler {
	return &Handler{userUsecase: userUsecase, sessionCookie: sessionCookie}
}
