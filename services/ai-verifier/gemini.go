package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const geminiTimeout = 75 * time.Second

// GeminiError carries a short code that is safe to store and show to admins.
type GeminiError struct {
	Code string
	err  error
}

func (geminiError *GeminiError) Error() string {
	return geminiError.Code + ": " + geminiError.err.Error()
}
func (geminiError *GeminiError) Unwrap() error { return geminiError.err }

type Gemini struct {
	apiKey  string
	model   string
	baseURL string
}

func NewGemini(apiKey, model, baseURL string) *Gemini {
	return &Gemini{apiKey: apiKey, model: model, baseURL: baseURL}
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
