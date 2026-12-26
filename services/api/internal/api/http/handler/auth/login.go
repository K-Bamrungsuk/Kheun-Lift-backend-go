package auth

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"
	authusecase "kheun-Lift-backend-go/services/api/internal/usecase/auth"

	"github.com/gin-gonic/gin"
)

func (handler *Handler) Login(c *gin.Context) {
	c.Header("Cache-Control", "no-store")

	fail := func(status int, message string) {
		c.JSON(status, gin.H{
			"message": message,
		})
	}

	var input LoginRequest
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
	case handler.loginSlots <- struct{}{}:
		defer func() { <-handler.loginSlots }()
	case <-c.Request.Context().Done():
		fail(http.StatusServiceUnavailable, "Login is busy. Please try again.")
		return
	case <-time.After(5 * time.Second):
		fail(http.StatusServiceUnavailable, "Login is busy. Please try again.")
		return
	}

	// Per IP and email: people on one WiFi do not block each other, and a stranger cannot lock someone out.
	failureKey := c.ClientIP() + " " + input.Email
	if !handler.loginFailures.Take(c, failureKey) {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	result, err := handler.authUsecase.Login(ctx, authusecase.LoginInput(input))
	if errors.Is(err, errs.ErrInvalidCredentials) {
		fail(http.StatusUnauthorized, "Invalid email or password.")
		return
	}
	handler.loginFailures.Refund(failureKey) // only wrong passwords count

	if err != nil {
		log.Printf("Login failed: %v", err)
		fail(http.StatusInternalServerError, "Unable to login.")
		return
	}

	handler.sessionCookie.Set(c.Writer, result.Token, result.ExpiresAt)
	c.JSON(http.StatusOK, map[string]any{
		"message": "Welcome! Ready to update your PRs?",
		"data":    newLoginUserResponse(result.User),
	})
}
