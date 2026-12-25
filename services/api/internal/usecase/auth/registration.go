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

// Register sends a sign-up OTP, unless the email already has a User.
func (usecase *Usecase) Register(ctx context.Context, email string) error {
	return sendOTP(ctx, email, usecase.registrationRepository.Request, usecase.mailer.SendSignupOTP)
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
		user, err := usecase.userRepository.CreateUser(ctx, "lifter"+sixDigits(), email, passwordHash)
		if !errors.Is(err, errs.ErrUsernameTaken) {
			return user, err
		}
	}
	return entity.User{}, errors.New("no free default username after 5 tries")
}

// sendOTP saves a new OTP with request and mails it with send. It answers nil when request refuses the email
// and when the mail fails, so the caller cannot tell which emails exist.
func sendOTP(
	ctx context.Context,
	email string,
	request func(ctx context.Context, email string, otpHash [32]byte) (sent bool, err error),
	send func(ctx context.Context, to, otp string) error,
) error {
	dbCtx, cancelDB := context.WithTimeout(ctx, 5*time.Second)
	defer cancelDB()

	otp := sixDigits()
	sent, err := request(dbCtx, email, sha256.Sum256([]byte(otp)))
	if err != nil || !sent {
		return err
	}

	// Detached from the request: the row is already saved, so a closed browser tab must not cancel the mail.
	mailCtx, cancelMail := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancelMail()

	// Sent inline: a goroutine would be lost on shutdown and the mail is the whole point of the request.
	if err := send(mailCtx, email, otp); err != nil {
		log.Printf("Send OTP email failed: %v", err)
	}
	return nil
}

// sixDigits returns a random number from 000000 to 999999, for OTPs and default usernames.
func sixDigits() string {
	number, _ := rand.Int(rand.Reader, big.NewInt(1_000_000)) // rand.Reader never fails
	return fmt.Sprintf("%06d", number)
}
