package user

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"
	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"

	"github.com/gin-gonic/gin"
)

func (handler *Handler) ListForAdmin(c *gin.Context) {
	pageNumber, ok := middleware.ParsePage(c)
	if !ok {
		return
	}
	search, ok := middleware.ParseSearch(c)
	if !ok {
		return
	}
	gender, ok := middleware.ParseQueryOption(c, "gender", "male", "female")
	if !ok {
		return
	}
	noWeightClass := c.Query("weightClassId") == "none"
	var weightClassID *int32
	if !noWeightClass {
		if weightClassID, ok = middleware.ParseQueryInt(c, "weightClassId"); !ok {
			return
		}
	}
	liftStatus, ok := middleware.ParseQueryOption(c, "liftStatus", "pending", "verified", "rejected", "revoked")
	if !ok {
		return
	}
	role, ok := middleware.ParseQueryOption(c, "role", "admin", "user")
	if !ok {
		return
	}
	sortOption, ok := middleware.ParseQueryOption(c, "sort", "newest", "oldest", "pending", "name")
	if !ok {
		return
	}
	sort := "newest"
	if sortOption != nil {
		sort = *sortOption
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	page, err := handler.userUsecase.ListForAdmin(ctx, entity.UserQueryForAdmin{
		Search:        search,
		Gender:        gender,
		WeightClassID: weightClassID,
		NoWeightClass: noWeightClass,
		LiftStatus:    liftStatus,
		Role:          role,
		Sort:          sort,
	}, pageNumber)
	if err != nil {
		log.Printf("List users failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Unable to load users."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Get users successfully", "data": newUserPageForAdminResponse(page)})
}

func (handler *Handler) GetByIDForAdmin(c *gin.Context) {
	id, ok := middleware.ParseID(c, "id")
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	user, err := handler.userUsecase.GetByIDForAdmin(ctx, id)
	if errors.Is(err, errs.ErrUserNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"message": "User not found."})
		return
	}
	if err != nil {
		log.Printf("Get user for admin failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Unable to load user."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Get user successfully", "data": UserForAdminResponse(user)})
}
