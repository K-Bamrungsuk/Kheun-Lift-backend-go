package lift

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"unicode/utf8"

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
	switch {
	case errors.Is(err, errs.ErrLiftStatusNotAllowed), errors.Is(err, errs.ErrProfileIncomplete):
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
	case errors.Is(err, errs.ErrLiftDuplicate), errors.Is(err, errs.ErrLiftVideoRetired), errors.Is(err, errs.ErrLiftStatusChanged):
		c.JSON(http.StatusConflict, gin.H{"message": err.Error()})
	case errors.Is(err, errs.ErrLiftNotFound), errors.Is(err, errs.ErrExerciseNotFound), errors.Is(err, errs.ErrWeightClassNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
	case errors.Is(err, errs.ErrUserNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": errs.ErrLiftNotFound.Error()})
	default:
		log.Printf("Lift request failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Unable to process lift."})
	}
}
