package leaderboard

import (
	"context"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"
	"kheun-Lift-backend-go/services/api/internal/domain/repository"
)

type Usecase struct {
	leaderboardRepository repository.LeaderboardRepository
	weightClassRepository repository.WeightClassRepository
}

func New(
	leaderboardRepository repository.LeaderboardRepository,
	weightClassRepository repository.WeightClassRepository,
) *Usecase {
	return &Usecase{
		leaderboardRepository: leaderboardRepository,
		weightClassRepository: weightClassRepository,
	}
}

func (usecase *Usecase) List(ctx context.Context, exerciseID int32, weightClassID *int32, gender *string, page int32, userID int) ([]entity.LeaderboardEntry, entity.Standing, error) {
	// The list is one page of 100, so total and the user's own entry are in the standing.
	entries, standing, err := usecase.leaderboardRepository.List(ctx, exerciseID, weightClassID, gender, page, userID)
	if err != nil {
		return nil, entity.Standing{}, err
	}
	// The standing carries the class, so checking it takes no query of its own.
	if weightClassID != nil {
		if standing.WeightClass == nil {
			return nil, entity.Standing{}, errs.ErrWeightClassNotFound
		}
		if gender != nil && *gender != standing.WeightClass.Gender {
			return nil, entity.Standing{}, errs.ErrWeightClassGenderMismatch
		}
	}
	standing.TopPercent = topPercent(standing)
	return entries, standing, nil
}

// MyStandings returns the user's place on every exercise board of their own weight class.
func (usecase *Usecase) MyStandings(ctx context.Context, userID int, gender *string, bodyWeight *float64) ([]entity.Standing, error) {
	if gender == nil || bodyWeight == nil {
		return nil, errs.ErrWeightClassNotFound
	}
	weightClass, err := usecase.weightClassRepository.FindByProfile(ctx, *gender, *bodyWeight)
	if err != nil {
		return nil, err
	}
	weightClassID := int32(weightClass.ID)
	standings, err := usecase.leaderboardRepository.Standings(ctx, nil, &weightClassID, nil, userID)
	if err != nil {
		return nil, err
	}
	for i := range standings {
		standings[i].TopPercent = topPercent(standings[i])
	}
	return standings, nil
}

// topPercent is the user's "Top X%" place on the board; nil when not worth showing.
func topPercent(standing entity.Standing) *int {
	// Under 10 lifters a percentage says too little.
	if standing.Me == nil || standing.Total < 10 || standing.Me.Rank == 1 {
		return nil
	}
	// Rounded up so it never overstates the place.
	percent := (standing.Me.Rank*100 + standing.Total - 1) / standing.Total
	// The lower half reads badly as "Top"; rank and total are still sent.
	if percent > 50 {
		return nil
	}
	return &percent
}
