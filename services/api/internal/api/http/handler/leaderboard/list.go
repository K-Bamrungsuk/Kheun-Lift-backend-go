package leaderboard

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"

	"github.com/gin-gonic/gin"
)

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
	page := int32(1)
	if values, present := query["page"]; present {
		n, err := strconv.ParseInt(values[0], 10, 32) // ParseQuery gives a present key at least one value
		if len(values) != 1 || err != nil || n <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"message": "page must be a positive 32-bit integer."})
			return
		}
		page = int32(n)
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
