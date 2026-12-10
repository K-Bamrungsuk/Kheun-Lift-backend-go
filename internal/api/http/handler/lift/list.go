package lift

import (
	"context"
	"net/http"
	"time"

	"kheun-Lift-backend-go/internal/api/http/middleware"

	"github.com/gin-gonic/gin"
)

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
