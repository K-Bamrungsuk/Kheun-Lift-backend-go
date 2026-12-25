package lift

import (
	"time"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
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

// Admin only

type ReviewerResponse struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}

type LiftOwnerResponse struct {
	Username     string  `json:"username"`
	ProfileImage *string `json:"profileImage"`
	Email        string  `json:"email"`
}

type LiftForAdminResponse struct {
	LiftResponse
	// Shallower than LiftResponse.User, so it replaces that "user" key.
	User       LiftOwnerResponse `json:"user"`
	ReviewedAt *time.Time        `json:"reviewedAt"`
	Reviewer   *ReviewerResponse `json:"reviewer"`
	DeletedAt  *time.Time        `json:"deletedAt"`
}

func newLiftForAdminResponse(lift entity.LiftForAdmin) LiftForAdminResponse {
	return LiftForAdminResponse{
		LiftResponse: newLiftResponse(lift.Lift),
		User:         LiftOwnerResponse{Username: lift.User.Username, ProfileImage: lift.User.ProfileImage, Email: lift.Email},
		ReviewedAt:   lift.ReviewedAt,
		Reviewer:     (*ReviewerResponse)(lift.Reviewer),
		DeletedAt:    lift.DeletedAt,
	}
}

type UserLiftCountsResponse struct {
	Pending  int `json:"pending"`
	Verified int `json:"verified"`
	Rejected int `json:"rejected"`
	Revoked  int `json:"revoked"`
	Deleted  int `json:"deleted"`
}

type LiftPageForAdminResponse struct {
	Lifts    []LiftForAdminResponse `json:"lifts"`
	Total    int                    `json:"total"`
	PageSize int                    `json:"pageSize"`
	Counts   UserLiftCountsResponse `json:"counts"`
}

func newLiftForAdminResponses(lifts []entity.LiftForAdmin) []LiftForAdminResponse {
	responses := make([]LiftForAdminResponse, 0, len(lifts))
	for _, lift := range lifts {
		responses = append(responses, newLiftForAdminResponse(lift))
	}
	return responses
}

func newLiftPageForAdminResponse(page entity.LiftPageForAdmin) LiftPageForAdminResponse {
	return LiftPageForAdminResponse{
		Lifts:    newLiftForAdminResponses(page.Lifts),
		Total:    page.Total,
		PageSize: page.PageSize,
		Counts:   UserLiftCountsResponse(page.Counts),
	}
}

type LiftStatusCountsResponse struct {
	Pending  int `json:"pending"`
	Verified int `json:"verified"`
	Rejected int `json:"rejected"`
	Revoked  int `json:"revoked"`
}

type LiftQueueForAdminResponse struct {
	Lifts    []LiftForAdminResponse   `json:"lifts"`
	Total    int                      `json:"total"`
	PageSize int                      `json:"pageSize"`
	Counts   LiftStatusCountsResponse `json:"counts"`
}

func newLiftQueueForAdminResponse(queue entity.LiftQueueForAdmin) LiftQueueForAdminResponse {
	return LiftQueueForAdminResponse{
		Lifts:    newLiftForAdminResponses(queue.Lifts),
		Total:    queue.Total,
		PageSize: queue.PageSize,
		Counts:   LiftStatusCountsResponse(queue.Counts),
	}
}

type UpdateLiftStatusRequest struct {
	CurrentStatus string  `json:"currentStatus"`
	Status        string  `json:"status"`
	Category      *string `json:"category"`
	Reason        *string `json:"reason"`
}
