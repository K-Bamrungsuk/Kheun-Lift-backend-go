package entity

import "slices"

// Claim is what the user typed. It is never sent to the model, which could otherwise just agree.
type Claim struct {
	Exercise string
	WeightKg float64
	Reps     int
}

func (claim Claim) Valid() bool {
	return slices.Contains([]string{"squat", "bench_press", "deadlift"}, claim.Exercise) &&
		claim.WeightKg > 0 && claim.WeightKg <= 1000 && claim.Reps > 0 && claim.Reps <= 100
}
