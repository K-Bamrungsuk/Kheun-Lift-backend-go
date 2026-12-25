package lift

import (
	"context"
	"net/http"
	"time"

	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"

	"github.com/gin-gonic/gin"
)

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
	c.JSON(http.StatusOK, gin.H{"message": "Delete lift successfully"})
}
