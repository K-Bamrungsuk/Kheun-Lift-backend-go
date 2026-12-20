package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"log"
	"math/big"
	"time"

	"kheun-Lift-backend-go/internal/domain/errs"
)

// ForgotPassword answers nil for unknown emails and for a failed mail, so the caller cannot tell which emails exist.
func (usecase *Usecase) ForgotPassword(ctx context.Context, email string) error {
	number, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return err
	}
	code := fmt.Sprintf("%06d", number)

	dbCtx, cancelDB := context.WithTimeout(ctx, 5*time.Second)
	defer cancelDB()

	sent, err := usecase.passwordResetRepository.Request(dbCtx, email, sha256.Sum256([]byte(code)))
	if err != nil || !sent {
		return err
	}

	// Detached from the request: the row is already saved, so a closed browser tab must not cancel the mail.
	mailCtx, cancelMail := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancelMail()

	// Sent inline: a goroutine would be lost on shutdown and the mail is the whole point of the request.
	if err := usecase.mailer.SendPasswordReset(mailCtx, email, code); err != nil {
		log.Printf("Send password reset email failed: %v", err)
	}
	return nil
}

func (usecase *Usecase) ResetPassword(ctx context.Context, email, code, newPassword string) error {
	// Own context: the attempt count is saved at once and must survive a failed reset.
	attemptCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	userID, storedHash, err := usecase.passwordResetRepository.ConsumeAttempt(attemptCtx, email)
	if err != nil {
		return err
	}

	gotHash := sha256.Sum256([]byte(code))
	if subtle.ConstantTimeCompare(gotHash[:], storedHash[:]) != 1 {
		return errs.ErrResetCodeInvalid
	}

	// Hashed only after the code matched, and before the transaction so the slow hash holds no DB connection.
	passwordHash := hashPassword(newPassword)

	ctx, cancel = context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return usecase.transactor.WithinTransaction(ctx, func(ctx context.Context) error {
		// First, so a replayed code fails before anything changes.
		if err := usecase.passwordResetRepository.Delete(ctx, userID, storedHash); err != nil {
			return err
		}
		if err := usecase.userRepository.UpdatePassword(ctx, userID, passwordHash); err != nil {
			return err
		}
		return usecase.sessionRepository.DeleteByUser(ctx, userID)
	})
}
