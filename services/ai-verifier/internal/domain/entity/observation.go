package entity

import (
	"errors"
	"slices"
)

// Observation is what the model saw. nil or "unclear" means it could not tell.
type Observation struct {
	Summary      string
	Content      string
	LiftVisible  bool
	Exercise     string
	Reps         *int
	WeightKg     *float64
	SpotterTouch string
}

// Validate checks the values again: the schema guides the model but is not a guarantee.
// It also cuts a long summary.
func (observation *Observation) Validate() error {
	if !slices.Contains([]string{"training", "unrelated", "unclear"}, observation.Content) ||
		!slices.Contains([]string{"squat", "bench_press", "deadlift", "other", "unclear"}, observation.Exercise) ||
		!slices.Contains([]string{"yes", "no", "unclear"}, observation.SpotterTouch) {
		return errors.New("value outside the schema")
	}
	if observation.Reps != nil && *observation.Reps < 0 || observation.WeightKg != nil && *observation.WeightKg <= 0 {
		return errors.New("impossible reps or weight")
	}
	if summary := []rune(observation.Summary); len(summary) > 300 {
		observation.Summary = string(summary[:300])
	}
	return nil
}

func (observation Observation) LooksUnrelated() bool {
	return observation.Content == "unrelated" && !observation.LiftVisible
}
