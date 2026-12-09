package lift

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"time"
	"unicode/utf8"

	"kheun-Lift-backend-go/internal/api/http/middleware"
	"kheun-Lift-backend-go/internal/domain/errs"
	liftusecase "kheun-Lift-backend-go/internal/usecase/lift"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	liftUsecase *liftusecase.Usecase
}

func New(liftUsecase *liftusecase.Usecase) *Handler {
	return &Handler{liftUsecase: liftUsecase}
}

func sessionUserID(c *gin.Context) (int, bool) {
	session, ok := middleware.SessionFromContext(c.Request.Context())
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Please login."})
		return 0, false
	}
	return session.User.ID, true
}

// Same limit as the caption field in the Next form.
const maxCaptionLength = 300

func validCaption(c *gin.Context, caption *string) bool {
	if caption != nil && utf8.RuneCountInString(*caption) > maxCaptionLength {
		c.JSON(http.StatusBadRequest, gin.H{"message": "caption must be at most 300 characters."})
		return false
	}
	return true
}

func respondError(c *gin.Context, err error) {
	status := http.StatusInternalServerError
	message := "Unable to process lift record."
	switch {
	case errors.Is(err, errs.ErrLiftDuplicate):
		status, message = http.StatusConflict, errs.ErrLiftDuplicate.Error()
	case errors.Is(err, errs.ErrProfileIncomplete):
		status, message = http.StatusBadRequest, errs.ErrProfileIncomplete.Error()
	case errors.Is(err, errs.ErrExerciseNotFound):
		status, message = http.StatusNotFound, errs.ErrExerciseNotFound.Error()
	case errors.Is(err, errs.ErrWeightClassNotFound):
		status, message = http.StatusNotFound, errs.ErrWeightClassNotFound.Error()
	// A missing user row used to surface as pgx.ErrNoRows, which answered with the lift message.
	case errors.Is(err, errs.ErrLiftNotFound), errors.Is(err, errs.ErrUserNotFound):
		status, message = http.StatusNotFound, errs.ErrLiftNotFound.Error()
	default:
		log.Printf("Lift record request failed: %v", err)
	}
	c.JSON(status, gin.H{"message": message})
}

func (handler *Handler) Create(c *gin.Context) {
	userID, ok := sessionUserID(c)
	if !ok {
		return
	}
	var input CreateLiftRequest
	if !middleware.DecodeBody(c, &input) {
		return
	}
	if input.ExerciseID <= 0 || input.Reps <= 0 || input.Reps > 100 || input.Weight <= 0 || input.Weight > 1000 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "exerciseId must be a positive 32-bit integer; weight must be greater than 0 and at most 1000 kg; reps must be between 1 and 100."})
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
	record, err := handler.liftUsecase.Create(ctx, userID, liftusecase.CreateInput(input))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Lift Record created successfully!", "data": newLiftRecordResponse(record)})
}

func (handler *Handler) ListMine(c *gin.Context) {
	userID, ok := sessionUserID(c)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	records, err := handler.liftUsecase.ListByUser(ctx, userID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Get all lift records successfully", "data": newLiftRecordResponses(records)})
}

func (handler *Handler) ListByUser(c *gin.Context) {
	id, ok := middleware.ParseID(c, "id")
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	records, err := handler.liftUsecase.ListVerifiedByUser(ctx, int(id))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Get user all lift records successfully", "data": newLiftRecordResponses(records)})
}

func (handler *Handler) GetByID(c *gin.Context) {
	viewerID, ok := sessionUserID(c)
	if !ok {
		return
	}
	id, ok := middleware.ParseID(c, "id")
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	record, err := handler.liftUsecase.GetByID(ctx, id, viewerID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Get lift record successfully", "data": newLiftRecordResponse(record)})
}

func (handler *Handler) Update(c *gin.Context) {
	userID, ok := sessionUserID(c)
	if !ok {
		return
	}
	id, ok := middleware.ParseID(c, "id")
	if !ok {
		return
	}
	var input UpdateLiftRequest
	if !middleware.DecodeBody(c, &input) {
		return
	}
	if input.Caption == nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "caption is required and must be a string."})
		return
	}
	if !validCaption(c, input.Caption) {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	record, err := handler.liftUsecase.UpdateCaption(ctx, id, userID, *input.Caption)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Update lift record successfully", "data": newLiftRecordResponse(record)})
}

func (handler *Handler) Delete(c *gin.Context) {
	userID, ok := sessionUserID(c)
	if !ok {
		return
	}
	id, ok := middleware.ParseID(c, "id")
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	if err := handler.liftUsecase.Delete(ctx, id, userID); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Delete lift record successfully"})
}
