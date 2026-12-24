package main

import (
	"errors"
	"math"
	"slices"
)

// Claim is what the user typed. It is never sent to the model, which could otherwise just agree.
type Claim struct {
	Exercise string  `json:"exercise"`
	WeightKg float64 `json:"weightKg"`
	Reps     int     `json:"reps"`
}

func (claim Claim) valid() bool {
	return slices.Contains([]string{"squat", "bench_press", "deadlift"}, claim.Exercise) &&
		claim.WeightKg > 0 && claim.WeightKg <= 1000 && claim.Reps > 0 && claim.Reps <= 100
}

// Observation is what the model saw.
type Observation struct {
	Summary      string   `json:"summary"`
	Content      string   `json:"content"`
	LiftVisible  bool     `json:"liftVisible"`
	Exercise     string   `json:"exercise"`
	Reps         *int     `json:"reps"`
	WeightKg     *float64 `json:"weightKg"`
	SpotterTouch string   `json:"spotterTouch"`
}

// validate checks the values again: the schema guides the model but is not a guarantee.
func (seen *Observation) validate() error {
	if !slices.Contains([]string{"training", "unrelated", "unclear"}, seen.Content) ||
		!slices.Contains([]string{"squat", "bench_press", "deadlift", "other", "unclear"}, seen.Exercise) ||
		!slices.Contains([]string{"yes", "no", "unclear"}, seen.SpotterTouch) {
		return errors.New("value outside the schema")
	}
	if seen.Reps != nil && *seen.Reps < 0 || seen.WeightKg != nil && *seen.WeightKg <= 0 {
		return errors.New("impossible reps or weight")
	}
	if summary := []rune(seen.Summary); len(summary) > 300 {
		seen.Summary = string(summary[:300])
	}
	return nil
}

// Flags compares the claim with what the model saw.
// nil or "unclear" means the model could not tell, so it never raises a mismatch.
func Flags(claim Claim, seen Observation, unrelated bool) []string {
	if unrelated {
		return []string{"unrelated_video"}
	}
	if !seen.LiftVisible {
		return []string{"video_unclear"}
	}
	flags := []string{}
	if seen.Exercise != "unclear" && seen.Exercise != claim.Exercise {
		flags = append(flags, "exercise_mismatch")
	}
	if seen.Reps != nil && *seen.Reps != claim.Reps {
		flags = append(flags, "reps_mismatch")
	}
	if seen.WeightKg != nil && math.Abs(*seen.WeightKg-claim.WeightKg) > claim.WeightKg*0.10 {
		flags = append(flags, "weight_mismatch")
	}
	if seen.SpotterTouch == "yes" {
		flags = append(flags, "spotter_touch")
	}
	return flags
}
