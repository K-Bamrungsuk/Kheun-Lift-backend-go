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

func (handler *Handler) DeleteMe(c *gin.Context) {
	session := middleware.CurrentSession(c)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), 5*time.Second)
	defer cancel()

	err := handler.userUsecase.DeleteAccount(ctx, session.User.ID)
	switch {
	case errors.Is(err, errs.ErrUserNotFound):
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Session is invalid. Please login."})
		return
	case err != nil:
		log.Printf("Delete user failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Unable to delete account."})
		return
	}

	handler.sessionCookie.Clear(c.Writer)
	c.JSON(http.StatusOK, gin.H{"message": "Account deleted successfully"})
}
