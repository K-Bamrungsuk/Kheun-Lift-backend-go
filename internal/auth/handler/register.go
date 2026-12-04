package handler

import (
	"errors"
	"log"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"kheun-Lift-backend-go/internal/auth/model"
	"kheun-Lift-backend-go/internal/auth/service"
	"kheun-Lift-backend-go/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func validateRegister(input model.RegisterInput) string {
	if n := utf8.RuneCountInString(input.Username); n < 1 || n > 20 {
		return "Username must be between 1 and 20 characters."
	}

	address, err := mail.ParseAddress(input.Email)
	if err != nil || address.Address != input.Email ||
		len(input.Email) > 254 ||
		strings.ContainsAny(input.Email, "\r\n") {
		return "Please enter a valid email address."
	}

	if utf8.RuneCountInString(input.Password) < 6 {
		return "Password must be at least 6 characters."
	}
	if len(input.Password) > 1024 {
		return "Password must be at most 1024 bytes."
	}

	return ""
}

func NewRegisterHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	// Each argon2 hash uses ~64 MB RAM; at most 2 per handler (4 total) run at once, others wait up to 5s.
	// Waiting longer would outlive the 15s WriteTimeout and create sessions/accounts nobody receives.
	hashSlots := make(chan struct{}, 2)

	return func(c *gin.Context) {
		var input model.RegisterInput
		if !middleware.DecodeBody(c, &input) {
			return
		}

		input.Username = strings.TrimSpace(input.Username)
		// Mail providers ignore case, so Bob@ and bob@ must be one account.
		input.Email = strings.ToLower(strings.TrimSpace(input.Email))

		if message := validateRegister(input); message != "" {
			c.JSON(http.StatusBadRequest, map[string]string{
				"message": message,
			})
			return
		}

		select {
		case hashSlots <- struct{}{}:
			defer func() { <-hashSlots }()
		case <-c.Request.Context().Done():
			c.JSON(http.StatusServiceUnavailable, map[string]string{
				"message": "Registration is busy. Please try again.",
			})
			return
		case <-time.After(5 * time.Second):
			c.JSON(http.StatusServiceUnavailable, map[string]string{
				"message": "Registration is busy. Please try again.",
			})
			return
		}

		user, err := service.RegisterUser(c.Request.Context(), pool, input)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				c.JSON(http.StatusConflict, map[string]string{
					"message": "Username or email is already registered.",
				})
				return
			}

			log.Printf("Create user failed: %v", err)
			c.JSON(http.StatusInternalServerError, map[string]string{
				"message": "Unable to register.",
			})
			return
		}

		c.JSON(http.StatusCreated, map[string]any{
			"message": "Registration successful! Ready to smash your PR?",
			"data":    user,
		})
	}
}
