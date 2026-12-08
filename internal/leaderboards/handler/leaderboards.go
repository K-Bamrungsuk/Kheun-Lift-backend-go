package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"time"

	"kheun-Lift-backend-go/internal/leaderboards/model"
	"kheun-Lift-backend-go/internal/leaderboards/repository"
	"kheun-Lift-backend-go/internal/leaderboards/service"
	"kheun-Lift-backend-go/internal/middleware"
	weightclassrepository "kheun-Lift-backend-go/internal/weightclasses/repository"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrExerciseNotFound),
		errors.Is(err, service.ErrWeightClassNotFound),
		errors.Is(err, service.ErrWeightClassGender):
		c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
	default:
		log.Printf("Leaderboard request failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Unable to get leaderboard."})
	}
}

func NewListHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		session, ok := middleware.SessionFromContext(c.Request.Context())
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "Please login."})
			return
		}
		exerciseID, ok := middleware.ParseID(c, "exerciseId")
		if !ok {
			return
		}
		var weightClassID *int32
		if c.Param("weightClassId") != "" {
			id, ok := middleware.ParseID(c, "weightClassId")
			if !ok {
				return
			}
			weightClassID = &id
		}

		query, err := url.ParseQuery(c.Request.URL.RawQuery)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid query string."})
			return
		}
		var gender *string
		if values, present := query["gender"]; present {
			if len(values) != 1 || (values[0] != "male" && values[0] != "female") {
				c.JSON(http.StatusBadRequest, gin.H{"message": "gender must be male or female."})
				return
			}
			gender = &values[0]
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()
		if err := service.ValidateFilters(ctx, pool, exerciseID, weightClassID, gender); err != nil {
			respondError(c, err)
			return
		}
		records, err := repository.List(ctx, pool, exerciseID, weightClassID, gender)
		if err != nil {
			respondError(c, err)
			return
		}
		// The list is capped at 100, so total and the user's own entry come from a separate query.
		standings, err := repository.Standings(ctx, pool, &exerciseID, weightClassID, gender, session.User.ID)
		if err != nil {
			respondError(c, err)
			return
		}
		message := "No leaderboard available"
		if len(records) > 0 {
			message = "Get leaderboard successfully"
		}
		c.JSON(http.StatusOK, gin.H{"message": message, "data": records, "myStanding": standings[0]}) // exercise was validated, so one row
	}
}

// NewMeHandler returns the user's place on every exercise board of their own weight class.
func NewMeHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		session, ok := middleware.SessionFromContext(c.Request.Context())
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "Please login."})
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()
		weightClass, err := weightclassrepository.FindForUser(ctx, pool, session.User.Gender, session.User.BodyWeight)
		if err != nil {
			respondError(c, err)
			return
		}
		if weightClass == nil {
			c.JSON(http.StatusOK, gin.H{"message": "No weight class for this profile", "data": []model.Standing{}})
			return
		}
		classID := int32(weightClass.ID)
		standings, err := repository.Standings(ctx, pool, nil, &classID, nil, session.User.ID)
		if err != nil {
			respondError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Get standings successfully", "data": standings})
	}
}

func NewRandomHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()
		result, err := service.Random(ctx, pool)
		if err != nil {
			respondError(c, err)
			return
		}

		message := "No leaderboard available"
		if len(result) > 0 {
			message = "Get random leaderboard successfully"
		}
		c.JSON(http.StatusOK, gin.H{"message": message, "data": result})
	}
}
