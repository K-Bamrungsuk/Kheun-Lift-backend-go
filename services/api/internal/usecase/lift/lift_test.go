package lift_test

import (
	"context"
	"testing"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"
	"kheun-Lift-backend-go/services/api/internal/domain/repository/mocks"
	liftusecase "kheun-Lift-backend-go/services/api/internal/usecase/lift"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreate(t *testing.T) {
	bodyWeight := 80.5
	gender := "male"
	videoURL := "https://youtu.be/dQw4w9WgXcQ"
	input := liftusecase.CreateInput{ExerciseID: 1, Weight: 100, Reps: 5, VideoURL: &videoURL}

	tests := []struct {
		name       string
		bodyWeight *float64
		duplicate  bool
		oldVideo   bool
		classErr   error
		wantErr    error
		wantInsert bool
	}{
		{name: "success", bodyWeight: &bodyWeight, wantInsert: true},
		{name: "profile incomplete", wantErr: errs.ErrProfileIncomplete},
		{name: "duplicate", bodyWeight: &bodyWeight, duplicate: true, wantErr: errs.ErrLiftDuplicate},
		{name: "video from the old class", bodyWeight: &bodyWeight, oldVideo: true, wantErr: errs.ErrLiftVideoRetired},
		{name: "weight class not found", bodyWeight: &bodyWeight, classErr: errs.ErrWeightClassNotFound, wantErr: errs.ErrWeightClassNotFound},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			transactor := mocks.NewMockTransactor(t)
			transactor.EXPECT().WithinTransaction(mock.Anything, mock.Anything).RunAndReturn(
				func(ctx context.Context, fn func(ctx context.Context) error) error { return fn(ctx) },
			)
			userRepository := mocks.NewMockUserRepository(t)
			userRepository.EXPECT().LockProfile(mock.Anything, 7).Return(test.bodyWeight, &gender, nil)
			exerciseRepository := mocks.NewMockExerciseRepository(t)
			liftRepository := mocks.NewMockLiftRepository(t)
			weightClassRepository := mocks.NewMockWeightClassRepository(t)

			if test.bodyWeight != nil {
				exerciseRepository.EXPECT().Exists(mock.Anything, int32(1)).Return(true, nil)
				liftRepository.EXPECT().Exists(mock.Anything, 7, int32(1), 100.0, int32(5)).Return(test.duplicate, nil)
			}
			if test.bodyWeight != nil && !test.duplicate {
				liftRepository.EXPECT().RetiredVideoExists(mock.Anything, 7, int32(1), "dQw4w9WgXcQ").Return(test.oldVideo, nil)
			}
			if test.bodyWeight != nil && !test.duplicate && !test.oldVideo {
				weightClassRepository.EXPECT().FindByProfile(mock.Anything, gender, bodyWeight).Return(entity.WeightClass{ID: 3}, test.classErr)
			}
			if test.wantInsert {
				liftRepository.EXPECT().Insert(mock.Anything, entity.Lift{
					UserID: 7, ExerciseID: 1, WeightClassID: 3, Weight: 100, Reps: 5, BodyWeight: &bodyWeight, VideoURL: &videoURL,
				}).Return(entity.Lift{ID: 9}, nil)
			}

			usecase := liftusecase.New(transactor, liftRepository, userRepository, exerciseRepository, weightClassRepository, nil, nil, nil)
			lift, err := usecase.Create(context.Background(), 7, input)

			assert.ErrorIs(t, err, test.wantErr)
			if test.wantInsert {
				assert.Equal(t, 9, lift.ID)
			}
		})
	}
}

func TestUpdateStatus(t *testing.T) {
	category, reason := "lockout", "left knee"
	tests := []struct {
		name       string
		current    string
		seen       string
		status     string
		lockErr    error
		wantErr    error
		wantUpdate bool
	}{
		{name: "verify", current: "pending", seen: "pending", status: "verified", wantUpdate: true},
		{name: "reject", current: "pending", seen: "pending", status: "rejected", wantUpdate: true},
		{name: "revoke", current: "verified", seen: "verified", status: "revoked", wantUpdate: true},
		{name: "status changed", current: "verified", seen: "pending", status: "rejected", wantErr: errs.ErrLiftStatusChanged},
		{name: "not found", seen: "pending", status: "verified", lockErr: errs.ErrLiftNotFound, wantErr: errs.ErrLiftNotFound},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			transactor := mocks.NewMockTransactor(t)
			transactor.EXPECT().WithinTransaction(mock.Anything, mock.Anything).RunAndReturn(
				func(ctx context.Context, fn func(ctx context.Context) error) error { return fn(ctx) },
			)
			liftRepository := mocks.NewMockLiftRepository(t)
			liftRepository.EXPECT().LockStatus(mock.Anything, int32(4)).Return(test.current, test.lockErr)
			if test.wantUpdate {
				reviewerID := 7
				liftRepository.EXPECT().UpdateStatus(mock.Anything, int32(4), test.status, &category, &reason, &reviewerID).
					Return(entity.LiftForAdmin{Lift: entity.Lift{ID: 4, UserID: 5}}, nil)
			}
			// No Unlock expectation for the other statuses: the mock fails the test if they touch achievements.
			achievementRepository := mocks.NewMockAchievementRepository(t)
			if test.wantUpdate && test.status == "verified" {
				liftRepository.EXPECT().ListVerifiedByUser(mock.Anything, 5).Return([]entity.Lift{{ExerciseID: 1, Weight: 100}}, nil)
				achievementRepository.EXPECT().ListRules(mock.Anything).Return([]entity.AchievementRule{{AchievementID: 9, Metric: "lift_count", Threshold: 1}}, nil)
				achievementRepository.EXPECT().Unlock(mock.Anything, 5, []int{9}).Return(nil)
			}

			usecase := liftusecase.New(transactor, liftRepository, mocks.NewMockUserRepository(t), mocks.NewMockExerciseRepository(t), mocks.NewMockWeightClassRepository(t), nil, achievementRepository, nil)
			lift, err := usecase.UpdateStatus(context.Background(), 4, liftusecase.UpdateStatusInput{
				ReviewerID: 7, CurrentStatus: test.seen, Status: test.status, RejectCategory: &category, RejectReason: &reason,
			})

			assert.ErrorIs(t, err, test.wantErr)
			if test.wantUpdate {
				assert.Equal(t, 4, lift.ID)
			}
		})
	}
}

func TestUpdateStatusNotAllowed(t *testing.T) {
	pairs := [][2]string{
		{"", "verified"}, {"verified", "rejected"}, {"pending", "revoked"}, {"rejected", "verified"}, {"revoked", "verified"},
	}
	for _, pair := range pairs {
		t.Run(pair[0]+" to "+pair[1], func(t *testing.T) {
			// The mocks expect no calls, so any database access fails the test.
			usecase := liftusecase.New(mocks.NewMockTransactor(t), mocks.NewMockLiftRepository(t), mocks.NewMockUserRepository(t), mocks.NewMockExerciseRepository(t), mocks.NewMockWeightClassRepository(t), nil, nil, nil)
			_, err := usecase.UpdateStatus(context.Background(), 4, liftusecase.UpdateStatusInput{CurrentStatus: pair[0], Status: pair[1]})
			assert.ErrorIs(t, err, errs.ErrLiftStatusNotAllowed)
		})
	}
}
