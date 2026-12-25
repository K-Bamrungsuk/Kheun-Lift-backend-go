package server

import (
	"net/http"

	videocheckhandler "kheun-Lift-backend-go/services/ai-verifier/internal/api/http/handler/videocheck"
	"kheun-Lift-backend-go/services/ai-verifier/internal/api/http/route"
	"kheun-Lift-backend-go/services/ai-verifier/internal/config"
	"kheun-Lift-backend-go/services/ai-verifier/internal/infra/gemini"
	videocheckusecase "kheun-Lift-backend-go/services/ai-verifier/internal/usecase/videocheck"
)

func newRouter(appConfig config.Config) http.Handler {
	videoAnalyzer := gemini.NewVideoAnalyzer(appConfig.Gemini.APIKey, appConfig.Gemini.Model, appConfig.Gemini.BaseURL)
	videoCheckUsecase := videocheckusecase.New(videoAnalyzer)
	videoCheckHandler := videocheckhandler.New(videoCheckUsecase, appConfig.Gemini.Model, gemini.PromptVersion)
	return route.New(appConfig.Token, videoCheckHandler)
}
