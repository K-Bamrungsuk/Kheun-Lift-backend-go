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

	"kheun-Lift-backend-go/internal/domain/gateway"
)

// ResendMailer sends mail through the Resend HTTP API.
type ResendMailer struct {
	apiKey string
	from   string
	client *http.Client
}

var _ gateway.AuthMailer = (*ResendMailer)(nil)

//go:embed code.html
var codeHTML string

// codeEmail holds the lines that differ between the code emails; the rest of code.html is shared.
type codeEmail struct {
	subject string
	heading string
	intro   string
	ignore  string
}

var (
	signupEmail = codeEmail{
		subject: "Your Kheun Lift sign-up code",
		heading: "Confirm your email",
		intro:   "Enter this code on the Kheun Lift sign-up page to choose your password and finish creating your account.",
		ignore:  "Didn't ask for this? Ignore this email. No account is created without the code.",
	}
	passwordResetEmail = codeEmail{
		subject: "Your Kheun Lift password reset code",
		heading: "Reset your password",
		intro:   "Enter this code on the Kheun Lift reset page to choose a new password.",
		ignore:  "Didn't ask for this? Ignore this email. Your password stays the same.",
	}
)

func NewResendMailer(apiKey, from string) *ResendMailer {
	return &ResendMailer{apiKey: apiKey, from: from, client: &http.Client{Timeout: 10 * time.Second}}
}

func (mailer *ResendMailer) SendSignupCode(ctx context.Context, to, code string) error {
	return mailer.sendCode(ctx, to, code, signupEmail)
}

func (mailer *ResendMailer) SendPasswordReset(ctx context.Context, to, code string) error {
	return mailer.sendCode(ctx, to, code, passwordResetEmail)
}

func (mailer *ResendMailer) sendCode(ctx context.Context, to, code string, content codeEmail) error {
	if mailer.apiKey == "" {
		return errors.New("RESEND_API_KEY is not set")
	}

	// Plain replacement is safe: the code is 6 digits made by the server and the other values are constants above, never user input.
	html := strings.NewReplacer(
		"{{TITLE}}", content.subject,
		"{{HEADING}}", content.heading,
		"{{INTRO}}", content.intro,
		"{{IGNORE}}", content.ignore,
		"{{CODE}}", code,
	).Replace(codeHTML)

	body, err := json.Marshal(map[string]any{
		"from":    mailer.from,
		"to":      []string{to},
		"subject": content.subject,
		"html":    html,
		"text":    content.subject + ": " + code + ". It expires in 10 minutes. " + content.ignore,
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
		// The client error holds only the URL and the cause: no key, body or code.
		return err
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, response.Body)

	if response.StatusCode < 200 || response.StatusCode > 299 {
		return fmt.Errorf("resend returned status %d", response.StatusCode)
	}
	return nil
}
