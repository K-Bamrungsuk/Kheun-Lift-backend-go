package user

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"
	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"

	"github.com/gin-gonic/gin"
)

func newUserUpdate(request UpdateUserRequest) (entity.UserUpdate, error) {
	switch {
	case request.Username.Null:
		return entity.UserUpdate{}, errors.New("username cannot be null.")
	case request.BodyWeight.Null:
		return entity.UserUpdate{}, errors.New("bodyWeight cannot be null.")
	case request.Gender.Null:
		return entity.UserUpdate{}, errors.New("gender cannot be null.")
	}

	update := entity.UserUpdate{
		Username:         request.Username.Value,
		BodyWeight:       request.BodyWeight.Value,
		Height:           request.Height.Value,
		Gender:           request.Gender.Value,
		ClearHeight:      request.Height.Null,
		ClearDateOfBirth: request.DateOfBirth.Null,
	}

	if dateOfBirth := request.DateOfBirth.Value; dateOfBirth != nil {
		date, err := time.Parse(time.DateOnly, *dateOfBirth)
		if err != nil {
			date, err = time.Parse(time.RFC3339, *dateOfBirth)
		}
		if err != nil {
			return entity.UserUpdate{}, errors.New("Date of birth must be YYYY-MM-DD or RFC3339.")
		}

		// Birthdays retain the supplied calendar date regardless of timezone.
		normalized := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
		update.DateOfBirth = &normalized
	}

	if update == (entity.UserUpdate{}) {
		return update, errors.New("Provide at least one field to update.")
	}
	return update, nil
}

func validateUpdateUser(input *entity.UserUpdate) error {
	if input.Username != nil {
		*input.Username = strings.TrimSpace(*input.Username)
		if length := utf8.RuneCountInString(*input.Username); length < 1 || length > 20 {
			return errors.New("Username must be between 1 and 20 characters.")
		}
	}
	if input.BodyWeight != nil && (*input.BodyWeight < 1 || *input.BodyWeight > 999) {
		return errors.New("Body weight must be between 1 and 999.")
	}
	if input.Height != nil && (*input.Height < 1 || *input.Height > 999) {
		return errors.New("Height must be between 1 and 999.")
	}
	if input.Gender != nil && *input.Gender != "male" && *input.Gender != "female" {
		return errors.New("Gender must be male or female.")
	}

	if input.DateOfBirth != nil {
		day := input.DateOfBirth.Format(time.DateOnly)
		if day < "1900-01-01" || day > time.Now().Format(time.DateOnly) {
			return errors.New("Date of birth must be between 1900-01-01 and today.")
		}
	}
	return nil
}

func (handler *Handler) UpdateMe(c *gin.Context) {
	session := middleware.CurrentSession(c)
	var request UpdateUserRequest
	if !middleware.DecodeBody(c, &request) {
		return
	}

	update, err := newUserUpdate(request)
	if err == nil {
		err = validateUpdateUser(&update)
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	user, err := handler.userUsecase.Update(ctx, session.User.ID, update, request.ConfirmClassChange)
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrUsernameTaken):
			c.JSON(http.StatusConflict, gin.H{
				"message": "Username is already registered.",
			})
		case errors.Is(err, errs.ErrWeightClassNotConfirmed):
			c.JSON(http.StatusConflict, gin.H{
				"message": err.Error(),
			})
		case errors.Is(err, errs.ErrUserNotFound):
			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "Session is invalid. Please login.",
			})
		default:
			log.Printf("Update user failed: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "Unable to update user.",
			})
		}
		return
	}

	c.JSON(http.StatusOK, map[string]any{
		"message": "Update profile successfully",
		"data":    newUserResponse(user),
	})
}
