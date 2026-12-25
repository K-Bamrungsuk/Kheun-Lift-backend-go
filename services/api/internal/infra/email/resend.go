package email

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"kheun-Lift-backend-go/services/api/internal/domain/gateway"
)

// ResendMailer sends mail through the Resend HTTP API.
type ResendMailer struct {
	apiKey string
	from   string
	client *http.Client
}

var _ gateway.AuthMailer = (*ResendMailer)(nil)

//go:embed otp.html
var otpHTML string

// otpEmail holds the lines that differ between the OTP emails; the rest of otp.html is shared.
type otpEmail struct {
	subject string
	heading string
	intro   string
	ignore  string
}

var (
	signupEmail = otpEmail{
		subject: "Your Kheun Lift sign-up OTP",
		heading: "Confirm your email",
		intro:   "Enter this OTP on the Kheun Lift sign-up page to choose your password and finish creating your account.",
		ignore:  "Didn't ask for this? Ignore this email. No account is created without the OTP.",
	}
	passwordResetEmail = otpEmail{
		subject: "Your Kheun Lift password reset OTP",
		heading: "Reset your password",
		intro:   "Enter this OTP on the Kheun Lift reset page to choose a new password.",
		ignore:  "Didn't ask for this? Ignore this email. Your password stays the same.",
	}
)

func NewResendMailer(apiKey, from string) *ResendMailer {
	return &ResendMailer{apiKey: apiKey, from: from, client: &http.Client{Timeout: 10 * time.Second}}
}

func (mailer *ResendMailer) SendSignupOTP(ctx context.Context, to, otp string) error {
	return mailer.sendOTP(ctx, to, otp, signupEmail)
}

func (mailer *ResendMailer) SendPasswordReset(ctx context.Context, to, otp string) error {
	return mailer.sendOTP(ctx, to, otp, passwordResetEmail)
}

func (mailer *ResendMailer) sendOTP(ctx context.Context, to, otp string, content otpEmail) error {
	if mailer.apiKey == "" {
		return errors.New("RESEND_API_KEY is not set")
	}

	// Plain replacement is safe: the OTP is 6 digits made by the server and the other values are constants above, never user input.
	html := strings.NewReplacer(
		"{{TITLE}}", content.subject,
		"{{HEADING}}", content.heading,
		"{{INTRO}}", content.intro,
		"{{IGNORE}}", content.ignore,
		"{{OTP}}", otp,
	).Replace(otpHTML)

	body, err := json.Marshal(map[string]any{
		"from":    mailer.from,
		"to":      []string{to},
		"subject": content.subject,
		"html":    html,
		"text":    content.subject + ": " + otp + ". It expires in 10 minutes. " + content.ignore,
	})
	if err != nil {
		return err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", "Bearer "+mailer.apiKey)
	request.Header.Set("Content-Type", "application/json")

	response, err := mailer.client.Do(request)
	if err != nil {
		// The client error holds only the URL and the cause: no key, body or OTP.
		return err
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, response.Body)

	if response.StatusCode < 200 || response.StatusCode > 299 {
		return fmt.Errorf("resend returned status %d", response.StatusCode)
	}
	return nil
}
