package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestVerifyRegistrationNeedsTerms(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const termsMessage = `{"message":"Please accept the User Agreement."}`

	tests := []struct {
		name  string
		terms string
		want  string
	}{
		{name: "missing", want: termsMessage},
		{name: "false", terms: `,"termsAccepted":false`, want: termsMessage},
		// The OTP is malformed on purpose: accepted terms get as far as the OTP check, before any database call.
		{name: "true", terms: `,"termsAccepted":true`, want: `{"message":"Invalid or expired OTP."}`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			body := `{"email":"lifter@example.com","otp":"x","password":"correct horse"` + test.terms + `}`
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)
			c.Request = httptest.NewRequest(http.MethodPost, "/auth/register/verify", strings.NewReader(body))
			c.Request.Header.Set("Content-Type", "application/json")

			New(nil, middleware.SessionCookie{}).VerifyRegistration(c)

			assert.Equal(t, http.StatusBadRequest, recorder.Code)
			assert.JSONEq(t, test.want, recorder.Body.String())
		})
	}
}
