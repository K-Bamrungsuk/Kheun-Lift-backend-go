package videocheck

import (
	"slices"
	"testing"

	"kheun-Lift-backend-go/services/ai-verifier/internal/domain/entity"
)

func TestFlags(t *testing.T) {
	claim := entity.Claim{Exercise: "squat", WeightKg: 200, Reps: 3}
	tests := []struct {
		name        string
		observation entity.Observation
		unrelated   bool
		want        []string
	}{
		{name: "match", observation: entity.Observation{LiftVisible: true, Exercise: "squat", Reps: new(3), WeightKg: new(180.0), SpotterTouch: "no"}},
		{name: "model unsure", observation: entity.Observation{LiftVisible: true, Exercise: "unclear", SpotterTouch: "unclear"}},
		{
			name:        "everything differs",
			observation: entity.Observation{LiftVisible: true, Exercise: "deadlift", Reps: new(2), WeightKg: new(179.0), SpotterTouch: "yes"},
			want:        []string{"exercise_mismatch", "reps_mismatch", "weight_mismatch", "spotter_touch"},
		},
		{name: "no lift visible", observation: entity.Observation{Exercise: "deadlift"}, want: []string{"video_unclear"}},
		{name: "unrelated", observation: entity.Observation{Exercise: "other"}, unrelated: true, want: []string{"unrelated_video"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := Flags(claim, test.observation, test.unrelated); !slices.Equal(got, test.want) {
				t.Errorf("got %v, want %v", got, test.want)
			}
		})
	}
}
