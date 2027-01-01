package lift

import (
	"context"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"
	"kheun-Lift-backend-go/services/api/internal/domain/repository"
)

type Usecase struct {
	transactor               repository.Transactor
	liftRepository           repository.LiftRepository
	userRepository           repository.UserRepository
	exerciseRepository       repository.ExerciseRepository
	weightClassRepository    repository.WeightClassRepository
	liftVideoCheckRepository repository.LiftVideoCheckRepository
	achievementRepository    repository.AchievementRepository
	wakeVideoCheck           func() // nil when videos are not checked
}

func New(
	transactor repository.Transactor,
	liftRepository repository.LiftRepository,
	userRepository repository.UserRepository,
	exerciseRepository repository.ExerciseRepository,
	weightClassRepository repository.WeightClassRepository,
	liftVideoCheckRepository repository.LiftVideoCheckRepository,
	achievementRepository repository.AchievementRepository,
	wakeVideoCheck func(),
) *Usecase {
	return &Usecase{
		transactor:               transactor,
		liftRepository:           liftRepository,
		userRepository:           userRepository,
		exerciseRepository:       exerciseRepository,
		weightClassRepository:    weightClassRepository,
		liftVideoCheckRepository: liftVideoCheckRepository,
		achievementRepository:    achievementRepository,
		wakeVideoCheck:           wakeVideoCheck,
	}
}

type CreateInput struct {
	ExerciseID int32
	Weight     float64
	Reps       int32
	Caption    *string
	VideoURL   *string
}

func (usecase *Usecase) Create(ctx context.Context, userID int, input CreateInput) (entity.Lift, error) {
	var created entity.Lift

	err := usecase.transactor.WithinTransaction(ctx, func(ctx context.Context) error {
		bodyWeight, gender, err := usecase.userRepository.LockProfile(ctx, userID)
		if err != nil {
			return err
		}
		if bodyWeight == nil || gender == nil {
			return errs.ErrProfileIncomplete
		}

		exists, err := usecase.exerciseRepository.Exists(ctx, input.ExerciseID)
		if err != nil {
			return err
		}
		if !exists {
			return errs.ErrExerciseNotFound
		}

		exists, err = usecase.liftRepository.Exists(ctx, userID, input.ExerciseID, input.Weight, input.Reps)
		if err != nil {
			return err
		}
		if exists {
			return errs.ErrLiftDuplicate
		}

		// The handler has already refused anything but a YouTube link.
		videoID, _ := entity.YouTubeVideoID(*input.VideoURL)
		exists, err = usecase.liftRepository.RetiredVideoExists(ctx, userID, input.ExerciseID, videoID)
		if err != nil {
			return err
		}
		if exists {
			return errs.ErrLiftVideoRetired
		}

		weightClass, err := usecase.weightClassRepository.FindByProfile(ctx, *gender, *bodyWeight)
		if err != nil {
			return err
		}

		created, err = usecase.liftRepository.Insert(ctx, entity.Lift{
			UserID:        userID,
			ExerciseID:    int(input.ExerciseID),
			WeightClassID: weightClass.ID,
			Weight:        input.Weight,
			Reps:          int(input.Reps),
			BodyWeight:    bodyWeight,
			Caption:       input.Caption,
			VideoURL:      input.VideoURL,
		})
		if err != nil || usecase.wakeVideoCheck == nil {
			return err
		}
		return usecase.liftVideoCheckRepository.Queue(ctx, created.ID)
	})
	if err != nil {
		return entity.Lift{}, err
	}
	// Only after the commit, so the worker can see the job.
	if usecase.wakeVideoCheck != nil {
		usecase.wakeVideoCheck()
	}
	return created, nil
}

func (usecase *Usecase) ListByUser(ctx context.Context, userID int) ([]entity.Lift, error) {
	return usecase.liftRepository.ListByUser(ctx, userID)
}

func (usecase *Usecase) ListVerifiedByUser(ctx context.Context, userID int) ([]entity.Lift, error) {
	return usecase.liftRepository.ListVerifiedByUser(ctx, userID)
}

func (usecase *Usecase) GetByID(ctx context.Context, id int32, viewerID int) (entity.Lift, error) {
	return usecase.liftRepository.GetByID(ctx, id, viewerID)
}

