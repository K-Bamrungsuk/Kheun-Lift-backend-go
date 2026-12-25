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
	userRepository        repository.UserRepository
	weightClassRepository repository.WeightClassRepository
	profileImageStorage   gateway.ProfileImageStorage
}

func New(
	userRepository repository.UserRepository,
	weightClassRepository repository.WeightClassRepository,
	profileImageStorage gateway.ProfileImageStorage,
) *Usecase {
	return &Usecase{
		userRepository:        userRepository,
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

func (usecase *Usecase) Update(ctx context.Context, userID int, update entity.UserUpdate) (entity.User, error) {
	return usecase.userRepository.Update(ctx, userID, update)
}

func (usecase *Usecase) UploadProfileImage(ctx context.Context, userID int, contentType string, data []byte) (entity.User, error) {
	url, err := usecase.profileImageStorage.Put(ctx, userID, contentType, data)
	if err != nil {
		return entity.User{}, &errs.ProfileImageStorageError{Err: err}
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
		return &errs.ProfileImageStorageError{Err: err}
	}
	return usecase.userRepository.ClearProfileImage(ctx, userID)
}

// DeleteAccount reports a failed image delete as imageError; err stays nil because the account is already gone.
func (usecase *Usecase) DeleteAccount(ctx context.Context, userID int) (imageError error, err error) {
	if err := usecase.userRepository.Delete(ctx, userID); err != nil {
		return nil, err
	}

	// Always delete: an upload whose DB update failed leaves a file while profileImage is NULL.
	// 5s keeps a slow R2 from pushing the response past the server's 15s WriteTimeout.
	// Started after the DB delete, and detached from the request, so the image is still tried once the account is gone.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return usecase.profileImageStorage.Delete(ctx, userID), nil
}

// Admin only

const pageSize = 50

func (usecase *Usecase) ListForAdmin(ctx context.Context, search string, page int32) (entity.UserPageForAdmin, error) {
	// int64 so a huge page number cannot overflow.
	offset := int64(page-1) * pageSize
	users, err := usecase.userRepository.ListForAdmin(ctx, search, pageSize, offset)
	if err != nil {
		return entity.UserPageForAdmin{}, err
	}
	total, err := usecase.userRepository.CountForAdmin(ctx, search)
	if err != nil {
		return entity.UserPageForAdmin{}, err
	}
	return entity.UserPageForAdmin{Users: users, Total: total, PageSize: pageSize}, nil
}

func (usecase *Usecase) GetByIDForAdmin(ctx context.Context, id int32) (entity.UserForAdmin, error) {
	return usecase.userRepository.GetByIDForAdmin(ctx, id)
}
