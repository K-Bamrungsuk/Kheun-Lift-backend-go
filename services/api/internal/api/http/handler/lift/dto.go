package lift

import (
	"encoding/json"
	"time"

	weightclasshandler "kheun-Lift-backend-go/services/api/internal/api/http/handler/weightclass"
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
	ID             int        `json:"id"`
	UserID         int        `json:"userId"`
	ExerciseID     int        `json:"exerciseId"`
	WeightClassID  int        `json:"weightClassId"`
	Weight         float64    `json:"weight"`
	Reps           int        `json:"reps"`
	BodyWeight     *float64   `json:"bodyWeight"`
	Caption        *string    `json:"caption"`
	VideoURL       *string    `json:"videoUrl"`
	Status         string     `json:"status"`
	RejectCategory *string    `json:"rejectCategory"`
	RejectReason   *string    `json:"rejectReason"`
	RetiredAt      *time.Time `json:"retiredAt"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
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

type LiftVideoCheckResponse struct {
	Status       string          `json:"status"`
	Flags        []string        `json:"flags"`
	Observation  json.RawMessage `json:"observation"`
	ErrorCode    *string         `json:"errorCode"`
	AutoRejected bool            `json:"autoRejected"`
	Attempts     int             `json:"attempts"`
	CheckedAt    *time.Time      `json:"checkedAt"`
}

type LiftForAdminResponse struct {
	LiftResponse
	// Shallower than LiftResponse.User, so it replaces that "user" key.
	User       LiftOwnerResponse       `json:"user"`
	ReviewedAt *time.Time              `json:"reviewedAt"`
	Reviewer   *ReviewerResponse       `json:"reviewer"`
	DeletedAt  *time.Time              `json:"deletedAt"`
	VideoCheck *LiftVideoCheckResponse `json:"videoCheck"`
}

func newLiftForAdminResponse(lift entity.LiftForAdmin) LiftForAdminResponse {
	videoCheck := (*LiftVideoCheckResponse)(lift.VideoCheck)
	if videoCheck != nil && videoCheck.Flags == nil {
		videoCheck.Flags = []string{} // not checked yet: [] instead of null
	}
	return LiftForAdminResponse{
		LiftResponse: newLiftResponse(lift.Lift),
		User:         LiftOwnerResponse{Username: lift.User.Username, ProfileImage: lift.User.ProfileImage, Email: lift.Email},
		ReviewedAt:   lift.ReviewedAt,
		Reviewer:     (*ReviewerResponse)(lift.Reviewer),
		DeletedAt:    lift.DeletedAt,
		VideoCheck:   videoCheck,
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

	WeightClassCounts []weightclasshandler.WeightClassCountResponse `json:"weightClassCounts"`
}

func newLiftQueueForAdminResponse(queue entity.LiftQueueForAdmin) LiftQueueForAdminResponse {
	return LiftQueueForAdminResponse{
		Lifts:    newLiftForAdminResponses(queue.Lifts),
		Total:    queue.Total,
		PageSize: queue.PageSize,
		Counts:   LiftStatusCountsResponse(queue.Counts),

		WeightClassCounts: weightclasshandler.NewWeightClassCountResponses(queue.WeightClassCounts),
	}
}

type LiftVideoCheckLogResponse struct {
	ID            int                  `json:"id"`
	Attempt       int                  `json:"attempt"`
	Outcome       string               `json:"outcome"`
	DurationMs    int                  `json:"durationMs"`
	Model         *string              `json:"model"`
	PromptVersion *string              `json:"promptVersion"`
	CreatedAt     time.Time            `json:"createdAt"`
	Lift          LiftForAdminResponse `json:"lift"`
}

type LiftVideoCheckLogCountsResponse struct {
	Checked      int `json:"checked"`
	AutoRejected int `json:"autoRejected"`
	Failed       int `json:"failed"`
}

type LiftVideoCheckLogPageResponse struct {
	Logs     []LiftVideoCheckLogResponse     `json:"logs"`
	Total    int                             `json:"total"`
	PageSize int                             `json:"pageSize"`
	Counts   LiftVideoCheckLogCountsResponse `json:"counts"`
}

func newLiftVideoCheckLogPageResponse(page entity.LiftVideoCheckLogPage) LiftVideoCheckLogPageResponse {
	logs := make([]LiftVideoCheckLogResponse, 0, len(page.Logs))
	for _, entry := range page.Logs {
		logs = append(logs, LiftVideoCheckLogResponse{
			ID: entry.ID, Attempt: entry.Attempt, Outcome: entry.Outcome, DurationMs: entry.DurationMs,
			Model: entry.Model, PromptVersion: entry.PromptVersion, CreatedAt: entry.CreatedAt,
			Lift: newLiftForAdminResponse(entry.Lift),
		})
	}
	return LiftVideoCheckLogPageResponse{
		Logs: logs, Total: page.Total, PageSize: page.PageSize, Counts: LiftVideoCheckLogCountsResponse(page.Counts),
	}
}

type LiftVideoCheckDecisionsResponse struct {
	Lifts    int `json:"lifts"`
	Verified int `json:"verified"`
	Rejected int `json:"rejected"`
	Pending  int `json:"pending"`
}

type LiftVideoCheckFlagStatsResponse struct {
	Flag      string `json:"flag"`
	Lifts     int    `json:"lifts"`
	Verified  int    `json:"verified"`
	Rejected  int    `json:"rejected"`
	Confirmed int    `json:"confirmed"`
	Pending   int    `json:"pending"`
}

type LiftVideoCheckUnclearResponse struct {
	OutOf        int `json:"outOf"`
	Exercise     int `json:"exercise"`
	Reps         int `json:"reps"`
	Weight       int `json:"weight"`
	SpotterTouch int `json:"spotterTouch"`
}

type LiftVideoCheckStatsResponse struct {
	Flagged      LiftVideoCheckDecisionsResponse   `json:"flagged"`
	Unflagged    LiftVideoCheckDecisionsResponse   `json:"unflagged"`
	AutoRejected int                               `json:"autoRejected"`
	Overturned   int                               `json:"overturned"`
	Missed       int                               `json:"missed"`
	CantOpen     int                               `json:"cantOpen"`
	Failed       int                               `json:"failed"`
	Waiting      int                               `json:"waiting"`
	Unclear      LiftVideoCheckUnclearResponse     `json:"unclear"`
	Flags        []LiftVideoCheckFlagStatsResponse `json:"flags"`
}

func newLiftVideoCheckStatsResponse(stats entity.LiftVideoCheckStats) LiftVideoCheckStatsResponse {
	flags := make([]LiftVideoCheckFlagStatsResponse, 0, len(stats.Flags))
	for _, flag := range stats.Flags {
		flags = append(flags, LiftVideoCheckFlagStatsResponse(flag))
	}
	return LiftVideoCheckStatsResponse{
		Flagged:      LiftVideoCheckDecisionsResponse(stats.Flagged),
		Unflagged:    LiftVideoCheckDecisionsResponse(stats.Unflagged),
		AutoRejected: stats.AutoRejected,
		Overturned:   stats.Overturned,
		Missed:       stats.Missed,
		CantOpen:     stats.CantOpen,
		Failed:       stats.Failed,
		Waiting:      stats.Waiting,
		Unclear:      LiftVideoCheckUnclearResponse(stats.Unclear),
		Flags:        flags,
	}
}

type UpdateLiftStatusRequest struct {
	CurrentStatus string  `json:"currentStatus"`
	Status        string  `json:"status"`
	Category      *string `json:"category"`
	Reason        *string `json:"reason"`
}
