package exercise

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"kheun-Lift-backend-go/internal/api/http/middleware"
	"kheun-Lift-backend-go/internal/domain/errs"
	exerciseusecase "kheun-Lift-backend-go/internal/usecase/exercise"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	exerciseUsecase *exerciseusecase.Usecase
}

func New(exerciseUsecase *exerciseusecase.Usecase) *Handler {
	return &Handler{exerciseUsecase: exerciseUsecase}
}

func (handler *Handler) List(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	exercises, err := handler.exerciseUsecase.List(ctx)
	if err != nil {
		log.Printf("List exercises failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unable to load exercises",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Get exercises successfully",
		"data":    newExerciseResponses(exercises),
	})
}

func (handler *Handler) GetByID(c *gin.Context) {
	id, ok := middleware.ParseID(c, "id")
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	exercise, err := handler.exerciseUsecase.GetByID(ctx, id)
	if errors.Is(err, errs.ErrExerciseNotFound) {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "Exercise not found.",
		})
		return
	}
	if err != nil {
		log.Printf("Get exercise failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unable to load exercise",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Get exercise successfully",
		"data":    newExerciseResponse(exercise),
	})
}
