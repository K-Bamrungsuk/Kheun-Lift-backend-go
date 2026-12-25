package leaderboard

import (
	"context"
	"net/http"
	"time"

	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"

	"github.com/gin-gonic/gin"
)

func (handler *Handler) List(c *gin.Context) {
	session := middleware.CurrentSession(c)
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

	page, ok := middleware.ParsePage(c)
	if !ok {
		return
	}
	var gender *string
	if values, present := c.GetQueryArray("gender"); present {
		if len(values) != 1 || (values[0] != "male" && values[0] != "female") {
			c.JSON(http.StatusBadRequest, gin.H{"message": "gender must be male or female."})
			return
		}
		gender = &values[0]
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	entries, standing, err := handler.leaderboardUsecase.List(ctx, exerciseID, weightClassID, gender, page, session.User.ID)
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
