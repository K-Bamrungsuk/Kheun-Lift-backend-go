package gateway

import "context"

type AuthMailer interface {
	SendSignupCode(ctx context.Context, to, code string) error
	SendPasswordReset(ctx context.Context, to, code string) error
}
