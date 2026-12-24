package server

import (
	"net/http"

	videocheckhandler "kheun-Lift-ai-verifier/internal/api/http/handler/videocheck"
	"kheun-Lift-ai-verifier/internal/api/http/route"
	"kheun-Lift-ai-verifier/internal/config"
	"kheun-Lift-ai-verifier/internal/infra/gemini"
	videocheckusecase "kheun-Lift-ai-verifier/internal/usecase/videocheck"
)

func newRouter(appConfig config.Config) http.Handler {
	videoAnalyzer := gemini.NewVideoAnalyzer(appConfig.Gemini.APIKey, appConfig.Gemini.Model, appConfig.Gemini.BaseURL)
	videoCheckUsecase := videocheckusecase.New(videoAnalyzer)
	videoCheckHandler := videocheckhandler.New(videoCheckUsecase, appConfig.Gemini.Model, gemini.PromptVersion)
	return route.New(appConfig.Token, videoCheckHandler)
}
