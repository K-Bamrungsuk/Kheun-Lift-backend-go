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

var _ gateway.PasswordResetMailer = (*ResendMailer)(nil)

//go:embed password_reset.html
var passwordResetHTML string

func NewResendMailer(apiKey, from string) *ResendMailer {
	return &ResendMailer{apiKey: apiKey, from: from, client: &http.Client{Timeout: 10 * time.Second}}
}

func (mailer *ResendMailer) SendPasswordReset(ctx context.Context, to, code string) error {
	if mailer.apiKey == "" {
		return errors.New("RESEND_API_KEY is not set")
	}

	body, err := json.Marshal(map[string]any{
		"from":    mailer.from,
		"to":      []string{to},
		"subject": "Your Kheun Lift password reset code",
		// Plain ReplaceAll is safe: the code is 6 digits made by the server, never user input.
		"html": strings.ReplaceAll(passwordResetHTML, "{{CODE}}", code),
		"text": "Your Kheun Lift password reset code is: " + code + ". It expires in 10 minutes. If you did not ask for it, ignore this email.",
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
