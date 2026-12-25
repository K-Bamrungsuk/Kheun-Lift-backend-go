package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"
	"kheun-Lift-backend-go/services/api/internal/domain/entity"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestRequireAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name    string
		session *entity.Session
		want    int
	}{
		{name: "no session", want: http.StatusForbidden},
		{name: "user", session: &entity.Session{User: entity.User{Role: "user"}}, want: http.StatusForbidden},
		{name: "admin", session: &entity.Session{User: entity.User{Role: "admin"}}, want: http.StatusOK},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			router := gin.New()
			router.GET("/", middleware.RequireAdmin, func(c *gin.Context) { c.Status(http.StatusOK) })

			request := httptest.NewRequest(http.MethodGet, "/", nil)
			if test.session != nil {
				request = request.WithContext(middleware.WithSession(request.Context(), *test.session))
			}
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)

			assert.Equal(t, test.want, recorder.Code)
		})
	}
}
