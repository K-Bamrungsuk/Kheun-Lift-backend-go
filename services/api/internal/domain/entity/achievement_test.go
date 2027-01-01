package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReachedAchievements(t *testing.T) {
	const firstRep, bigThree, bench1x, squat15x, deadlift2x, club300, club500, deadlift100 = 1, 2, 3, 4, 5, 6, 7, 8
	rules := []AchievementRule{
		{AchievementID: firstRep, Metric: "lift_count", Threshold: 1},
		{AchievementID: bigThree, Metric: "total", Threshold: 0},
		{AchievementID: bench1x, Metric: "bodyweight_ratio", ExerciseID: benchPressID, Threshold: 1},
		{AchievementID: squat15x, Metric: "bodyweight_ratio", ExerciseID: squatID, Threshold: 1.5},
		{AchievementID: deadlift2x, Metric: "bodyweight_ratio", ExerciseID: deadliftID, Threshold: 2},
		{AchievementID: club300, Metric: "total", Threshold: 300},
		{AchievementID: club500, Metric: "total", Threshold: 500},
		{AchievementID: deadlift100, Metric: "weight", ExerciseID: deadliftID, Threshold: 100},
	}

	bodyWeight := 80.0
	lift := func(exerciseID int, weight float64) Lift {
		return Lift{ExerciseID: exerciseID, Weight: weight, BodyWeight: &bodyWeight}
	}
	oldLift := func(exerciseID int, weight float64) Lift { return Lift{ExerciseID: exerciseID, Weight: weight} }

	tests := []struct {
		name  string
		lifts []Lift
		want  []int
	}{
		{name: "no lifts"},
		{
			name:  "exactly at each ratio",
			lifts: []Lift{lift(squatID, 120), lift(benchPressID, 80), lift(deadliftID, 160)},
			want:  []int{firstRep, bigThree, bench1x, squat15x, deadlift2x, club300, deadlift100},
		},
		{
			name:  "just below each rule, and a second squat does not add up",
			lifts: []Lift{lift(squatID, 119.5), lift(squatID, 90), lift(benchPressID, 79.5), lift(deadliftID, 99.5)},
			want:  []int{firstRep, bigThree},
		},
		{
			name:  "exactly 500, without a body weight",
			lifts: []Lift{oldLift(squatID, 180), oldLift(benchPressID, 120), oldLift(deadliftID, 200)},
			want:  []int{firstRep, bigThree, club300, club500, deadlift100},
		},
		{
			name:  "over 300 with two exercises, and exactly 100",
			lifts: []Lift{oldLift(squatID, 250), oldLift(deadliftID, 100)},
			want:  []int{firstRep, deadlift100},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, ReachedAchievements(rules, test.lifts))
		})
	}
}
