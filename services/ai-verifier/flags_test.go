package main

import (
	"slices"
	"testing"
)

func TestFlags(t *testing.T) {
	claim := Claim{Exercise: "squat", WeightKg: 200, Reps: 3}
	tests := []struct {
		name      string
		seen      Observation
		unrelated bool
		want      []string
	}{
		{name: "match", seen: Observation{LiftVisible: true, Exercise: "squat", Reps: new(3), WeightKg: new(180.0), SpotterTouch: "no"}},
		{name: "model unsure", seen: Observation{LiftVisible: true, Exercise: "unclear", SpotterTouch: "unclear"}},
		{
			name: "everything differs",
			seen: Observation{LiftVisible: true, Exercise: "deadlift", Reps: new(2), WeightKg: new(179.0), SpotterTouch: "yes"},
			want: []string{"exercise_mismatch", "reps_mismatch", "weight_mismatch", "spotter_touch"},
		},
		{name: "no lift visible", seen: Observation{Exercise: "deadlift"}, want: []string{"video_unclear"}},
		{name: "unrelated", seen: Observation{Exercise: "other"}, unrelated: true, want: []string{"unrelated_video"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := Flags(claim, test.seen, test.unrelated); !slices.Equal(got, test.want) {
				t.Errorf("got %v, want %v", got, test.want)
			}
		})
	}
}
