// Package aiverifier calls the ai-verifier service.
package aiverifier

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"
	"kheun-Lift-backend-go/services/api/internal/domain/gateway"
)

// The service answers within 155 seconds.
const timeout = 160 * time.Second

// exerciseNames maps the names in the "Exercises" table to the ones the service takes.
var exerciseNames = map[string]string{"Squat": "squat", "Bench Press": "bench_press", "Deadlift": "deadlift"}

var codePattern = regexp.MustCompile(`^[a-z0-9_]{1,64}$`)

type Client struct {
	baseURL string
	token   string
}

var _ gateway.VideoChecker = (*Client)(nil)

func New(baseURL, token string) *Client {
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), token: token}
}

func (client *Client) Check(ctx context.Context, job entity.LiftVideoCheckJob) (entity.VideoCheckResult, error) {
	body, err := json.Marshal(map[string]any{
		"videoUrl": job.VideoURL,
		"exercise": exerciseNames[job.Exercise],
		"weightKg": job.Weight,
		"reps":     job.Reps,
	})
	if err != nil {
		return entity.VideoCheckResult{}, &errs.VideoCheckError{Code: "internal", Err: err}
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, client.baseURL+"/check", bytes.NewReader(body))
	if err != nil {
		return entity.VideoCheckResult{}, &errs.VideoCheckError{Code: "ai_verifier_unreachable", Err: err}
	}
	request.Header.Set("Authorization", "Bearer "+client.token)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Request-ID", fmt.Sprintf("lift-%d-%d", job.LiftID, job.Attempt))

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return entity.VideoCheckResult{}, requestError(err)
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return entity.VideoCheckResult{}, requestError(err)
	}

	var answer struct {
		Code          string          `json:"code"`
		Flags         []string        `json:"flags"`
		Observation   json.RawMessage `json:"observation"`
		Model         string          `json:"model"`
		PromptVersion string          `json:"promptVersion"`
	}
	decodeErr := json.Unmarshal(responseBody, &answer)

	if response.StatusCode != http.StatusOK {
		code := answer.Code
		if !codePattern.MatchString(code) {
			code = "ai_verifier_bad_response"
		}
		return entity.VideoCheckResult{}, &errs.VideoCheckError{
			Code:      code,
			Permanent: response.StatusCode == http.StatusBadRequest || response.StatusCode == http.StatusUnprocessableEntity,
			Err:       fmt.Errorf("status %d", response.StatusCode),
		}
	}
	if decodeErr != nil || answer.Flags == nil {
		return entity.VideoCheckResult{}, &errs.VideoCheckError{Code: "ai_verifier_bad_response", Err: errors.New("unreadable answer")}
	}
	return entity.VideoCheckResult{
		Flags:         answer.Flags,
		Observation:   answer.Observation,
		Model:         answer.Model,
		PromptVersion: answer.PromptVersion,
	}, nil
}

func requestError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return &errs.VideoCheckError{Code: "ai_verifier_timeout", Err: err}
	}
	return &errs.VideoCheckError{Code: "ai_verifier_unreachable", Err: err}
}
