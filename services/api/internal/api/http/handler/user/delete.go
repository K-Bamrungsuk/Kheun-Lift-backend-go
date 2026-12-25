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
	session, ok := middleware.SessionFromContext(c.Request.Context())
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Please login."})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	imageError, err := handler.userUsecase.DeleteAccount(ctx, session.User.ID)
	switch {
	case errors.Is(err, errs.ErrUserNotFound):
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Session is invalid. Please login."})
		return
	case err != nil:
		log.Printf("Delete user failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Unable to delete account."})
		return
	}
	// The account is already gone, so a failed image delete is only logged.
	if imageError != nil {
		log.Printf("Delete profile image failed: %v", imageError)
	}

	handler.sessionCookie.Clear(c.Writer)
	c.JSON(http.StatusOK, gin.H{"message": "Account deleted successfully"})
}
