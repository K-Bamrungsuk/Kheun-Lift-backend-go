package auth

import (
	"time"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
)

type RegisterRequest struct {
	Email string `json:"email"`
}

type VerifyRegistrationRequest struct {
	Email         string `json:"email"`
	OTP           string `json:"otp"`
	Password      string `json:"password"`
	TermsAccepted bool   `json:"termsAccepted"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

type ResetPasswordRequest struct {
	Email    string `json:"email"`
	OTP      string `json:"otp"`
	Password string `json:"password"`
}

type UserResponse struct {
	ID           int        `json:"id"`
	Username     string     `json:"username"`
	Email        string     `json:"email"`
	Role         string     `json:"role"`
	ProfileImage *string    `json:"profileImage"`
	BodyWeight   *float64   `json:"bodyWeight"`
	Height       *float64   `json:"height"`
	Gender       *string    `json:"gender"`
	DateOfBirth  *time.Time `json:"dateOfBirth"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
}

type LoginUserResponse struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

func newLoginUserResponse(user entity.LoginUser) LoginUserResponse {
	return LoginUserResponse(user)
}
