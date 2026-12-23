package user

import (
	"context"
	"log"
	"net/http"
	"time"

	"kheun-Lift-backend-go/internal/api/http/middleware"

	"github.com/gin-gonic/gin"
)

func (handler *Handler) ListForAdmin(c *gin.Context) {
	// ParseQueryID also rejects a malformed query string, which c.Query would silently drop.
	cursor, ok := middleware.ParseQueryID(c, "cursor")
	if !ok {
		return
	}
	search, ok := middleware.ParseSearch(c)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	page, err := handler.userUsecase.ListForAdmin(ctx, search, cursor)
	if err != nil {
		log.Printf("List users failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Unable to load users."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Get users successfully", "data": newUserPageForAdminResponse(page)})
}
