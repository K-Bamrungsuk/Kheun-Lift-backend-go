package gateway

import (
	"context"
	"time"

	"kheun-Lift-ai-verifier/internal/domain/entity"
)

// VideoAnalyzerTimeout is the longest one question to the model may take.
const VideoAnalyzerTimeout = 75 * time.Second

type VideoAnalyzer interface {
	Observe(ctx context.Context, videoURL string) (entity.Observation, error)
	// ConfirmUnrelated asks a second, different question and is true only when the model is certain.
	ConfirmUnrelated(ctx context.Context, videoURL string) (bool, error)
}
