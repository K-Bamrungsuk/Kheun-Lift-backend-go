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

func (handler *Handler) ListForAdmin(c *gin.Context) {
	// ParsePage also rejects a malformed query string, which c.Query would silently drop.
	pageNumber, ok := middleware.ParsePage(c)
	if !ok {
		return
	}
	search, ok := middleware.ParseSearch(c)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	page, err := handler.userUsecase.ListForAdmin(ctx, search, pageNumber)
	if err != nil {
		log.Printf("List users failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Unable to load users."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Get users successfully", "data": newUserPageForAdminResponse(page)})
}

func (handler *Handler) GetByIDForAdmin(c *gin.Context) {
	id, ok := middleware.ParseID(c, "id")
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	user, err := handler.userUsecase.GetByIDForAdmin(ctx, id)
	if errors.Is(err, errs.ErrUserNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"message": "User not found."})
		return
	}
	if err != nil {
		log.Printf("Get user for admin failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Unable to load user."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Get user successfully", "data": UserForAdminResponse(user)})
}
