package leaderboard_test

import (
	"context"
	"encoding/json"
	"testing"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"
	"kheun-Lift-backend-go/services/api/internal/domain/repository/mocks"
	leaderboardusecase "kheun-Lift-backend-go/services/api/internal/usecase/leaderboard"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestTopPercent(t *testing.T) {
	gender, bodyWeight := "male", 80.5
	percent := func(value int) *int { return &value }

	tests := []struct {
		name  string
		rank  int // 0 = the user has no lift on the board
		total int
		want  *int
	}{
		{name: "rounded up", rank: 12, total: 57, want: percent(22)},
		{name: "ten lifters", rank: 2, total: 10, want: percent(20)},
		{name: "exactly half", rank: 25, total: 50, want: percent(50)},
		{name: "just over half", rank: 51, total: 101},
		{name: "first", rank: 1, total: 57},
		{name: "last", rank: 57, total: 57},
		{name: "under ten lifters", rank: 3, total: 9},
		{name: "no rank", total: 57},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			standing := entity.Standing{Total: test.total}
			if test.rank != 0 {
				standing.Me = &entity.LeaderboardEntry{Rank: test.rank}
			}
			leaderboardRepository := mocks.NewMockLeaderboardRepository(t)
			weightClassRepository := mocks.NewMockWeightClassRepository(t)
			leaderboardRepository.EXPECT().List(mock.Anything, int32(1), (*int32)(nil), (*string)(nil), int32(1), 7).Return(nil, standing, nil)
			weightClassRepository.EXPECT().FindByProfile(mock.Anything, gender, bodyWeight).Return(entity.WeightClass{ID: 3}, nil)
			leaderboardRepository.EXPECT().Standings(mock.Anything, mock.Anything, mock.Anything, mock.Anything, 7).Return([]entity.Standing{standing}, nil)

			usecase := leaderboardusecase.New(leaderboardRepository, weightClassRepository)
			_, listed, err := usecase.List(context.Background(), 1, nil, nil, 1, 7)
			require.NoError(t, err)
			mine, err := usecase.MyStandings(context.Background(), 7, &gender, &bodyWeight)
			require.NoError(t, err)
			require.Len(t, mine, 1)

			assert.Equal(t, test.want, listed.TopPercent)
			assert.Equal(t, test.want, mine[0].TopPercent)
		})
	}
}

func TestListWeightClassErrors(t *testing.T) {
	weightClassID, female := int32(3), "female"
	var men entity.Standing
	require.NoError(t, json.Unmarshal([]byte(`{"weightClass": {"id": 3, "gender": "male"}}`), &men))

	tests := []struct {
		name     string
		standing entity.Standing
		want     error
	}{
		{name: "no such class", want: errs.ErrWeightClassNotFound},
		{name: "class of the other gender", standing: men, want: errs.ErrWeightClassGenderMismatch},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			leaderboardRepository := mocks.NewMockLeaderboardRepository(t)
			leaderboardRepository.EXPECT().List(mock.Anything, int32(1), &weightClassID, &female, int32(1), 7).Return(nil, test.standing, nil)

			usecase := leaderboardusecase.New(leaderboardRepository, mocks.NewMockWeightClassRepository(t))
			_, _, err := usecase.List(context.Background(), 1, &weightClassID, &female, 1, 7)

			assert.ErrorIs(t, err, test.want)
		})
	}
}
