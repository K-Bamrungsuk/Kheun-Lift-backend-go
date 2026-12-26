package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"
	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	"kheun-Lift-backend-go/services/api/internal/domain/repository/mocks"
	authusecase "kheun-Lift-backend-go/services/api/internal/usecase/auth"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestLoginLimitsWrongPasswords(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const passwordHash = "$argon2id$v=19$m=65536,t=3,p=4$A8L3/OotcnWEvshotN9fAQ$VRksD+6u1x0HixGyFO0sU6vIl6+uVq4cnCtX8SkyuoA" // password123

	userRepository := mocks.NewMockUserRepository(t)
	userRepository.EXPECT().FindLoginUser(mock.Anything, mock.Anything).Return(entity.LoginUser{ID: 1}, passwordHash, nil)
	sessionRepository := mocks.NewMockSessionRepository(t)
	sessionRepository.EXPECT().CreateSession(mock.Anything, mock.Anything, 1, mock.Anything).Return(nil)
	handler := New(authusecase.New(nil, userRepository, sessionRepository, nil, nil, nil), middleware.SessionCookie{})

	login := func(ip, email, password string) int {
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(`{"email":"`+email+`","password":"`+password+`"}`))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Request.RemoteAddr = ip + ":1234"
		handler.Login(c)
		return recorder.Code
	}

	for range 6 { // right passwords never use up the tries
		assert.Equal(t, http.StatusOK, login("10.0.0.1", "ann@example.com", "password123"))
	}
	for range 5 {
		assert.Equal(t, http.StatusUnauthorized, login("10.0.0.1", "ann@example.com", "wrong"))
	}
	assert.Equal(t, http.StatusTooManyRequests, login("10.0.0.1", "ann@example.com", "password123"))
	assert.Equal(t, http.StatusOK, login("10.0.0.1", "bob@example.com", "password123"), "same WiFi, other account")
	assert.Equal(t, http.StatusOK, login("10.0.0.2", "ann@example.com", "password123"), "same account, other IP")
}
