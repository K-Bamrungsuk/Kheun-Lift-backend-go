package lift

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"
	liftusecase "kheun-Lift-backend-go/services/api/internal/usecase/lift"

	"github.com/gin-gonic/gin"
)

func (handler *Handler) Create(c *gin.Context) {
	userID, ok := sessionUserID(c)
	if !ok {
		return
	}
	var input CreateLiftRequest
	if !middleware.DecodeBody(c, &input) {
		return
	}
	if input.ExerciseID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "exerciseId is required."})
		return
	}
	if input.Weight <= 0 || input.Weight > 1000 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "weight must be greater than 0 and at most 1000 kg."})
		return
	}
	if input.Reps <= 0 || input.Reps > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "reps must be between 1 and 100."})
		return
	}
	if input.VideoURL == nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "videoUrl is required."})
		return
	}
	if len(*input.VideoURL) > 2048 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "videoUrl must be at most 2048 bytes."})
		return
	}
	videoURL, err := url.Parse(*input.VideoURL)
	if err != nil || videoURL.Hostname() == "" || (videoURL.Scheme != "http" && videoURL.Scheme != "https") {
		c.JSON(http.StatusBadRequest, gin.H{"message": "videoUrl must be an absolute HTTP or HTTPS URL."})
		return
	}
	if !validCaption(c, input.Caption) {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	lift, err := handler.liftUsecase.Create(ctx, userID, liftusecase.CreateInput(input))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Lift created successfully!", "data": newLiftResponse(lift)})
}
