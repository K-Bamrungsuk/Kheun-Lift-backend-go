package lift

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"unicode/utf8"

	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"
	liftusecase "kheun-Lift-backend-go/services/api/internal/usecase/lift"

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
const maxCaptionLength = 2200

func validCaption(c *gin.Context, caption *string) bool {
	if caption != nil && utf8.RuneCountInString(*caption) > maxCaptionLength {
		c.JSON(http.StatusBadRequest, gin.H{"message": fmt.Sprintf("caption must be at most %d characters.", maxCaptionLength)})
		return false
	}
	return true
}

func respondError(c *gin.Context, err error) {
	status := http.StatusInternalServerError
	message := "Unable to process lift."
	switch {
	case errors.Is(err, errs.ErrLiftDuplicate):
		status, message = http.StatusConflict, errs.ErrLiftDuplicate.Error()
	case errors.Is(err, errs.ErrLiftStatusNotAllowed):
		status, message = http.StatusBadRequest, errs.ErrLiftStatusNotAllowed.Error()
	case errors.Is(err, errs.ErrLiftStatusChanged):
		status, message = http.StatusConflict, errs.ErrLiftStatusChanged.Error()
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
		log.Printf("Lift request failed: %v", err)
	}
	c.JSON(status, gin.H{"message": message})
}
