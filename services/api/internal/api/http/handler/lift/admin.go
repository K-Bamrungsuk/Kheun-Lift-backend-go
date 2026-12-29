package lift

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"
	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	liftusecase "kheun-Lift-backend-go/services/api/internal/usecase/lift"

	"github.com/gin-gonic/gin"
)

const maxRejectReasonLength = 300

var liftStatuses = []string{"pending", "verified", "rejected", "revoked"}

// The flags come from ai-verifier's flags.go: a new flag there needs an entry here before admins can filter by it.
var aiFilters = []string{"flagged", "unflagged", "none", "failed",
	"unrelated_video", "video_unclear", "exercise_mismatch", "reps_mismatch", "weight_mismatch", "spotter_touch"}

var videoCheckOutcomes = []string{"all", "checked", "auto_rejected", "failed"}

var rejectCategories = []string{"range_of_motion", "lockout", "spotter_help", "log_mismatch", "video_problem", "other"}

// reviewInputError returns the 400 message for a bad review, or "". It trims the reason and drops an empty one.
func reviewInputError(input *UpdateLiftStatusRequest) string {
	switch input.Status {
	case "verified":
		if input.Category != nil || input.Reason != nil {
			return "A verified lift takes no category or reason."
		}
	case "rejected", "revoked":
		if input.Category == nil || !slices.Contains(rejectCategories, *input.Category) {
			return "category must be one of: " + strings.Join(rejectCategories, ", ") + "."
		}
		if input.Reason != nil {
			trimmed := strings.TrimSpace(*input.Reason)
			if trimmed == "" {
				input.Reason = nil
			} else {
				input.Reason = &trimmed
			}
		}
		if input.Reason == nil && *input.Category == "other" {
			return "reason is required when category is other."
		}
		if input.Reason != nil && utf8.RuneCountInString(*input.Reason) > maxRejectReasonLength {
			return fmt.Sprintf("reason must be at most %d characters.", maxRejectReasonLength)
		}
	default:
		return "status must be verified, rejected or revoked."
	}
	return ""
}

func (handler *Handler) ListForAdmin(c *gin.Context) {
	var status *string // nil means every status
	if value := c.DefaultQuery("status", "pending"); value != "all" {
		if value != "deleted" && !slices.Contains(liftStatuses, value) {
			c.JSON(http.StatusBadRequest, gin.H{"message": "status must be one of: " + strings.Join(liftStatuses, ", ") + ", deleted, all."})
			return
		}
		status = &value
	}
	pageNumber, ok := middleware.ParsePage(c)
	if !ok {
		return
	}
	exerciseID, ok := middleware.ParseQueryInt(c, "exerciseId")
	if !ok {
		return
	}
	search, ok := middleware.ParseSearch(c)
	if !ok {
		return
	}
	gender, ok := middleware.ParseQueryOption(c, "gender", "male", "female")
	if !ok {
		return
	}
	weightClassID, ok := middleware.ParseQueryInt(c, "weightClassId")
	if !ok {
		return
	}
	ai, ok := middleware.ParseQueryOption(c, "ai", aiFilters...)
	if !ok {
		return
	}
	retiredOption, ok := middleware.ParseQueryOption(c, "retired", "true", "false")
	if !ok {
		return
	}
	var retired *bool
	if retiredOption != nil {
		value := *retiredOption == "true"
		retired = &value
	}
	sortOption, ok := middleware.ParseQueryOption(c, "sort", "newest", "oldest", "reviewed")
	if !ok {
		return
	}
	sort := "newest"
	if sortOption != nil {
		sort = *sortOption
	} else if status != nil && *status == "pending" {
		sort = "oldest"
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	queue, err := handler.liftUsecase.ListForAdmin(ctx, entity.LiftQueryForAdmin{
		Search:        search,
		Status:        status,
		ExerciseID:    exerciseID,
		Gender:        gender,
		WeightClassID: weightClassID,
		AI:            ai,
		Retired:       retired,
		Sort:          sort,
	}, pageNumber)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Get lifts successfully", "data": newLiftQueueForAdminResponse(queue)})
}

func (handler *Handler) ListByUserForAdmin(c *gin.Context) {
	userID, ok := middleware.ParseID(c, "id")
	if !ok {
		return
	}
	// deleted is a filter, not a lift status.
	status := c.DefaultQuery("status", "all")
	if status != "all" && status != "deleted" && !slices.Contains(liftStatuses, status) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "status must be one of: " + strings.Join(liftStatuses, ", ") + ", deleted, all."})
		return
	}
	pageNumber, ok := middleware.ParsePage(c)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	page, err := handler.liftUsecase.ListByUserForAdmin(ctx, int(userID), status, pageNumber)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Get lifts successfully", "data": newLiftPageForAdminResponse(page)})
}

func (handler *Handler) ListVideoCheckLogsForAdmin(c *gin.Context) {
	outcome := c.DefaultQuery("outcome", "all")
	if !slices.Contains(videoCheckOutcomes, outcome) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "outcome must be one of: " + strings.Join(videoCheckOutcomes, ", ") + "."})
		return
	}
	sortOption, ok := middleware.ParseQueryOption(c, "sort", "newest", "oldest")
	if !ok {
		return
	}
	sort := "newest"
	if sortOption != nil {
		sort = *sortOption
	}
	pageNumber, ok := middleware.ParsePage(c)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	page, err := handler.liftUsecase.ListVideoCheckLogsForAdmin(ctx, outcome, sort, pageNumber)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Get video check logs successfully", "data": newLiftVideoCheckLogPageResponse(page)})
}

func (handler *Handler) GetVideoCheckStatsForAdmin(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	stats, err := handler.liftUsecase.VideoCheckStatsForAdmin(ctx)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Get video check stats successfully", "data": newLiftVideoCheckStatsResponse(stats)})
}

func (handler *Handler) UpdateStatus(c *gin.Context) {
	reviewerID := middleware.CurrentSession(c).User.ID
	id, ok := middleware.ParseID(c, "id")
	if !ok {
		return
	}
	var input UpdateLiftStatusRequest
	if !middleware.DecodeBody(c, &input) {
		return
	}
	if message := reviewInputError(&input); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": message})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	lift, err := handler.liftUsecase.UpdateStatus(ctx, id, liftusecase.UpdateStatusInput{
		ReviewerID:     reviewerID,
		CurrentStatus:  input.CurrentStatus,
		Status:         input.Status,
		RejectCategory: input.Category,
		RejectReason:   input.Reason,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Update lift status successfully", "data": newLiftForAdminResponse(lift)})
}
