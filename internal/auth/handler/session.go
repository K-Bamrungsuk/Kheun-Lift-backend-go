package handler

import (
	"log"
	"net/http"

	"kheun-Lift-backend-go/internal/api/http/middleware"
	"kheun-Lift-backend-go/internal/auth/service"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewLogoutHandler(
	pool *pgxpool.Pool,
	cookie middleware.SessionCookie,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		session, ok := middleware.SessionFromContext(c.Request.Context())
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "Please login.",
			})
			return
		}

		if err := service.Logout(
			c.Request.Context(), pool, session.TokenHash,
		); err != nil {
			log.Printf("Delete session failed: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "Unable to logout.",
			})
			return
		}

		cookie.Clear(c.Writer)

		c.JSON(http.StatusOK, gin.H{
			"message": "Logged out successfully.",
		})
	}
}
