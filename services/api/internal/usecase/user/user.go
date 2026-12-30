package user

import (
	"context"
	"errors"
	"time"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"
	"kheun-Lift-backend-go/services/api/internal/domain/gateway"
	"kheun-Lift-backend-go/services/api/internal/domain/repository"
)

type Usecase struct {
	transactor            repository.Transactor
	userRepository        repository.UserRepository
	liftRepository        repository.LiftRepository
	weightClassRepository repository.WeightClassRepository
	profileImageStorage   gateway.ProfileImageStorage
}

func New(
	transactor repository.Transactor,
	userRepository repository.UserRepository,
	liftRepository repository.LiftRepository,
	weightClassRepository repository.WeightClassRepository,
	profileImageStorage gateway.ProfileImageStorage,
) *Usecase {
	return &Usecase{
		transactor:            transactor,
		userRepository:        userRepository,
		liftRepository:        liftRepository,
		weightClassRepository: weightClassRepository,
		profileImageStorage:   profileImageStorage,
	}
}

func (usecase *Usecase) GetByID(ctx context.Context, id int32) (entity.PublicUser, error) {
	return usecase.userRepository.GetByID(ctx, id)
}

// FindWeightClass returns nil when the profile has no gender or body weight, or no class fits.
func (usecase *Usecase) FindWeightClass(ctx context.Context, gender *string, bodyWeight *float64) (*entity.WeightClass, error) {
	if gender == nil || bodyWeight == nil {
		return nil, nil
	}
	weightClass, err := usecase.weightClassRepository.FindByProfile(ctx, *gender, *bodyWeight)
	if errors.Is(err, errs.ErrWeightClassNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &weightClass, nil
}

// Update retires the user's lifts when it moves them to another weight class, and saves nothing if that is not confirmed.
func (usecase *Usecase) Update(ctx context.Context, userID int, update entity.UserUpdate, confirmClassChange bool) (entity.User, error) {
	var updated entity.User
	err := usecase.transactor.WithinTransaction(ctx, func(ctx context.Context) error {
		// The same lock as posting a lift, so none is filed under the old class after the change.
		bodyWeight, gender, err := usecase.userRepository.LockProfile(ctx, userID)
		if err != nil {
			return err
		}
		oldClass, err := usecase.FindWeightClass(ctx, gender, bodyWeight)
		if err != nil {
			return err
		}
		updated, err = usecase.userRepository.Update(ctx, userID, update)
		if err != nil {
			return err
		}
		newClass, err := usecase.FindWeightClass(ctx, updated.Gender, updated.BodyWeight)
		if err != nil {
			return err
		}
		if oldClass == nil || (newClass != nil && newClass.ID == oldClass.ID) {
			return nil
		}
		if !confirmClassChange {
			return errs.ErrWeightClassNotConfirmed
		}
		return usecase.liftRepository.RetireByUser(ctx, userID)
	})
	if err != nil {
		return entity.User{}, err
	}
	return updated, nil
}

func (usecase *Usecase) UploadProfileImage(ctx context.Context, userID int, contentType string, data []byte) (entity.User, error) {
	url, err := usecase.profileImageStorage.Put(ctx, userID, contentType, data)
	if err != nil {
		return entity.User{}, err
	}

	// Detached from the 15s upload budget so a slow R2 call cannot shorten the database's 5s, and the URL is saved even if the client leaves.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	return usecase.userRepository.Update(ctx, userID, entity.UserUpdate{ProfileImage: &url})
}

func (usecase *Usecase) DeleteProfileImage(ctx context.Context, userID int) error {
	// Delete from R2 first: a 200 must mean the photo is really gone.
	// R2 does not error on a missing key, so calling this without an image is fine.
	if err := usecase.profileImageStorage.Delete(ctx, userID); err != nil {
		return err
	}

	// Detached from the R2 budget and the request: the photo is gone, so its link must go too even if the client leaves.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return usecase.userRepository.ClearProfileImage(ctx, userID)
}

// DeleteAccount deletes the photo first: a 200 must mean both are gone, and a failed photo delete keeps the account so the user can try again.
func (usecase *Usecase) DeleteAccount(ctx context.Context, userID int) error {
	// Always delete: an upload whose DB update failed leaves a file while profileImage is NULL.
	if err := usecase.profileImageStorage.Delete(ctx, userID); err != nil {
		return err
	}

	// Detached from the R2 budget and the request: the photo is gone, so the account must follow even if the client leaves.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return usecase.userRepository.Delete(ctx, userID)
}

// Admin only

const pageSize = 50

func (usecase *Usecase) ListForAdmin(ctx context.Context, query entity.UserQueryForAdmin, page int32) (entity.UserPageForAdmin, error) {
	// int64 so a huge page number cannot overflow.
	offset := int64(page-1) * pageSize
	users, weightClassCounts, err := usecase.userRepository.ListForAdmin(ctx, query, pageSize, offset)
	if err != nil {
		return entity.UserPageForAdmin{}, err
	}
	// Users without a class are counted too, so the class counts add up to the total.
	total := 0
	for _, class := range weightClassCounts {
		total += class.Count
	}
	return entity.UserPageForAdmin{Users: users, Total: total, PageSize: pageSize, WeightClassCounts: weightClassCounts}, nil
}

func (usecase *Usecase) GetByIDForAdmin(ctx context.Context, id int32) (entity.UserForAdmin, error) {
	return usecase.userRepository.GetByIDForAdmin(ctx, id)
}
