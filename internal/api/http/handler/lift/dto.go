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

type LiftResponse struct {
	ID             int       `json:"id"`
	UserID         int       `json:"userId"`
	ExerciseID     int       `json:"exerciseId"`
	WeightClassID  int       `json:"weightClassId"`
	Weight         float64   `json:"weight"`
	Reps           int       `json:"reps"`
	BodyWeight     *float64  `json:"bodyWeight"`
	Caption        *string   `json:"caption"`
	VideoURL       *string   `json:"videoUrl"`
	Status         string    `json:"status"`
	RejectCategory *string   `json:"rejectCategory"`
	RejectReason   *string   `json:"rejectReason"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
	User           struct {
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

func newLiftResponse(lift entity.Lift) LiftResponse {
	// Struct conversion ignores tags; it stops compiling if the entity and DTO fields differ.
	return LiftResponse(lift)
}

func newLiftResponses(lifts []entity.Lift) []LiftResponse {
	responses := make([]LiftResponse, 0, len(lifts))
	for _, lift := range lifts {
		responses = append(responses, newLiftResponse(lift))
	}
	return responses
}

type UpdateLiftStatusRequest struct {
	Status   string  `json:"status"`
	Category *string `json:"category"`
	Reason   *string `json:"reason"`
}
