package entity

import "time"

type User struct {
	ID           int
	Username     string
	Email        string
	Role         string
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

type PublicUser struct {
	ID           int
	Username     string
	ProfileImage *string
	Gender       *string
	BodyWeight   *float64
	Height       *float64
}

type UserUpdate struct {
	Username     *string
	ProfileImage *string
	BodyWeight   *float64
	Height       *float64
	Gender       *string
	DateOfBirth  *time.Time

	// A nil pointer means "keep the old value", so clearing needs its own flag.
	ClearHeight      bool
	ClearDateOfBirth bool
}

// Admin only

// UserForAdmin leaves out the password and date of birth.
type UserForAdmin struct {
	ID           int
	Username     string
	Email        string
	ProfileImage *string
	Role         string
	Gender       *string
	BodyWeight   *float64
	CreatedAt    time.Time
	WeightClass  *struct { // nil when the profile is incomplete or no class matches
		ID     int
		Name   string
		Gender string
	}
	LiftCounts struct {
		Pending  int
		Verified int
		Rejected int
		Revoked  int
		Deleted  int // deleted lifts of any status; the others exclude them
	}
}

// UserQueryForAdmin is how the user list is filtered and ordered. A nil filter or an empty search matches all.
type UserQueryForAdmin struct {
	Search        string
	Gender        *string
	WeightClassID *int32 // the current class
	NoWeightClass bool
	LiftStatus    *string // has at least one lift with this status that is not deleted
	Role          *string
	Sort          string // newest, oldest, pending (most pending lifts first) or name
}

type UserPageForAdmin struct {
	Users    []UserForAdmin
	Total    int
	PageSize int

	WeightClassCounts []WeightClassCount
}
