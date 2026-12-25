package gemini

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"log/slog"
	"slices"

	"kheun-Lift-backend-go/services/ai-verifier/internal/domain/entity"
	"kheun-Lift-backend-go/services/ai-verifier/internal/domain/errs"
	"kheun-Lift-backend-go/services/ai-verifier/internal/domain/gateway"
)

var (
	//go:embed prompts/observe.txt
	observePrompt string
	//go:embed prompts/observe.schema.json
	observeSchema string
	//go:embed prompts/confirm.txt
	confirmPrompt string
	//go:embed prompts/confirm.schema.json
	confirmSchema string

	// PromptVersion changes by itself whenever a prompt or schema does.
	PromptVersion = hashPrompts()
)

func hashPrompts() string {
	sum := sha256.Sum256([]byte(observePrompt + observeSchema + confirmPrompt + confirmSchema))
	return hex.EncodeToString(sum[:4])
}

type VideoAnalyzer struct {
	apiKey  string
	model   string
	baseURL string
}

var _ gateway.VideoAnalyzer = (*VideoAnalyzer)(nil)

func NewVideoAnalyzer(apiKey, model, baseURL string) *VideoAnalyzer {
	return &VideoAnalyzer{apiKey: apiKey, model: model, baseURL: baseURL}
}

func (analyzer *VideoAnalyzer) Observe(ctx context.Context, videoURL string) (entity.Observation, error) {
	// The first 3 minutes keep a long video from using up the free quota.
	processing := map[string]any{"type": "static", "end_offset": "180s", "fps": 2}
	var answer struct {
		Summary      string   `json:"summary"`
		Content      string   `json:"content"`
		LiftVisible  bool     `json:"liftVisible"`
		Exercise     string   `json:"exercise"`
		Reps         *int     `json:"reps"`
		WeightKg     *float64 `json:"weightKg"`
		SpotterTouch string   `json:"spotterTouch"`
	}
	if err := analyzer.ask(ctx, observePrompt, observeSchema, videoURL, processing, &answer); err != nil {
		return entity.Observation{}, err
	}
	observation := entity.Observation(answer)
	if err := observation.Validate(); err != nil {
		return entity.Observation{}, &errs.VideoAnalyzerError{Code: "gemini_bad_response", Err: err}
	}
	return observation, nil
}

func (analyzer *VideoAnalyzer) ConfirmUnrelated(ctx context.Context, videoURL string) (bool, error) {
	// The whole video this time: the lift may come after the first 3 minutes.
	processing := map[string]any{"type": "static", "fps": 0.5}
	var answer struct {
		Shows           string `json:"shows"`
		TrainingVisible string `json:"trainingVisible"`
	}
	if err := analyzer.ask(ctx, confirmPrompt, confirmSchema, videoURL, processing, &answer); err != nil {
		return false, err
	}
	if !slices.Contains([]string{"yes", "no", "unclear"}, answer.TrainingVisible) {
		return false, &errs.VideoAnalyzerError{Code: "gemini_bad_response", Err: errors.New("value outside the schema")}
	}
	slog.Info("unrelated check", "shows", answer.Shows, "training_visible", answer.TrainingVisible)
	return answer.TrainingVisible == "no", nil
}
