package user

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"

	"github.com/gin-gonic/gin"
)

func (handler *Handler) GetByID(c *gin.Context) {
	id, ok := middleware.ParseID(c, "id")
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	user, err := handler.userUsecase.GetByID(ctx, id)
	if errors.Is(err, errs.ErrUserNotFound) {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "User not found.",
		})
		return
	}
	if err != nil {
		log.Printf("Get user failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unable to load profile.",
		})
		return
	}

	weightClass, err := handler.userUsecase.FindWeightClass(ctx, user.Gender, user.BodyWeight)
	if err != nil {
		log.Printf("Find user weight class failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unable to load profile.",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Get user successfully", "data": newPublicUserResponse(user, weightClass)})
}

func (handler *Handler) GetMe(c *gin.Context) {
	session, ok := middleware.SessionFromContext(c.Request.Context())
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "Please login.",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	weightClass, err := handler.userUsecase.FindWeightClass(ctx, session.User.Gender, session.User.BodyWeight)
	if err != nil {
		log.Printf("Find user weight class failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Unable to load profile."})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "Get profile successfully",
		"data":    newMeResponse(session.User, weightClass),
	})
}
