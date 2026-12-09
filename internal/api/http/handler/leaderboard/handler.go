package leaderboard

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"time"

	"kheun-Lift-backend-go/internal/api/http/middleware"
	"kheun-Lift-backend-go/internal/domain/entity"
	"kheun-Lift-backend-go/internal/domain/errs"
	leaderboardusecase "kheun-Lift-backend-go/internal/usecase/leaderboard"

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

func (handler *Handler) List(c *gin.Context) {
	session, ok := middleware.SessionFromContext(c.Request.Context())
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Please login."})
		return
	}
	exerciseID, ok := middleware.ParseID(c, "exerciseId")
	if !ok {
		return
	}
	var weightClassID *int32
	if c.Param("weightClassId") != "" {
		id, ok := middleware.ParseID(c, "weightClassId")
		if !ok {
			return
		}
		weightClassID = &id
	}

	query, err := url.ParseQuery(c.Request.URL.RawQuery)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid query string."})
		return
	}
	var gender *string
	if values, present := query["gender"]; present {
		if len(values) != 1 || (values[0] != "male" && values[0] != "female") {
			c.JSON(http.StatusBadRequest, gin.H{"message": "gender must be male or female."})
			return
		}
		gender = &values[0]
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	entries, standing, err := handler.leaderboardUsecase.List(ctx, exerciseID, weightClassID, gender, session.User.ID)
	if err != nil {
		respondError(c, err)
		return
	}
	message := "No leaderboard available"
	if len(entries) > 0 {
		message = "Get leaderboard successfully"
	}
	c.JSON(http.StatusOK, gin.H{"message": message, "data": entries, "myStanding": standing})
}

// Me returns the user's place on every exercise board of their own weight class.
func (handler *Handler) Me(c *gin.Context) {
	session, ok := middleware.SessionFromContext(c.Request.Context())
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Please login."})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	standings, err := handler.leaderboardUsecase.MyStandings(ctx, session.User.ID, session.User.Gender, session.User.BodyWeight)
	if errors.Is(err, errs.ErrWeightClassNotFound) {
		c.JSON(http.StatusOK, gin.H{"message": "No weight class for this profile", "data": []entity.Standing{}})
		return
	}
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Get standings successfully", "data": standings})
}
