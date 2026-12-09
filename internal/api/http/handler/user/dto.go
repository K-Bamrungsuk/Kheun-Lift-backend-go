package user

import (
	authhandler "kheun-Lift-backend-go/internal/api/http/handler/auth"
	weightclasshandler "kheun-Lift-backend-go/internal/api/http/handler/weightclass"
	"kheun-Lift-backend-go/internal/domain/entity"
)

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
