package entity

import "time"

type Lift struct {
	ID             int
	UserID         int
	ExerciseID     int
	WeightClassID  int
	Weight         float64
	Reps           int
	BodyWeight     *float64
	Caption        *string
	VideoURL       *string
	Status         string
	RejectCategory *string
	RejectReason   *string
	RetiredAt      *time.Time // set when the owner changed weight class: off the leaderboard for good
	CreatedAt      time.Time
	UpdatedAt      time.Time
	User           struct {
		Username     string
		ProfileImage *string
	}
	Exercise struct {
		ID   int
		Name string
	}
	WeightClass struct {
		ID     int
		Name   string
		Gender string
	}
}

type Reviewer struct {
	ID       int
	Username string
}

// LiftForAdmin keeps review data out of Lift, so non-admin responses cannot carry it.
type LiftForAdmin struct {
	Lift
	ReviewedAt *time.Time
	Reviewer   *Reviewer
	DeletedAt  *time.Time
	Email      string          // the owner's
	VideoCheck *LiftVideoCheck // nil when the lift was never queued
}

// LiftQueryForAdmin is how the lift queue is filtered and ordered. A nil filter or an empty search matches all.
type LiftQueryForAdmin struct {
	Search        string // the owner
	Status        *string
	ExerciseID    *int32
	Gender        *string
	WeightClassID *int32  // the class when the lift was posted
	AI            *string // flagged, unflagged, failed, none (no result yet or skipped) or one flag
	Retired       *bool
	Sort          string // newest, oldest or reviewed
}

// UserLiftCounts is one user's lifts by status.
type UserLiftCounts struct {
	Pending  int
	Verified int
	Rejected int
	Revoked  int
	Deleted  int // deleted lifts of any status; the others exclude them
}

type LiftPageForAdmin struct {
	Lifts    []LiftForAdmin
	Total    int
	PageSize int
	Counts   UserLiftCounts
}

type LiftStatusCounts struct {
	Pending  int
	Verified int
	Rejected int
	Revoked  int
}

type LiftQueueForAdmin struct {
	Lifts    []LiftForAdmin
	Total    int
	PageSize int
	Counts   LiftStatusCounts

	WeightClassCounts []WeightClassCount
}
