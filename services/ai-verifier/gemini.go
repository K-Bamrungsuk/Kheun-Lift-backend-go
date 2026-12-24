package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"
)

const geminiTimeout = 75 * time.Second

var (
	//go:embed prompts/observe.txt
	observePrompt string
	//go:embed prompts/observe.schema.json
	observeSchema string
	//go:embed prompts/confirm.txt
	confirmPrompt string
	//go:embed prompts/confirm.schema.json
	confirmSchema string

	// promptVersion changes by itself whenever a prompt or schema does.
	promptVersion = hashPrompts()
)

func hashPrompts() string {
	sum := sha256.Sum256([]byte(observePrompt + observeSchema + confirmPrompt + confirmSchema))
	return hex.EncodeToString(sum[:4])
}

// GeminiError carries a short code that is safe to store and show to admins.
type GeminiError struct {
	Code string
	err  error
}

func (e *GeminiError) Error() string { return e.Code + ": " + e.err.Error() }
func (e *GeminiError) Unwrap() error { return e.err }

type Gemini struct {
	apiKey  string
	model   string
	baseURL string
}

func NewGemini(apiKey, model, baseURL string) *Gemini {
	return &Gemini{apiKey: apiKey, model: model, baseURL: baseURL}
}

// Screen reports what the video shows. unrelated is true only when two different questions agree,
// because the API may reject the lift on it.
func (gemini *Gemini) Screen(ctx context.Context, videoURL string) (seen Observation, unrelated bool, err error) {
	// The first 3 minutes keep a long video from using up the free quota.
	processing := map[string]any{"type": "static", "end_offset": "180s", "fps": 2}
	if err := gemini.ask(ctx, observePrompt, observeSchema, videoURL, processing, &seen); err != nil {
		return Observation{}, false, err
	}
	if err := seen.validate(); err != nil {
		return Observation{}, false, &GeminiError{Code: "gemini_bad_response", err: err}
	}
	if seen.Content != "unrelated" || seen.LiftVisible {
		return seen, false, nil
	}

	// The whole video this time: the lift may come after the first 3 minutes.
	var confirm struct {
		Shows           string `json:"shows"`
		TrainingVisible string `json:"trainingVisible"`
	}
	if err := gemini.ask(ctx, confirmPrompt, confirmSchema, videoURL, map[string]any{"type": "static", "fps": 0.5}, &confirm); err != nil {
		slog.Warn("unrelated video not confirmed, leaving it to an admin", "error", err)
		return seen, false, nil
	}
	slog.Info("unrelated check", "shows", confirm.Shows, "training_visible", confirm.TrainingVisible)
	return seen, confirm.TrainingVisible == "no", nil
}

// validate checks the values again: the schema guides the model but is not a guarantee.
func (seen *Observation) validate() error {
	if !slices.Contains([]string{"training", "unrelated", "unclear"}, seen.Content) ||
		!slices.Contains([]string{"squat", "bench_press", "deadlift", "other", "unclear"}, seen.Exercise) ||
		!slices.Contains([]string{"yes", "no", "unclear"}, seen.SpotterTouch) {
		return errors.New("value outside the schema")
	}
	if seen.Reps != nil && *seen.Reps < 0 || seen.WeightKg != nil && *seen.WeightKg <= 0 {
		return errors.New("impossible reps or weight")
	}
	if summary := []rune(seen.Summary); len(summary) > 300 {
		seen.Summary = string(summary[:300])
	}
	return nil
}

// ask sends one question about one video and decodes the JSON answer into answer.
func (gemini *Gemini) ask(ctx context.Context, prompt, schema, videoURL string, processing map[string]any, answer any) error {
	body, err := json.Marshal(map[string]any{
		"model": gemini.model,
		"store": false, // otherwise Google keeps the request for a day on the free tier
		"input": []map[string]any{
			{"type": "text", "text": prompt},
			{"type": "video", "uri": videoURL, "processing": processing},
		},
		"response_format": map[string]any{
			"type": "text", "mime_type": "application/json", "schema": json.RawMessage(schema),
		},
	})
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, geminiTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, gemini.baseURL+"/v1beta/interactions", bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("x-goog-api-key", gemini.apiKey)
	request.Header.Set("Api-Revision", "2026-05-20")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return requestError(err)
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return requestError(err)
	}
	if response.StatusCode != http.StatusOK {
		// shortcut: a private video is retried until the attempts run out, answer 422 once its real error is known.
		return &GeminiError{
			Code: fmt.Sprintf("gemini_%d", response.StatusCode),
			err:  errors.New(strings.ToValidUTF8(string(responseBody[:min(len(responseBody), 500)]), "")),
		}
	}

	var interaction struct {
		Status string `json:"status"`
		Steps  []struct {
			Type    string `json:"type"`
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"steps"`
	}
	if err := json.Unmarshal(responseBody, &interaction); err != nil {
		return &GeminiError{Code: "gemini_bad_response", err: err}
	}
	var text strings.Builder
	for _, step := range interaction.Steps {
		if step.Type == "model_output" {
			for _, content := range step.Content {
				text.WriteString(content.Text)
			}
		}
	}
	if interaction.Status != "completed" {
		return &GeminiError{Code: "gemini_bad_response", err: fmt.Errorf("status %q", interaction.Status)}
	}
	if err := json.Unmarshal([]byte(text.String()), answer); err != nil {
		return &GeminiError{Code: "gemini_bad_response", err: err}
	}
	return nil
}

func requestError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return &GeminiError{Code: "gemini_timeout", err: err}
	}
	return &GeminiError{Code: "gemini_unreachable", err: err}
}
