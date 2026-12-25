package auth

import (
	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"
	authusecase "kheun-Lift-backend-go/services/api/internal/usecase/auth"
)

type Handler struct {
	authUsecase   *authusecase.Usecase
	sessionCookie middleware.SessionCookie
	registerSlots chan struct{}
	loginSlots    chan struct{}
}

func New(authUsecase *authusecase.Usecase, sessionCookie middleware.SessionCookie) *Handler {
	// Each argon2 hash uses ~64 MB RAM; at most 2 per endpoint (4 total) run at once, others wait up to 5s.
	// Waiting longer would outlive the 15s WriteTimeout and create sessions/accounts nobody receives.
	return &Handler{
		authUsecase:   authUsecase,
		sessionCookie: sessionCookie,
		registerSlots: make(chan struct{}, 2),
		loginSlots:    make(chan struct{}, 2),
	}
}
