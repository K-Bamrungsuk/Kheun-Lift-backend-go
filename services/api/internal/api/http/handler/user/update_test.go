package user

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"
	"kheun-Lift-backend-go/services/api/internal/domain/entity"

	"github.com/gin-gonic/gin"
)

// decodeUpdate runs a body through the same path as UpdateMe: DecodeBody, then newUserUpdate.
func decodeUpdate(body string) (entity.UserUpdate, error) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPatch, "/users/me", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	var request UpdateUserRequest
	if !middleware.DecodeBody(c, &request) {
		return entity.UserUpdate{}, errors.New(recorder.Body.String())
	}
	return newUserUpdate(request)
}

func TestDecodeUpdateUser(t *testing.T) {
	t.Run("absent fields stay unchanged", func(t *testing.T) {
		input, err := decodeUpdate(`{"username":"bob"}`)
		if err != nil || input.Username == nil || *input.Username != "bob" ||
			input.Height != nil || input.ClearHeight || input.ClearDateOfBirth || input.DateOfBirth != nil {
			t.Fatalf("got %+v, err %v", input, err)
		}
	})
	t.Run("null clears height and dateOfBirth", func(t *testing.T) {
		input, err := decodeUpdate(`{"height":null,"dateOfBirth":null}`)
		if err != nil || !input.ClearHeight || !input.ClearDateOfBirth || input.Height != nil || input.DateOfBirth != nil {
			t.Fatalf("got %+v, err %v", input, err)
		}
	})
	for name, body := range map[string]string{
		"empty body":       `{}`,
		"null on username": `{"username":null}`,
		"unknown field":    `{"role":"admin"}`,
	} {
		t.Run("rejects "+name, func(t *testing.T) {
			if _, err := decodeUpdate(body); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}
