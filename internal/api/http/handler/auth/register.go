package auth

import (
	"errors"
	"log"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"kheun-Lift-backend-go/internal/api/http/middleware"
	"kheun-Lift-backend-go/internal/domain/errs"
	authusecase "kheun-Lift-backend-go/internal/usecase/auth"

	"github.com/gin-gonic/gin"
)

func validateRegister(input RegisterRequest) string {
	if usernameLength := utf8.RuneCountInString(input.Username); usernameLength < 1 || usernameLength > 20 {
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

func (handler *Handler) Register(c *gin.Context) {
	c.Header("Cache-Control", "no-store")

	var input RegisterRequest
	if !middleware.DecodeBody(c, &input) {
		return
	}

	input.Username = strings.TrimSpace(input.Username)
	// Mail providers ignore case, so Bob@ and bob@ must be one account.
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))

	if message := validateRegister(input); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": message,
		})
		return
	}

	select {
	case handler.registerSlots <- struct{}{}:
		defer func() { <-handler.registerSlots }()
	case <-c.Request.Context().Done():
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"message": "Registration is busy. Please try again.",
		})
		return
	case <-time.After(5 * time.Second):
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"message": "Registration is busy. Please try again.",
		})
		return
	}

	user, err := handler.authUsecase.Register(c.Request.Context(), authusecase.RegisterInput(input))
	if err != nil {
		if errors.Is(err, errs.ErrUserAlreadyRegistered) {
			c.JSON(http.StatusConflict, gin.H{
				"message": "Username or email is already registered.",
			})
			return
		}

		log.Printf("Create user failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unable to register.",
		})
		return
	}

	c.JSON(http.StatusCreated, map[string]any{
		"message": "Registration successful! Ready to smash your PR?",
		"data":    newUserResponse(user),
	})
}
