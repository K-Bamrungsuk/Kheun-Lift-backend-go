package lift

import (
	"context"
	"net/http"
	"time"

	"kheun-Lift-backend-go/internal/api/http/middleware"

	"github.com/gin-gonic/gin"
)

func (handler *Handler) Update(c *gin.Context) {
	userID, ok := sessionUserID(c)
	if !ok {
		return
	}
	id, ok := middleware.ParseID(c, "id")
	if !ok {
		return
	}
	var input UpdateLiftRequest
	if !middleware.DecodeBody(c, &input) {
		return
	}
	if input.Caption == nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "caption is required and must be a string."})
		return
	}
	if !validCaption(c, input.Caption) {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	record, err := handler.liftUsecase.UpdateCaption(ctx, id, userID, *input.Caption)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Update lift record successfully", "data": newLiftRecordResponse(record)})
}
