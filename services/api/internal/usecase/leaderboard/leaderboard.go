package leaderboard

import (
	"context"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"
	"kheun-Lift-backend-go/services/api/internal/domain/repository"
)

type Usecase struct {
	leaderboardRepository repository.LeaderboardRepository
	exerciseRepository    repository.ExerciseRepository
	weightClassRepository repository.WeightClassRepository
}

func New(
	leaderboardRepository repository.LeaderboardRepository,
	exerciseRepository repository.ExerciseRepository,
	weightClassRepository repository.WeightClassRepository,
) *Usecase {
	return &Usecase{
		leaderboardRepository: leaderboardRepository,
		exerciseRepository:    exerciseRepository,
		weightClassRepository: weightClassRepository,
	}
}

func (usecase *Usecase) List(ctx context.Context, exerciseID int32, weightClassID *int32, gender *string, page int32, userID int) ([]entity.LeaderboardEntry, entity.Standing, error) {
	exists, err := usecase.exerciseRepository.Exists(ctx, exerciseID)
	if err != nil {
		return nil, entity.Standing{}, err
	}
	if !exists {
		return nil, entity.Standing{}, errs.ErrExerciseNotFound
	}
	if weightClassID != nil {
		classGender, err := usecase.weightClassRepository.FindGenderByID(ctx, *weightClassID)
		if err != nil {
			return nil, entity.Standing{}, err
		}
		if gender != nil && *gender != classGender {
			return nil, entity.Standing{}, errs.ErrWeightClassGenderMismatch
		}
	}

	entries, err := usecase.leaderboardRepository.List(ctx, exerciseID, weightClassID, gender, page)
	if err != nil {
		return nil, entity.Standing{}, err
	}
	// The list is one page of 100, so total and the user's own entry come from a separate query.
	standings, err := usecase.leaderboardRepository.Standings(ctx, &exerciseID, weightClassID, gender, userID)
	if err != nil {
		return nil, entity.Standing{}, err
	}
	return entries, standings[0], nil // exercise was validated, so one row
}

// MyStandings returns the user's place on every exercise board of their own weight class.
func (usecase *Usecase) MyStandings(ctx context.Context, userID int, gender *string, bodyWeight *float64) ([]entity.Standing, error) {
	if gender == nil || bodyWeight == nil {
		return nil, errs.ErrWeightClassNotFound
	}
	profileWeightClassID, err := usecase.weightClassRepository.FindIDByProfile(ctx, *gender, *bodyWeight)
	if err != nil {
		return nil, err
	}
	weightClassID := int32(profileWeightClassID)
	return usecase.leaderboardRepository.Standings(ctx, nil, &weightClassID, nil, userID)
}
