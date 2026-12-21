package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"time"

	"kheun-Lift-backend-go/internal/domain/entity"
	"kheun-Lift-backend-go/internal/domain/errs"
	"kheun-Lift-backend-go/internal/domain/gateway"
	"kheun-Lift-backend-go/internal/domain/repository"
)

type Usecase struct {
	transactor              repository.Transactor
	userRepository          repository.UserRepository
	sessionRepository       repository.SessionRepository
	passwordResetRepository repository.PasswordResetRepository
	mailer                  gateway.PasswordResetMailer
}

func New(
	transactor repository.Transactor,
	userRepository repository.UserRepository,
	sessionRepository repository.SessionRepository,
	passwordResetRepository repository.PasswordResetRepository,
	mailer gateway.PasswordResetMailer,
) *Usecase {
	return &Usecase{
		transactor:              transactor,
		userRepository:          userRepository,
		sessionRepository:       sessionRepository,
		passwordResetRepository: passwordResetRepository,
		mailer:                  mailer,
	}
}

type RegisterInput struct {
	Username string
	Email    string
	Password string
}

type LoginInput struct {
	Email    string
	Password string
}

type LoginResult struct {
	User      entity.LoginUser
	Token     string
	ExpiresAt time.Time
}

func (usecase *Usecase) Register(ctx context.Context, input RegisterInput) (entity.User, error) {
	passwordHash := hashPassword(input.Password)

	// Started after hashing so the slow hash does not use up the database budget.
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return usecase.userRepository.CreateUser(ctx, input.Username, input.Email, passwordHash)
}

func (usecase *Usecase) Login(ctx context.Context, input LoginInput) (LoginResult, error) {
	user, passwordHash, err := usecase.userRepository.FindLoginUser(ctx, input.Email)
	missingUser := errors.Is(err, errs.ErrUserNotFound)

	if err != nil && !missingUser {
		return LoginResult{}, err
	}

	if missingUser {
		passwordHash = dummyPasswordHash
	}

	matches, err := verifyPassword(input.Password, passwordHash)
	if err != nil {
		return LoginResult{}, err
	}
	if !matches || missingUser {
		return LoginResult{}, errs.ErrInvalidCredentials
	}

	return usecase.createSession(ctx, user)
}

// createSession is shared by password login, sign-up verification and Google login.
func (usecase *Usecase) createSession(ctx context.Context, user entity.LoginUser) (LoginResult, error) {
	token := make([]byte, 32)
	rand.Read(token)

	value := base64.RawURLEncoding.EncodeToString(token)
	tokenHash := sha256.Sum256([]byte(value))
	expiresAt := time.Now().UTC().Add(24 * time.Hour)

	if err := usecase.sessionRepository.CreateSession(ctx, tokenHash, user.ID, expiresAt); err != nil {
		return LoginResult{}, err
	}

	return LoginResult{
		User:      user,
		Token:     value,
		ExpiresAt: expiresAt,
	}, nil
}

func (usecase *Usecase) FindSession(ctx context.Context, token string) (entity.Session, error) {
	tokenHash := sha256.Sum256([]byte(token))
	return usecase.sessionRepository.FindSession(ctx, tokenHash)
}

func (usecase *Usecase) Logout(ctx context.Context, tokenHash [32]byte) error {
	return usecase.sessionRepository.DeleteSession(ctx, tokenHash)
}
