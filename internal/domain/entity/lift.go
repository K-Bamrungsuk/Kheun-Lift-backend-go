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
	Email      string // the owner's
}

type LiftPageForAdmin struct {
	Lifts    []LiftForAdmin
	Total    int
	PageSize int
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
}
