package leaderboard

import (
	"context"
	"errors"
	"net/http"
	"time"

	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"
	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"

	"github.com/gin-gonic/gin"
)

// Me returns the user's place on every exercise board of their own weight class.
func (handler *Handler) Me(c *gin.Context) {
	session, ok := middleware.SessionFromContext(c.Request.Context())
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Please login."})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	standings, err := handler.leaderboardUsecase.MyStandings(ctx, session.User.ID, session.User.Gender, session.User.BodyWeight)
	if errors.Is(err, errs.ErrWeightClassNotFound) {
		c.JSON(http.StatusOK, gin.H{"message": "No weight class for this profile", "data": []entity.Standing{}})
		return
	}
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Get standings successfully", "data": standings})
}
