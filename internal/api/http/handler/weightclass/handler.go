package weightclass

import (
	"context"
	"log"
	"net/http"
	"time"

	weightclassusecase "kheun-Lift-backend-go/internal/usecase/weightclass"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	weightClassUsecase *weightclassusecase.Usecase
}

func New(weightClassUsecase *weightclassusecase.Usecase) *Handler {
	return &Handler{weightClassUsecase: weightClassUsecase}
}

func (handler *Handler) List(c *gin.Context) {
	gender := c.Query("gender")
	if gender != "male" && gender != "female" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "gender must be male or female",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	weightClasses, err := handler.weightClassUsecase.List(ctx, gender)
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
