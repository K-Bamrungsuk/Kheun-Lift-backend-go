package achievement

import (
	"context"
	"log"
	"net/http"
	"time"

	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"

	"github.com/gin-gonic/gin"
)

func (handler *Handler) ListByUser(c *gin.Context) {
	id, ok := middleware.ParseID(c, "id")
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	achievements, err := handler.achievementUsecase.ListByUser(ctx, int(id))
	if err != nil {
		log.Printf("List user achievements failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Unable to load achievements."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Get user achievements successfully", "data": newUserAchievementsResponse(achievements)})
}
