package gateway

import "context"

type AuthMailer interface {
	SendSignupOTP(ctx context.Context, to, otp string) error
	SendPasswordReset(ctx context.Context, to, otp string) error
}
