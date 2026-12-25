package auth

import (
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"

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

	answerAt := time.After(otpAnswerDelay)
	if err := handler.authUsecase.ForgotPassword(c.Request.Context(), input.Email); err != nil {
		log.Printf("Request password reset failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Unable to send reset OTP."})
		return
	}

	<-answerAt
	// Same answer for unknown emails, cooldown and daily cap, so it never reveals which emails exist.
	c.JSON(http.StatusOK, gin.H{"message": "If the email is registered, a reset OTP has been sent."})
}

func (handler *Handler) ResetPassword(c *gin.Context) {
	c.Header("Cache-Control", "no-store")

	var input ResetPasswordRequest
	if !middleware.DecodeBody(c, &input) {
		return
	}

	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	input.OTP = strings.TrimSpace(input.OTP)

	if message := validateEmail(input.Email); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": message})
		return
	}
	if message := validatePassword(input.Password); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": message})
		return
	}
	if !isSixDigits(input.OTP) {
		c.JSON(http.StatusBadRequest, gin.H{"message": errs.ErrResetOTPInvalid.Error()})
		return
	}

	err := handler.authUsecase.ResetPassword(c.Request.Context(), input.Email, input.OTP, input.Password)
	if errors.Is(err, errs.ErrResetOTPInvalid) {
		c.JSON(http.StatusBadRequest, gin.H{"message": errs.ErrResetOTPInvalid.Error()})
		return
	}
	if err != nil {
		log.Printf("Reset password failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Unable to reset password."})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Password updated. Please login."})
}

func isSixDigits(otp string) bool {
	if len(otp) != 6 {
		return false
	}
	for _, char := range otp {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}
