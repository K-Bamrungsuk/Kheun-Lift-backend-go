package auth

import (
	"context"
	"log"
	"net/http"
	"time"

	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"

	"github.com/gin-gonic/gin"
)

func (handler *Handler) Logout(c *gin.Context) {
	session, ok := middleware.SessionFromContext(c.Request.Context())
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "Please login.",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := handler.authUsecase.Logout(ctx, session.TokenHash); err != nil {
		log.Printf("Delete session failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Unable to logout.",
		})
		return
	}

	handler.sessionCookie.Clear(c.Writer)

	c.JSON(http.StatusOK, gin.H{
		"message": "Logged out successfully.",
	})
}
