package videocheck

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"kheun-Lift-backend-go/services/ai-verifier/internal/api/http/response"
	"kheun-Lift-backend-go/services/ai-verifier/internal/domain/entity"
	"kheun-Lift-backend-go/services/ai-verifier/internal/domain/errs"
	videocheckusecase "kheun-Lift-backend-go/services/ai-verifier/internal/usecase/videocheck"
)

type Handler struct {
	videoCheckUsecase *videocheckusecase.Usecase
	model             string
	promptVersion     string
}

func New(videoCheckUsecase *videocheckusecase.Usecase, model, promptVersion string) *Handler {
	return &Handler{videoCheckUsecase: videoCheckUsecase, model: model, promptVersion: promptVersion}
}

func (handler *Handler) Check(w http.ResponseWriter, r *http.Request) {
	var input CheckRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_request")
		return
	}
	claim := entity.Claim{Exercise: input.Exercise, WeightKg: input.WeightKg, Reps: input.Reps}
	if !claim.Valid() {
		response.Error(w, http.StatusBadRequest, "invalid_request")
		return
	}
	videoURL, ok := entity.YouTubeURL(input.VideoURL)
	if !ok {
		response.Error(w, http.StatusUnprocessableEntity, "unsupported_video")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), videocheckusecase.Timeout)
	defer cancel()
	start := time.Now()
	log := slog.With("request_id", r.Header.Get("X-Request-ID"))
	observation, unrelated, err := handler.videoCheckUsecase.CheckVideo(ctx, videoURL)
	if errors.Is(err, errs.ErrNotConfirmed) {
		// No return: the observation is still good, so answer 200 without unrelated_video.
		log.Warn("unrelated video not confirmed, leaving it to an admin", "error", err)
	} else if err != nil {
		code := "internal"
		if analyzerError, ok := errors.AsType[*errs.VideoAnalyzerError](err); ok {
			code = analyzerError.Code
		}
		log.Error("video check", "code", code, "error", err, "ms", time.Since(start).Milliseconds())
		response.Error(w, http.StatusServiceUnavailable, code)
		return
	}
	flags := videocheckusecase.Flags(claim, observation, unrelated)
	log.Info("video check", "flags", flags, "ms", time.Since(start).Milliseconds())
	response.JSON(w, http.StatusOK, CheckResponse{
		Flags:         flags,
		Observation:   ObservationResponse(observation),
		Model:         handler.model,
		PromptVersion: handler.promptVersion,
	})
}
