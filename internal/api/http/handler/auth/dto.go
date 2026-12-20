package auth

import (
	"time"

	"kheun-Lift-backend-go/internal/domain/entity"
)

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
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
	Code     string `json:"code"`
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

func newUserResponse(user entity.User) UserResponse {
	// Struct conversion ignores tags; it stops compiling if the entity and DTO fields differ.
	return UserResponse(user)
}

func newLoginUserResponse(user entity.LoginUser) LoginUserResponse {
	return LoginUserResponse(user)
}
