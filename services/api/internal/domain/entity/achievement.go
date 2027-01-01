package entity

import "time"

type Achievement struct {
	ID          int
	Name        string
	Description string
	UnlockedAt  *time.Time // nil: the user has not unlocked it
}

// UserAchievements has only the unlocked ones. Total counts every achievement.
type UserAchievements struct {
	Achievements []Achievement
	Total        int
}

// AchievementRule unlocks an achievement when its metric reaches the threshold.
type AchievementRule struct {
	AchievementID int
	Metric        string // lift_count, weight, bodyweight_ratio or total
	ExerciseID    int    // 0 when the metric is not about one exercise
	Threshold     float64
}

// Exercise ids set by the migrations.
const (
	squatID      = 1
	benchPressID = 2
	deadliftID   = 3
)

// ReachedAchievements returns the achievements that the verified lifts of one user are enough for.
// shortcut: plain float comparisons, exact at the web form's 0.5 kg steps; round first if finer weights are allowed.
func ReachedAchievements(rules []AchievementRule, lifts []Lift) []int {
	type metric struct {
		name       string
		exerciseID int
	}
	best := map[metric]float64{{"lift_count", 0}: float64(len(lifts))}
	for _, lift := range lifts {
		weight, ratio := metric{"weight", lift.ExerciseID}, metric{"bodyweight_ratio", lift.ExerciseID}
		best[weight] = max(best[weight], lift.Weight)
		if lift.BodyWeight != nil { // nil on lifts older than the column
			best[ratio] = max(best[ratio], lift.Weight / *lift.BodyWeight)
		}
	}
	squat, benchPress, deadlift := best[metric{"weight", squatID}], best[metric{"weight", benchPressID}], best[metric{"weight", deadliftID}]
	if squat > 0 && benchPress > 0 && deadlift > 0 {
		best[metric{"total", 0}] = squat + benchPress + deadlift
	}

	var reached []int
	for _, rule := range rules {
		value, measured := best[metric{rule.Metric, rule.ExerciseID}]
		if measured && value >= rule.Threshold {
			reached = append(reached, rule.AchievementID)
		}
	}
	return reached
}
