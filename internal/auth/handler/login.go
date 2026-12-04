package handler

import (
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"kheun-Lift-backend-go/internal/auth/model"
	"kheun-Lift-backend-go/internal/auth/service"
	"kheun-Lift-backend-go/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewLoginHandler(pool *pgxpool.Pool, cookie middleware.SessionCookie) gin.HandlerFunc {
	// Each argon2 hash uses ~64 MB RAM; at most 2 per handler (4 total) run at once, others wait up to 5s.
	// Waiting longer would outlive the 15s WriteTimeout and create sessions/accounts nobody receives.
	hashSlots := make(chan struct{}, 2)

	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")

		fail := func(status int, message string) {
			c.JSON(status, map[string]string{
				"message": message,
			})
		}

		var input model.LoginInput
		if !middleware.DecodeBody(c, &input) {
			return
		}

		input.Email = strings.ToLower(strings.TrimSpace(input.Email))
		if input.Email == "" || len(input.Email) > 254 ||
			input.Password == "" || len(input.Password) > 1024 {
			fail(http.StatusBadRequest, "Email and password are required within allowed lengths.")
			return
		}

		select {
		case hashSlots <- struct{}{}:
			defer func() { <-hashSlots }()
		case <-c.Request.Context().Done():
			fail(http.StatusServiceUnavailable, "Login is busy. Please try again.")
			return
		case <-time.After(5 * time.Second):
			fail(http.StatusServiceUnavailable, "Login is busy. Please try again.")
			return
		}

		result, err := service.Login(c.Request.Context(), pool, input)
		if errors.Is(err, service.ErrInvalidCredentials) {
			fail(http.StatusUnauthorized, "Invalid email or password.")
			return
		}

		if err != nil {
			log.Printf("Login failed: %v", err)
			fail(http.StatusInternalServerError, "Unable to login.")
			return
		}

		cookie.Set(c.Writer, result.Token, result.ExpiresAt)
		c.JSON(http.StatusOK, map[string]any{
			"message": "Welcome! Ready to update your PRs?",
			"data":    result.User,
		})
	}
}
