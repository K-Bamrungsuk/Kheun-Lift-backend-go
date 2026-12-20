package gateway

import "context"

type PasswordResetMailer interface {
	SendPasswordReset(ctx context.Context, to, code string) error
}
