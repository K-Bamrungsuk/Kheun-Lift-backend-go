package weightclass

import (
	"time"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
)

type WeightClassResponse struct {
	ID        int       `json:"id"`
	Gender    string    `json:"gender"`
	Name      string    `json:"name"`
	MinWeight float64   `json:"minWeight"`
	MaxWeight *float64  `json:"maxWeight"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func newWeightClassResponses(weightClasses []entity.WeightClass) []WeightClassResponse {
	responses := make([]WeightClassResponse, 0, len(weightClasses))
	for _, weightClass := range weightClasses {
		responses = append(responses, WeightClassResponse(weightClass))
	}
	return responses
}
