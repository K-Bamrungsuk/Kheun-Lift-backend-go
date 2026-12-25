package auth

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"log"
	"time"

	"kheun-Lift-backend-go/services/api/internal/domain/errs"
)

// ForgotPassword answers nil for unknown emails and for a failed mail, so the caller cannot tell which emails exist.
func (usecase *Usecase) ForgotPassword(ctx context.Context, email string) error {
	otp, err := sixDigits()
	if err != nil {
		return err
	}

	dbCtx, cancelDB := context.WithTimeout(ctx, 5*time.Second)
	defer cancelDB()

	sent, err := usecase.passwordResetRepository.Request(dbCtx, email, sha256.Sum256([]byte(otp)))
	if err != nil || !sent {
		return err
	}

	// Detached from the request: the row is already saved, so a closed browser tab must not cancel the mail.
	mailCtx, cancelMail := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancelMail()

	// Sent inline: a goroutine would be lost on shutdown and the mail is the whole point of the request.
	if err := usecase.mailer.SendPasswordReset(mailCtx, email, otp); err != nil {
		log.Printf("Send password reset email failed: %v", err)
	}
	return nil
}

func (usecase *Usecase) ResetPassword(ctx context.Context, email, otp, newPassword string) error {
	// Own context: the attempt count is saved at once and must survive a failed reset.
	attemptCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	userID, storedHash, err := usecase.passwordResetRepository.ConsumeAttempt(attemptCtx, email)
	if err != nil {
		return err
	}

	gotHash := sha256.Sum256([]byte(otp))
	if subtle.ConstantTimeCompare(gotHash[:], storedHash[:]) != 1 {
		return errs.ErrResetOTPInvalid
	}

	// Hashed only after the OTP matched, and before the transaction so the slow hash holds no DB connection.
	passwordHash := hashPassword(newPassword)

	ctx, cancel = context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return usecase.transactor.WithinTransaction(ctx, func(ctx context.Context) error {
		// First, so a replayed OTP fails before anything changes.
		if err := usecase.passwordResetRepository.Delete(ctx, userID, storedHash); err != nil {
			return err
		}
		if err := usecase.userRepository.UpdatePassword(ctx, userID, passwordHash); err != nil {
			return err
		}
		return usecase.sessionRepository.DeleteByUser(ctx, userID)
	})
}
