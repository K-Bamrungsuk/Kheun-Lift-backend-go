package weightclass

import "kheun-Lift-backend-go/services/api/internal/domain/entity"

type WeightClassResponse struct {
	ID        int      `json:"id"`
	Gender    string   `json:"gender"`
	Name      string   `json:"name"`
	MinWeight float64  `json:"minWeight"`
	MaxWeight *float64 `json:"maxWeight"`
}

func newWeightClassResponses(weightClasses []entity.WeightClass) []WeightClassResponse {
	responses := make([]WeightClassResponse, 0, len(weightClasses))
	for _, weightClass := range weightClasses {
		responses = append(responses, WeightClassResponse(weightClass))
	}
	return responses
}

// WeightClassCountResponse is shared by the admin lift and user lists.
type WeightClassCountResponse struct {
	WeightClass *struct {
		ID     int    `json:"id"`
		Name   string `json:"name"`
		Gender string `json:"gender"`
	} `json:"weightClass"`
	Count int `json:"count"`
}

func NewWeightClassCountResponses(counts []entity.WeightClassCount) []WeightClassCountResponse {
	responses := make([]WeightClassCountResponse, 0, len(counts))
	for _, count := range counts {
		responses = append(responses, WeightClassCountResponse(count))
	}
	return responses
}
