package main

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"slices"
)

// Two Gemini calls at most. The API must wait longer than this.
const checkTimeout = 2 * geminiTimeout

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

// errNotConfirmed comes with a usable observation: only the second question failed.
var errNotConfirmed = errors.New("unrelated video not confirmed")

// CheckVideo reports what the video shows. unrelated is true only when two different questions agree,
// because the API may reject the lift on it.
func (gemini *Gemini) CheckVideo(ctx context.Context, videoURL string) (seen Observation, unrelated bool, err error) {
	seen, err = gemini.observe(ctx, videoURL)
	if err != nil {
		return Observation{}, false, err
	}
	if !seen.looksUnrelated() {
		return seen, false, nil
	}
	unrelated, err = gemini.confirmUnrelated(ctx, videoURL)
	if err != nil {
		return seen, false, fmt.Errorf("%w: %w", errNotConfirmed, err)
	}
	return seen, unrelated, nil
}

func (gemini *Gemini) observe(ctx context.Context, videoURL string) (Observation, error) {
	// The first 3 minutes keep a long video from using up the free quota.
	processing := map[string]any{"type": "static", "end_offset": "180s", "fps": 2}
	var seen Observation
	if err := gemini.ask(ctx, observePrompt, observeSchema, videoURL, processing, &seen); err != nil {
		return Observation{}, err
	}
	if err := seen.validate(); err != nil {
		return Observation{}, &GeminiError{Code: "gemini_bad_response", err: err}
	}
	return seen, nil
}

func (seen Observation) looksUnrelated() bool {
	return seen.Content == "unrelated" && !seen.LiftVisible
}

func (gemini *Gemini) confirmUnrelated(ctx context.Context, videoURL string) (bool, error) {
	// The whole video this time: the lift may come after the first 3 minutes.
	processing := map[string]any{"type": "static", "fps": 0.5}
	var confirm struct {
		Shows           string `json:"shows"`
		TrainingVisible string `json:"trainingVisible"`
	}
	if err := gemini.ask(ctx, confirmPrompt, confirmSchema, videoURL, processing, &confirm); err != nil {
		return false, err
	}
	if !slices.Contains([]string{"yes", "no", "unclear"}, confirm.TrainingVisible) {
		return false, &GeminiError{Code: "gemini_bad_response", err: errors.New("value outside the schema")}
	}
	slog.Info("unrelated check", "shows", confirm.Shows, "training_visible", confirm.TrainingVisible)
	return confirm.TrainingVisible == "no", nil
}
