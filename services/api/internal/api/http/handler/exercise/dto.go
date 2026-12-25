package exercise

import "kheun-Lift-backend-go/services/api/internal/domain/entity"

type ExerciseResponse struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

func newExerciseResponse(exercise entity.Exercise) ExerciseResponse {
	return ExerciseResponse(exercise)
}

func newExerciseResponses(exercises []entity.Exercise) []ExerciseResponse {
	responses := make([]ExerciseResponse, 0, len(exercises))
	for _, exercise := range exercises {
		responses = append(responses, newExerciseResponse(exercise))
	}
	return responses
}
