package achievement

import (
	"context"
	"log"
	"net/http"
	"time"

	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"

	"github.com/gin-gonic/gin"
)

func (handler *Handler) UpdateShown(c *gin.Context) {
	var request UpdateShownRequest
	if !middleware.DecodeBody(c, &request) {
		return
	}
	if len(request.ShownIDs) > 3 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Choose up to 3 achievements."})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := handler.achievementUsecase.UpdateShown(ctx, middleware.CurrentSession(c).User.ID, request.ShownIDs); err != nil {
		log.Printf("Update shown achievements failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Unable to save your achievements."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Update shown achievements successfully"})
}
