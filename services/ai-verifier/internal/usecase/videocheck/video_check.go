package videocheck

import (
	"context"
	"fmt"
	"time"

	"kheun-Lift-backend-go/services/ai-verifier/internal/domain/entity"
	"kheun-Lift-backend-go/services/ai-verifier/internal/domain/errs"
	"kheun-Lift-backend-go/services/ai-verifier/internal/domain/gateway"
)

// questionTimeout is the longest one question to the model may take.
const questionTimeout = 75 * time.Second

// Timeout covers two questions at most. The API must wait longer than this.
const Timeout = 2 * questionTimeout

type Usecase struct {
	videoAnalyzer gateway.VideoAnalyzer
}

func New(videoAnalyzer gateway.VideoAnalyzer) *Usecase {
	return &Usecase{videoAnalyzer: videoAnalyzer}
}

// CheckVideo reports what the video shows. unrelated is true only when two different questions agree,
// because the API may reject the lift on it.
func (usecase *Usecase) CheckVideo(ctx context.Context, videoURL string) (observation entity.Observation, unrelated bool, err error) {
	observeCtx, cancelObserve := context.WithTimeout(ctx, questionTimeout)
	defer cancelObserve()
	observation, err = usecase.videoAnalyzer.Observe(observeCtx, videoURL)
	if err != nil {
		return entity.Observation{}, false, err
	}
	if !observation.LooksUnrelated() {
		return observation, false, nil
	}
	confirmCtx, cancelConfirm := context.WithTimeout(ctx, questionTimeout)
	defer cancelConfirm()
	unrelated, err = usecase.videoAnalyzer.ConfirmUnrelated(confirmCtx, videoURL)
	if err != nil {
		return observation, false, fmt.Errorf("%w: %w", errs.ErrNotConfirmed, err)
	}
	return observation, unrelated, nil
}
