package lift

import (
	"context"

	"kheun-Lift-backend-go/internal/domain/entity"
	"kheun-Lift-backend-go/internal/domain/errs"
	"kheun-Lift-backend-go/internal/domain/repository"
)

type Usecase struct {
	transactor            repository.Transactor
	liftRepository        repository.LiftRepository
	userRepository        repository.UserRepository
	exerciseRepository    repository.ExerciseRepository
	weightClassRepository repository.WeightClassRepository
}

func New(
	transactor repository.Transactor,
	liftRepository repository.LiftRepository,
	userRepository repository.UserRepository,
	exerciseRepository repository.ExerciseRepository,
	weightClassRepository repository.WeightClassRepository,
) *Usecase {
	return &Usecase{
		transactor:            transactor,
		liftRepository:        liftRepository,
		userRepository:        userRepository,
		exerciseRepository:    exerciseRepository,
		weightClassRepository: weightClassRepository,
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

		weightClassID, err := usecase.weightClassRepository.FindIDByProfile(ctx, *gender, *bodyWeight)
		if err != nil {
			return err
		}

		created, err = usecase.liftRepository.Insert(ctx, entity.Lift{
			UserID:        userID,
			ExerciseID:    int(input.ExerciseID),
			WeightClassID: weightClassID,
			Weight:        input.Weight,
			Reps:          int(input.Reps),
			BodyWeight:    bodyWeight,
			Caption:       input.Caption,
			VideoURL:      input.VideoURL,
		})
		return err
	})
	if err != nil {
		return entity.Lift{}, err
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

func (usecase *Usecase) ListByStatus(ctx context.Context, status string) ([]entity.Lift, error) {
	return usecase.liftRepository.ListByStatus(ctx, status)
}

// The row lock stops two admins from reviewing the same lift at once.
func (usecase *Usecase) UpdateStatus(ctx context.Context, id int32, status string, rejectCategory, rejectReason *string) (entity.Lift, error) {
	var updated entity.Lift
	err := usecase.transactor.WithinTransaction(ctx, func(ctx context.Context) error {
		current, err := usecase.liftRepository.LockStatus(ctx, id)
		if err != nil {
			return err
		}
		if current != "pending" {
			return errs.ErrLiftNotPending
		}
		updated, err = usecase.liftRepository.UpdateStatus(ctx, id, status, rejectCategory, rejectReason)
		return err
	})
	if err != nil {
		return entity.Lift{}, err
	}
	return updated, nil
}
