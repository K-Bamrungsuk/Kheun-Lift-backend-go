package model

import (
	"time"

	exercisemodel "kheun-Lift-backend-go/internal/exercises/model"
	weightclassmodel "kheun-Lift-backend-go/internal/weightclasses/model"
)

type LeaderboardEntry struct {
	ID            int       `json:"id"`
	UserID        int       `json:"userId"`
	ExerciseID    int       `json:"exerciseId"`
	WeightClassID int       `json:"weightClassId"`
	Weight        float64   `json:"weight"`
	Reps          int       `json:"reps"`
	Caption       *string   `json:"caption"`
	VideoURL      *string   `json:"videoUrl"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
	Rank          int       `json:"rank"`
	User          struct {
		ID           int      `json:"id"`
		Username     string   `json:"username"`
		ProfileImage *string  `json:"profileImage"`
		Gender       *string  `json:"gender"`
		BodyWeight   *float64 `json:"bodyWeight"`
	} `json:"user"`
	Exercise    exercisemodel.Exercise       `json:"exercise"`
	WeightClass weightclassmodel.WeightClass `json:"weightClass"`
}

type Standing struct {
	ExerciseID int `json:"exerciseId"`
	Exercise   struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"exercise"`
	WeightClass *struct {
		ID     int    `json:"id"`
		Name   string `json:"name"`
		Gender string `json:"gender"`
	} `json:"weightClass"` // null when the board is not filtered by class
	Total  int               `json:"total"`
	Me     *LeaderboardEntry `json:"me"`
	Above  *LeaderboardEntry `json:"above"`
	Below  *LeaderboardEntry `json:"below"`
	Top    *LeaderboardEntry `json:"top"`
	Median *LeaderboardEntry `json:"median"`
}

type RandomLeaderboard struct {
	ExerciseID    int32              `json:"exerciseId"`
	WeightClassID int32              `json:"weightClassId"`
	Leaderboards  []LeaderboardEntry `json:"leaderboards"`
}
