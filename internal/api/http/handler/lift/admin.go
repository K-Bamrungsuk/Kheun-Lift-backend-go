package lift

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"kheun-Lift-backend-go/internal/api/http/middleware"

	"github.com/gin-gonic/gin"
)

const maxRejectReasonLength = 300

var rejectCategories = []string{"range_of_motion", "lockout", "spotter_help", "log_mismatch", "video_problem", "other"}

// reviewInputError returns the 400 message for a bad review, or "". It trims the reason and drops an empty one.
func reviewInputError(input *UpdateLiftStatusRequest) string {
	switch input.Status {
	case "verified":
		if input.Category != nil || input.Reason != nil {
			return "A verified lift takes no category or reason."
		}
	case "rejected":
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
		return "status must be verified or rejected."
	}
	return ""
}

func (handler *Handler) ListByStatus(c *gin.Context) {
	status := c.DefaultQuery("status", "pending")
	if status != "pending" && status != "verified" && status != "rejected" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "status must be pending, verified or rejected."})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	lifts, err := handler.liftUsecase.ListByStatus(ctx, status)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Get lifts successfully", "data": newLiftResponses(lifts)})
}

func (handler *Handler) UpdateStatus(c *gin.Context) {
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
	lift, err := handler.liftUsecase.UpdateStatus(ctx, id, input.Status, input.Category, input.Reason)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Update lift status successfully", "data": newLiftResponse(lift)})
}
