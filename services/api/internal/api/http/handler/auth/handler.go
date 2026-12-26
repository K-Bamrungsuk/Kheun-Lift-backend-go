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
	loginSlots    chan struct{}
	loginFailures *middleware.RateLimiter
}

func New(authUsecase *authusecase.Usecase, sessionCookie middleware.SessionCookie) *Handler {
	// Each argon2 hash uses ~64 MB RAM, so at most 2 logins run at once; others wait up to 5s.
	// Waiting longer would outlive the 15s WriteTimeout and create sessions nobody receives.
	// Sign-up and password reset have no limit here: they hash only after a correct OTP.
	return &Handler{
		authUsecase:   authUsecase,
		sessionCookie: sessionCookie,
		loginSlots:    make(chan struct{}, 2),
		loginFailures: middleware.NewRateLimiter(5, 15*time.Minute),
	}
}
