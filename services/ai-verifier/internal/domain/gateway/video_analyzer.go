package gateway

import (
	"context"

	"kheun-Lift-backend-go/services/ai-verifier/internal/domain/entity"
)

type VideoAnalyzer interface {
	Observe(ctx context.Context, videoURL string) (entity.Observation, error)
	// ConfirmUnrelated asks a second, different question and is true only when the model is certain.
	ConfirmUnrelated(ctx context.Context, videoURL string) (bool, error)
}
