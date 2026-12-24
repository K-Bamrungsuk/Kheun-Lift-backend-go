package videocheck

import (
	"context"
	"fmt"

	"kheun-Lift-ai-verifier/internal/domain/entity"
	"kheun-Lift-ai-verifier/internal/domain/errs"
	"kheun-Lift-ai-verifier/internal/domain/gateway"
)

// Timeout covers two questions at most. The API must wait longer than this.
const Timeout = 2 * gateway.VideoAnalyzerTimeout

type Usecase struct {
	videoAnalyzer gateway.VideoAnalyzer
}

func New(videoAnalyzer gateway.VideoAnalyzer) *Usecase {
	return &Usecase{videoAnalyzer: videoAnalyzer}
}

// CheckVideo reports what the video shows. unrelated is true only when two different questions agree,
// because the API may reject the lift on it.
func (usecase *Usecase) CheckVideo(ctx context.Context, videoURL string) (observation entity.Observation, unrelated bool, err error) {
	observation, err = usecase.videoAnalyzer.Observe(ctx, videoURL)
	if err != nil {
		return entity.Observation{}, false, err
	}
	if !observation.LooksUnrelated() {
		return observation, false, nil
	}
	unrelated, err = usecase.videoAnalyzer.ConfirmUnrelated(ctx, videoURL)
	if err != nil {
		return observation, false, fmt.Errorf("%w: %w", errs.ErrNotConfirmed, err)
	}
	return observation, unrelated, nil
}
