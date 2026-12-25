package leaderboard

import (
	"errors"
	"log"
	"net/http"

	"kheun-Lift-backend-go/services/api/internal/domain/errs"
	leaderboardusecase "kheun-Lift-backend-go/services/api/internal/usecase/leaderboard"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	leaderboardUsecase *leaderboardusecase.Usecase
}

func New(leaderboardUsecase *leaderboardusecase.Usecase) *Handler {
	return &Handler{leaderboardUsecase: leaderboardUsecase}
}

func respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, errs.ErrExerciseNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": "Exercise not found"})
	case errors.Is(err, errs.ErrWeightClassNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": "Weight Class not found"})
	case errors.Is(err, errs.ErrWeightClassGenderMismatch):
		c.JSON(http.StatusNotFound, gin.H{"message": "Weight class does not match gender"})
	default:
		log.Printf("Leaderboard request failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Unable to get leaderboard."})
	}
}
