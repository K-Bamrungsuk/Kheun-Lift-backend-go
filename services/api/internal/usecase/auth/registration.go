package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"log"
	"math/big"
	"time"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"
)

// Register sends a sign-up OTP. It answers nil for an email that already has a User and for a failed mail, so the caller cannot tell which emails exist.
func (usecase *Usecase) Register(ctx context.Context, email string) error {
	otp, err := sixDigits()
	if err != nil {
		return err
	}

	dbCtx, cancelDB := context.WithTimeout(ctx, 5*time.Second)
	defer cancelDB()

	sent, err := usecase.registrationRepository.Request(dbCtx, email, sha256.Sum256([]byte(otp)))
	if err != nil || !sent {
		return err
	}

	// Detached from the request: the row is already saved, so a closed browser tab must not cancel the mail.
	mailCtx, cancelMail := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancelMail()

	if err := usecase.mailer.SendSignupOTP(mailCtx, email, otp); err != nil {
		log.Printf("Send sign-up email failed: %v", err)
	}
	return nil
}

// VerifyRegistration creates the User with the password only after the emailed OTP matches, then logs them in.
// The password is set here, not in Register, so only the owner of the inbox can choose it.
func (usecase *Usecase) VerifyRegistration(ctx context.Context, email, otp, password string) (LoginResult, error) {
	// Own context: the attempt count is saved at once and must survive a failed sign-up.
	attemptCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	storedHash, err := usecase.registrationRepository.ConsumeAttempt(attemptCtx, email)
	if err != nil {
		return LoginResult{}, err
	}

	gotHash := sha256.Sum256([]byte(otp))
	if subtle.ConstantTimeCompare(gotHash[:], storedHash[:]) != 1 {
		return LoginResult{}, errs.ErrSignupOTPInvalid
	}

	// Hashed only after the OTP matched, and before the transaction so the slow hash holds no DB connection.
	passwordHash := hashPassword(password)

	ctx, cancel = context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var result LoginResult
	err = usecase.transactor.WithinTransaction(ctx, func(ctx context.Context) error {
		// First, so a replayed OTP fails before anything changes.
		if err := usecase.registrationRepository.Delete(ctx, email, storedHash); err != nil {
			return err
		}

		user, err := usecase.createUserWithDefaultUsername(ctx, email, passwordHash)
		if err != nil {
			return err
		}

		result, err = usecase.createSession(ctx, entity.LoginUser{ID: user.ID, Username: user.Username, Email: user.Email})
		return err
	})
	return result, err
}

// createUserWithDefaultUsername names the User "lifter" plus six random digits; they can change it on their profile.
func (usecase *Usecase) createUserWithDefaultUsername(ctx context.Context, email, passwordHash string) (entity.User, error) {
	for range 5 {
		digits, err := sixDigits()
		if err != nil {
			return entity.User{}, err
		}

		user, err := usecase.userRepository.CreateUser(ctx, "lifter"+digits, email, passwordHash)
		if !errors.Is(err, errs.ErrUsernameTaken) {
			return user, err
		}
	}
	return entity.User{}, errors.New("no free default username after 5 tries")
}

// sixDigits returns a random number from 000000 to 999999, for OTPs and default usernames.
func sixDigits() (string, error) {
	number, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", number), nil
}
