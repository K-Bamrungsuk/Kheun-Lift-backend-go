package videocheck

import (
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
