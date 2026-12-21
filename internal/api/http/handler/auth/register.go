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

	"github.com/gin-gonic/gin"
)

func validateEmail(email string) string {
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email ||
		len(email) > 254 ||
		strings.ContainsAny(email, "\r\n") {
		return "Please enter a valid email address."
	}
	return ""
}

func validatePassword(password string) string {
	if utf8.RuneCountInString(password) < 6 {
		return "Password must be at least 6 characters."
	}
	if len(password) > 1024 {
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

	// Mail providers ignore case, so Bob@ and bob@ must be one account.
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	if message := validateEmail(input.Email); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": message})
		return
	}

	if err := handler.authUsecase.Register(c.Request.Context(), input.Email); err != nil {
		log.Printf("Request sign-up code failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Unable to send sign-up code."})
		return
	}

	// Same answer for a registered email, cooldown and daily cap, so it never reveals which emails exist.
	c.JSON(http.StatusOK, gin.H{"message": "If this email is not registered yet, we sent a 6-digit code."})
}

func (handler *Handler) VerifyRegistration(c *gin.Context) {
	c.Header("Cache-Control", "no-store")

	var input VerifyRegistrationRequest
	if !middleware.DecodeBody(c, &input) {
		return
	}

	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	input.Code = strings.TrimSpace(input.Code)

	if message := validateEmail(input.Email); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": message})
		return
	}
	if message := validatePassword(input.Password); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": message})
		return
	}
	if !isSixDigits(input.Code) {
		c.JSON(http.StatusBadRequest, gin.H{"message": errs.ErrSignupCodeInvalid.Error()})
		return
	}

	select {
	case handler.registerSlots <- struct{}{}:
		defer func() { <-handler.registerSlots }()
	case <-c.Request.Context().Done():
		c.JSON(http.StatusServiceUnavailable, gin.H{"message": "Registration is busy. Please try again."})
		return
	case <-time.After(5 * time.Second):
		c.JSON(http.StatusServiceUnavailable, gin.H{"message": "Registration is busy. Please try again."})
		return
	}

	result, err := handler.authUsecase.VerifyRegistration(c.Request.Context(), input.Email, input.Code, input.Password)
	switch {
	case errors.Is(err, errs.ErrSignupCodeInvalid):
		c.JSON(http.StatusBadRequest, gin.H{"message": errs.ErrSignupCodeInvalid.Error()})
		return
	case errors.Is(err, errs.ErrUserAlreadyRegistered):
		c.JSON(http.StatusConflict, gin.H{"message": errs.ErrUserAlreadyRegistered.Error()})
		return
	case err != nil:
		log.Printf("Verify sign-up failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Unable to register."})
		return
	}

	handler.sessionCookie.Set(c.Writer, result.Token, result.ExpiresAt)
	c.JSON(http.StatusCreated, gin.H{
		"message": "Registration successful! Ready to smash your PR?",
		"data":    newLoginUserResponse(result.User),
	})
}
