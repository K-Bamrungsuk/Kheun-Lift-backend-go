package videocheck

import (
	"context"
	"errors"
	"log"
	"net/http"

	"kheun-Lift-backend-go/services/ai-verifier/internal/api/http/middleware"
	"kheun-Lift-backend-go/services/ai-verifier/internal/domain/entity"
	"kheun-Lift-backend-go/services/ai-verifier/internal/domain/errs"
	videocheckusecase "kheun-Lift-backend-go/services/ai-verifier/internal/usecase/videocheck"

	"github.com/gin-gonic/gin"
)

func (handler *Handler) Check(c *gin.Context) {
	var input CheckRequest
	if !middleware.DecodeBody(c, &input) {
		return
	}
	claim := entity.Claim{Exercise: input.Exercise, WeightKg: input.WeightKg, Reps: input.Reps}
	if !claim.Valid() {
		c.JSON(http.StatusBadRequest, gin.H{"code": "invalid_request"})
		return
	}
	videoURL, ok := entity.YouTubeURL(input.VideoURL)
	if !ok {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"code": "unsupported_video"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), videocheckusecase.Timeout)
	defer cancel()

	observation, unrelated, err := handler.videoCheckUsecase.CheckVideo(ctx, videoURL)
	var analyzerError *errs.VideoAnalyzerError
	switch {
	case errors.Is(err, errs.ErrNotConfirmed):
		// No return: the observation is still good, so answer 200 without unrelated_video.
		log.Printf("Confirm unrelated video failed: %v", err)
	case errors.Is(err, errs.ErrVideoNotAccessible):
		log.Printf("Check video failed: %v", err)
		c.JSON(http.StatusUnprocessableEntity, gin.H{"code": "unsupported_video"})
		return
	case errors.As(err, &analyzerError):
		log.Printf("Check video failed: %v", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"code": analyzerError.Code})
		return
	case err != nil:
		log.Printf("Check video failed: %v", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"code": "internal"})
		return
	}

	c.JSON(http.StatusOK, CheckResponse{
		Flags:         videocheckusecase.Flags(claim, observation, unrelated),
		Observation:   ObservationResponse(observation),
		Model:         handler.model,
		PromptVersion: handler.promptVersion,
	})
}
