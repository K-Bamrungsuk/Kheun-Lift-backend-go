package user

import (
	"encoding/json"
	"time"

	authhandler "kheun-Lift-backend-go/services/api/internal/api/http/handler/auth"
	weightclasshandler "kheun-Lift-backend-go/services/api/internal/api/http/handler/weightclass"
	"kheun-Lift-backend-go/services/api/internal/domain/entity"
)

// Optional tells a missing JSON field (Value nil) apart from an explicit null (Value nil, Null true).
type Optional[T any] struct {
	Value *T
	Null  bool
}

func (o *Optional[T]) UnmarshalJSON(data []byte) error {
	o.Null = string(data) == "null"
	return json.Unmarshal(data, &o.Value)
}

type UpdateUserRequest struct {
	Username    Optional[string]  `json:"username"`
	BodyWeight  Optional[float64] `json:"bodyWeight"`
	Height      Optional[float64] `json:"height"`
	Gender      Optional[string]  `json:"gender"`
	DateOfBirth Optional[string]  `json:"dateOfBirth"`
	// Must be true when the update moves the user to another weight class.
	ConfirmClassChange bool `json:"confirmClassChange"`
}

type PublicUserResponse struct {
	ID           int                                     `json:"id"`
	Username     string                                  `json:"username"`
	ProfileImage *string                                 `json:"profileImage"`
	Gender       *string                                 `json:"gender"`
	BodyWeight   *float64                                `json:"bodyWeight"`
	Height       *float64                                `json:"height"`
	WeightClass  *weightclasshandler.WeightClassResponse `json:"weightClass"`
}

// MeResponse flattens the user keys and adds weightClass after them.
type MeResponse struct {
	authhandler.UserResponse
	WeightClass *weightclasshandler.WeightClassResponse `json:"weightClass"`
}

func newWeightClassResponse(weightClass *entity.WeightClass) *weightclasshandler.WeightClassResponse {
	if weightClass == nil {
		return nil
	}
	response := weightclasshandler.WeightClassResponse(*weightClass)
	return &response
}

func newPublicUserResponse(user entity.PublicUser, weightClass *entity.WeightClass) PublicUserResponse {
	return PublicUserResponse{
		ID:           user.ID,
		Username:     user.Username,
		ProfileImage: user.ProfileImage,
		Gender:       user.Gender,
		BodyWeight:   user.BodyWeight,
		Height:       user.Height,
		WeightClass:  newWeightClassResponse(weightClass),
	}
}

func newMeResponse(user entity.User, weightClass *entity.WeightClass) MeResponse {
	return MeResponse{
		UserResponse: newUserResponse(user),
		WeightClass:  newWeightClassResponse(weightClass),
	}
}

func newUserResponse(user entity.User) authhandler.UserResponse {
	return authhandler.UserResponse(user)
}

// Admin only

type UserForAdminResponse struct {
	ID           int       `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	ProfileImage *string   `json:"profileImage"`
	Role         string    `json:"role"`
	Gender       *string   `json:"gender"`
	BodyWeight   *float64  `json:"bodyWeight"`
	CreatedAt    time.Time `json:"createdAt"`
	WeightClass  *struct {
		ID     int    `json:"id"`
		Name   string `json:"name"`
		Gender string `json:"gender"`
	} `json:"weightClass"`
	LiftCounts struct {
		Pending  int `json:"pending"`
		Verified int `json:"verified"`
		Rejected int `json:"rejected"`
		Revoked  int `json:"revoked"`
		Deleted  int `json:"deleted"`
	} `json:"liftCounts"`
}

type UserPageForAdminResponse struct {
	Users    []UserForAdminResponse `json:"users"`
	Total    int                    `json:"total"`
	PageSize int                    `json:"pageSize"`

	WeightClassCounts []weightclasshandler.WeightClassCountResponse `json:"weightClassCounts"`
}

func newUserPageForAdminResponse(page entity.UserPageForAdmin) UserPageForAdminResponse {
	users := make([]UserForAdminResponse, 0, len(page.Users))
	for _, user := range page.Users {
		users = append(users, UserForAdminResponse(user))
	}
	return UserPageForAdminResponse{
		Users: users, Total: page.Total, PageSize: page.PageSize,
		WeightClassCounts: weightclasshandler.NewWeightClassCountResponses(page.WeightClassCounts),
	}
}
