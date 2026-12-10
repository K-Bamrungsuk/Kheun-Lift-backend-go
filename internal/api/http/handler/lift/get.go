package lift

import (
	"context"
	"net/http"
	"time"

	"kheun-Lift-backend-go/internal/api/http/middleware"

	"github.com/gin-gonic/gin"
)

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
