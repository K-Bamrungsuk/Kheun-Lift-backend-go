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
