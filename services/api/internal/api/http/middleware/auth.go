package middleware

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"

	"github.com/gin-gonic/gin"
)

type SessionFinder interface {
	FindSession(ctx context.Context, token string) (entity.Session, error)
}

func RequireSession(sessionFinder SessionFinder) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")

		fail := func(status int, message string) {
			c.AbortWithStatusJSON(status, gin.H{"message": message})
		}

		cookie, err := c.Request.Cookie(sessionCookieName)
		if err != nil || cookie.Value == "" {
			fail(http.StatusUnauthorized, "Please login.")
			return
		}

		// 10s like Login: a sleeping Neon compute plus a new connection can take over 5s.
		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)

		session, err := sessionFinder.FindSession(ctx, cookie.Value)
		cancel()
		if errors.Is(err, errs.ErrSessionNotFound) {
			fail(
				http.StatusUnauthorized,
				"Session is invalid or expired. Please login.",
			)
			return
		}
		if err != nil {
			log.Printf("Find session: %v", err)
			fail(http.StatusInternalServerError, "Unable to check session.")
			return
		}

		requestContext := WithSession(c.Request.Context(), session)
		c.Request = c.Request.WithContext(requestContext)
		c.Next()
	}
}

type sessionContextKey struct{}

func WithSession(ctx context.Context, session entity.Session) context.Context {
	return context.WithValue(ctx, sessionContextKey{}, session)
}

// CurrentSession returns the session of the logged-in user. Only for routes behind RequireSession: it panics without one.
func CurrentSession(c *gin.Context) entity.Session {
	return c.Request.Context().Value(sessionContextKey{}).(entity.Session)
}

// RequireAdmin runs after RequireSession, which reads the role from the database on every request.
func RequireAdmin(c *gin.Context) {
	session, ok := c.Request.Context().Value(sessionContextKey{}).(entity.Session)
	if !ok || session.User.Role != "admin" {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"message": "Admins only."})
		return
	}
	c.Next()
}
