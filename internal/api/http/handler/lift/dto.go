package lift

import (
	"time"

	"kheun-Lift-backend-go/internal/domain/entity"
)

type CreateLiftRequest struct {
	ExerciseID int32   `json:"exerciseId"`
	Weight     float64 `json:"weight"`
	Reps       int32   `json:"reps"`
	Caption    *string `json:"caption"`
	VideoURL   *string `json:"videoUrl"`
}

type UpdateLiftRequest struct {
	Caption *string `json:"caption"`
}

type LiftRecordResponse struct {
	ID            int       `json:"id"`
	UserID        int       `json:"userId"`
	ExerciseID    int       `json:"exerciseId"`
	WeightClassID int       `json:"weightClassId"`
	Weight        float64   `json:"weight"`
	Reps          int       `json:"reps"`
	BodyWeight    *float64  `json:"bodyWeight"`
	Caption       *string   `json:"caption"`
	VideoURL      *string   `json:"videoUrl"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
	User          struct {
		Username     string  `json:"username"`
		ProfileImage *string `json:"profileImage"`
	} `json:"user"`
	Exercise struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"exercise"`
	WeightClass struct {
		ID     int    `json:"id"`
		Name   string `json:"name"`
		Gender string `json:"gender"`
	} `json:"weightClass"`
}

func newLiftRecordResponse(record entity.LiftRecord) LiftRecordResponse {
	// Struct conversion ignores tags; it stops compiling if the entity and DTO fields differ.
	return LiftRecordResponse(record)
}

func newLiftRecordResponses(records []entity.LiftRecord) []LiftRecordResponse {
	responses := make([]LiftRecordResponse, 0, len(records))
	for _, record := range records {
		responses = append(responses, newLiftRecordResponse(record))
	}
	return responses
}
