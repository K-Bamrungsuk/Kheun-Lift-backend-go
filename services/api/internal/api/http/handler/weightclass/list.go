package weightclass

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func (handler *Handler) List(c *gin.Context) {
	gender := c.Query("gender")
	if gender != "male" && gender != "female" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "gender must be male or female",
		})
		return
	}

	var bodyWeight *float64
	if value, present := c.GetQuery("bodyWeight"); present {
		parsed, err := strconv.ParseFloat(value, 64)
		// Same range as the profile; written this way round so NaN fails too.
		if err != nil || !(parsed >= 1 && parsed <= 999) {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "bodyWeight must be between 1 and 999",
			})
			return
		}
		bodyWeight = &parsed
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	weightClasses, err := handler.weightClassUsecase.List(ctx, gender, bodyWeight)
	if err != nil {
		log.Printf("List weight classes failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unable to load weight classes",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Get weight classes successfully",
		"data":    newWeightClassResponses(weightClasses),
	})
}
