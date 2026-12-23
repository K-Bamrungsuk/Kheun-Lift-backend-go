package user

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"kheun-Lift-backend-go/internal/api/http/middleware"

	"github.com/gin-gonic/gin"
)

const maxSearchLength = 100

// searchInputError returns the 400 message for a bad search, or "".
func searchInputError(search string) string {
	// Postgres rejects invalid UTF-8 and NUL bytes, which would surface as a 500.
	if !utf8.ValidString(search) || strings.ContainsRune(search, 0) {
		return "search must be valid text."
	}
	if utf8.RuneCountInString(search) > maxSearchLength {
		return fmt.Sprintf("search must be at most %d characters.", maxSearchLength)
	}
	return ""
}

func (handler *Handler) ListForAdmin(c *gin.Context) {
	// ParseQueryID also rejects a malformed query string, which c.Query would silently drop.
	cursor, ok := middleware.ParseQueryID(c, "cursor")
	if !ok {
		return
	}
	search := strings.TrimSpace(c.Query("search"))
	if message := searchInputError(search); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": message})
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