func (usecase *Usecase) UpdateCaption(ctx context.Context, id int32, userID int, caption string) (entity.Lift, error) {
	return usecase.liftRepository.UpdateCaption(ctx, id, userID, caption)
}

func (usecase *Usecase) Delete(ctx context.Context, id int32, userID int) error {
	return usecase.liftRepository.DeleteByID(ctx, id, userID)
}

// Admin only

const pageSize = 50

func (usecase *Usecase) ListForAdmin(ctx context.Context, query entity.LiftQueryForAdmin, page int32) (entity.LiftQueueForAdmin, error) {
	// int64 so a huge page number cannot overflow.
	offset := int64(page-1) * pageSize
	lifts, counts, weightClassCounts, err := usecase.liftRepository.ListForAdmin(ctx, query, pageSize, offset)
	if err != nil {
		return entity.LiftQueueForAdmin{}, err
	}
	// Every lift has a class, so the class counts add up to the total.
	total := 0
	for _, class := range weightClassCounts {
		total += class.Count
	}
	return entity.LiftQueueForAdmin{
		Lifts: lifts, Total: total, PageSize: pageSize, Counts: counts, WeightClassCounts: weightClassCounts,
	}, nil
}

func (usecase *Usecase) ListByUserForAdmin(ctx context.Context, userID int, status string, page int32) (entity.LiftPageForAdmin, error) {
	offset := int64(page-1) * pageSize
	lifts, total, counts, err := usecase.liftRepository.ListByUserForAdmin(ctx, userID, status, pageSize, offset)
	if err != nil {
		return entity.LiftPageForAdmin{}, err
	}
	return entity.LiftPageForAdmin{Lifts: lifts, Total: total, PageSize: pageSize, Counts: counts}, nil
}

func (usecase *Usecase) ListVideoCheckLogsForAdmin(ctx context.Context, outcome, sort string, page int32) (entity.LiftVideoCheckLogPage, error) {
	offset := int64(page-1) * pageSize
	logs, total, counts, err := usecase.liftRepository.ListVideoCheckLogsForAdmin(ctx, outcome, sort, pageSize, offset)
	if err != nil {
		return entity.LiftVideoCheckLogPage{}, err
	}
	return entity.LiftVideoCheckLogPage{Logs: logs, Total: total, PageSize: pageSize, Counts: counts}, nil
}

func (usecase *Usecase) VideoCheckStatsForAdmin(ctx context.Context) (entity.LiftVideoCheckStats, error) {
	return usecase.liftVideoCheckRepository.StatsForAdmin(ctx)
}

type UpdateStatusInput struct {
	ReviewerID     int
	CurrentStatus  string // the status the admin saw
	Status         string
	RejectCategory *string
	RejectReason   *string
}

// UpdateStatus unlocks the owner's new achievements when it verifies a lift. Revoking takes none back.
// The row lock stops two admins from reviewing the same lift at once.
func (usecase *Usecase) UpdateStatus(ctx context.Context, id int32, input UpdateStatusInput) (entity.LiftForAdmin, error) {
	switch [2]string{input.CurrentStatus, input.Status} {
	case [2]string{"pending", "verified"}, [2]string{"pending", "rejected"}, [2]string{"verified", "revoked"}:
	default:
		return entity.LiftForAdmin{}, errs.ErrLiftStatusNotAllowed
	}

	var updated entity.LiftForAdmin
	err := usecase.transactor.WithinTransaction(ctx, func(ctx context.Context) error {
		current, err := usecase.liftRepository.LockStatus(ctx, id)
		if err != nil {
			return err
		}
		if current != input.CurrentStatus {
			return errs.ErrLiftStatusChanged
		}
		updated, err = usecase.liftRepository.UpdateStatus(ctx, id, input.Status, input.RejectCategory, input.RejectReason, &input.ReviewerID)
		if err != nil || input.Status != "verified" {
			return err
		}
		lifts, err := usecase.liftRepository.ListVerifiedByUser(ctx, updated.UserID)
		if err != nil {
			return err
		}
		rules, err := usecase.achievementRepository.ListRules(ctx)
		if err != nil {
			return err
		}
		return usecase.achievementRepository.Unlock(ctx, updated.UserID, entity.ReachedAchievements(rules, lifts))
	})
	if err != nil {
		return entity.LiftForAdmin{}, err
	}
	return updated, nil
}
