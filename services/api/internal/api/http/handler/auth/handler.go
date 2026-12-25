package auth

import (
	"time"

	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"
	authusecase "kheun-Lift-backend-go/services/api/internal/usecase/auth"
)

// Register and ForgotPassword never answer sooner than this: only some emails wait for the mail API,
// so a fast answer would tell which emails are registered.
const otpAnswerDelay = 2 * time.Second

type Handler struct {
	authUsecase   *authusecase.Usecase
	sessionCookie middleware.SessionCookie
	registerSlots chan struct{}
	loginSlots    chan struct{}
}

func New(authUsecase *authusecase.Usecase, sessionCookie middleware.SessionCookie) *Handler {
	// Each argon2 hash uses ~64 MB RAM; login and sign-up each run at most 2 at once, others wait up to 5s.
	// Password reset has no limit here: it hashes only after a correct OTP.
	// Waiting longer would outlive the 15s WriteTimeout and create sessions/accounts nobody receives.
	return &Handler{
		authUsecase:   authUsecase,
		sessionCookie: sessionCookie,
		registerSlots: make(chan struct{}, 2),
		loginSlots:    make(chan struct{}, 2),
	}
}
