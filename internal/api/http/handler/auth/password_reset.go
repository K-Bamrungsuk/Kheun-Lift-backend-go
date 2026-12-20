package auth

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"kheun-Lift-backend-go/internal/api/http/middleware"
	"kheun-Lift-backend-go/internal/domain/errs"

	"github.com/gin-gonic/gin"
)

func (handler *Handler) ForgotPassword(c *gin.Context) {
	c.Header("Cache-Control", "no-store")

	var input ForgotPasswordRequest
	if !middleware.DecodeBody(c, &input) {
		return
	}

	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	if message := validateEmail(input.Email); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": message})
		return
	}

	if err := handler.authUsecase.ForgotPassword(c.Request.Context(), input.Email); err != nil {
		log.Printf("Request password reset failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Unable to send reset code."})
		return
	}

	// Same answer for unknown emails, cooldown and daily cap, so it never reveals which emails exist.
	c.JSON(http.StatusOK, gin.H{"message": "If the email is registered, a reset code has been sent."})
}

func (handler *Handler) ResetPassword(c *gin.Context) {
	c.Header("Cache-Control", "no-store")

	var input ResetPasswordRequest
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
		c.JSON(http.StatusBadRequest, gin.H{"message": errs.ErrResetCodeInvalid.Error()})
		return
	}

	err := handler.authUsecase.ResetPassword(c.Request.Context(), input.Email, input.Code, input.Password)
	if errors.Is(err, errs.ErrResetCodeInvalid) {
		c.JSON(http.StatusBadRequest, gin.H{"message": errs.ErrResetCodeInvalid.Error()})
		return
	}
	if err != nil {
		log.Printf("Reset password failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Unable to reset password."})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Password updated. Please login."})
}

func isSixDigits(code string) bool {
	if len(code) != 6 {
		return false
	}
	for _, char := range code {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}
