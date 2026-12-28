package leaderboard_test

import (
	"context"
	"testing"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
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
			exerciseRepository := mocks.NewMockExerciseRepository(t)
			weightClassRepository := mocks.NewMockWeightClassRepository(t)
			exerciseRepository.EXPECT().Exists(mock.Anything, int32(1)).Return(true, nil)
			leaderboardRepository.EXPECT().List(mock.Anything, int32(1), (*int32)(nil), (*string)(nil), int32(1)).Return(nil, nil)
			weightClassRepository.EXPECT().FindByProfile(mock.Anything, gender, bodyWeight).Return(entity.WeightClass{ID: 3}, nil)
			// A fresh slice per call, so one method cannot see what the other filled in.
			leaderboardRepository.EXPECT().Standings(mock.Anything, mock.Anything, mock.Anything, mock.Anything, 7).RunAndReturn(
				func(context.Context, *int32, *int32, *string, int) ([]entity.Standing, error) {
					return []entity.Standing{standing}, nil
				},
			)

			usecase := leaderboardusecase.New(leaderboardRepository, exerciseRepository, weightClassRepository)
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
