package auth

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"time"

	"kheun-Lift-backend-go/services/api/internal/domain/errs"
)

// ForgotPassword sends a password reset OTP, unless the email is unknown.
func (usecase *Usecase) ForgotPassword(ctx context.Context, email string) error {
	return sendOTP(ctx, email, usecase.passwordResetRepository.Request, usecase.mailer.SendPasswordReset)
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
