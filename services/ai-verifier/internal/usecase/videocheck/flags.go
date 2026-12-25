package videocheck

import (
	"math"

	"kheun-Lift-backend-go/services/ai-verifier/internal/domain/entity"
)

// Flags compares the claim with what the model saw.
// nil or "unclear" means the model could not tell, so it never raises a mismatch.
func Flags(claim entity.Claim, observation entity.Observation, unrelated bool) []string {
	if unrelated {
		return []string{"unrelated_video"}
	}
	if !observation.LiftVisible {
		return []string{"video_unclear"}
	}
	flags := []string{}
	if observation.Exercise != "unclear" && observation.Exercise != claim.Exercise {
		flags = append(flags, "exercise_mismatch")
	}
	if observation.Reps != nil && *observation.Reps != claim.Reps {
		flags = append(flags, "reps_mismatch")
	}
	if observation.WeightKg != nil && math.Abs(*observation.WeightKg-claim.WeightKg) > claim.WeightKg*0.10 {
		flags = append(flags, "weight_mismatch")
	}
	if observation.SpotterTouch == "yes" {
		flags = append(flags, "spotter_touch")
	}
	return flags
}
