package user

import (
	"encoding/json"

	authhandler "kheun-Lift-backend-go/internal/api/http/handler/auth"
	weightclasshandler "kheun-Lift-backend-go/internal/api/http/handler/weightclass"
	"kheun-Lift-backend-go/internal/domain/entity"
)

// Optional tells a missing JSON field (Set false) apart from an explicit null (Null true).
type Optional[T any] struct {
	Value T
	Set   bool
	Null  bool
}

func (o *Optional[T]) UnmarshalJSON(data []byte) error {
	o.Set = true
	o.Null = string(data) == "null"
	if o.Null {
		var zero T
		o.Value = zero
		return nil
	}
	return json.Unmarshal(data, &o.Value)
}

// Ptr returns nil when the field was missing or null.
func (o Optional[T]) Ptr() *T {
	if !o.Set || o.Null {
		return nil
	}
	return &o.Value
}

type UpdateUserRequest struct {
	Username    Optional[string]  `json:"username"`
	BodyWeight  Optional[float64] `json:"bodyWeight"`
	Height      Optional[float64] `json:"height"`
	Gender      Optional[string]  `json:"gender"`
	DateOfBirth Optional[string]  `json:"dateOfBirth"`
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
	// Struct conversion ignores tags; it stops compiling if the entity and DTO fields differ.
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
	// Struct conversion ignores tags; it stops compiling if the entity and DTO fields differ.
	return authhandler.UserResponse(user)
}
