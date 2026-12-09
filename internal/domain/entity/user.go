package entity

import "time"

type User struct {
	ID           int
	Username     string
	Email        string
	ProfileImage *string
	BodyWeight   *float64
	Height       *float64
	Gender       *string
	DateOfBirth  *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type LoginUser struct {
	ID       int
	Username string
	Email    string
}

type Session struct {
	User      User
	TokenHash [32]byte
}
