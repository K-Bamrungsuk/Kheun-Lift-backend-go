package main

import "math"

// Claim is what the user typed. It is never sent to the model, which could otherwise just agree.
type Claim struct {
	Exercise string  `json:"exercise"`
	WeightKg float64 `json:"weightKg"`
	Reps     int     `json:"reps"`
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
