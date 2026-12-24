package exercise

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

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
