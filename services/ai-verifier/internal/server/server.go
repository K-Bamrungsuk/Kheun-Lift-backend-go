package server

import (
	"context"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"kheun-Lift-backend-go/services/ai-verifier/internal/config"
	"kheun-Lift-backend-go/services/ai-verifier/internal/infra/gemini"
	videocheckusecase "kheun-Lift-backend-go/services/ai-verifier/internal/usecase/videocheck"
)

// Run starts the HTTP server and blocks until it stops or a shutdown signal arrives.
func Run(appConfig config.Config) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	server := &http.Server{
		Addr:              ":" + appConfig.Port,
		Handler:           newRouter(appConfig),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      videocheckusecase.Timeout + 5*time.Second,
		IdleTimeout:       60 * time.Second,
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- server.ListenAndServe() }()
	slog.Info("ai-verifier running", "port", appConfig.Port, "model", appConfig.Gemini.Model, "prompt_version", gemini.PromptVersion)

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}
	// A cut-off video check is safe: the API's queue tries it again.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}
