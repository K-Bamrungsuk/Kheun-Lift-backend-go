package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"kheun-Lift-ai-verifier/internal/domain/errs"
	"kheun-Lift-ai-verifier/internal/domain/gateway"
)

// ask sends one question about one video and decodes the JSON answer into answer.
func (analyzer *VideoAnalyzer) ask(ctx context.Context, prompt, schema, videoURL string, processing map[string]any, answer any) error {
	body, err := json.Marshal(map[string]any{
		"model": analyzer.model,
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

	ctx, cancel := context.WithTimeout(ctx, gateway.VideoAnalyzerTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, analyzer.baseURL+"/v1beta/interactions", bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("x-goog-api-key", analyzer.apiKey)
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
		return &errs.VideoAnalyzerError{
			Code: fmt.Sprintf("gemini_%d", response.StatusCode),
			Err:  errors.New(strings.ToValidUTF8(string(responseBody[:min(len(responseBody), 500)]), "")),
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
		return &errs.VideoAnalyzerError{Code: "gemini_bad_response", Err: err}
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
		return &errs.VideoAnalyzerError{Code: "gemini_bad_response", Err: fmt.Errorf("status %q", interaction.Status)}
	}
	if err := json.Unmarshal([]byte(text.String()), answer); err != nil {
		return &errs.VideoAnalyzerError{Code: "gemini_bad_response", Err: err}
	}
	return nil
}

func requestError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return &errs.VideoAnalyzerError{Code: "gemini_timeout", Err: err}
	}
	return &errs.VideoAnalyzerError{Code: "gemini_unreachable", Err: err}
}
