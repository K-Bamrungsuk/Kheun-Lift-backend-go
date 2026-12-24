// Command ai-verifier screens lift videos for the Go API. It has no database and no public domain.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var err error
	if len(os.Args) > 1 && os.Args[1] == "eval" {
		err = runEval(ctx, os.Args[2:])
	} else {
		err = serve(ctx)
	}
	if err != nil {
		slog.Error("ai-verifier stopped", "error", err)
		os.Exit(1)
	}
}

func geminiFromEnv() (*Gemini, error) {
	apiKey, model := os.Getenv("GEMINI_API_KEY"), os.Getenv("GEMINI_MODEL")
	if apiKey == "" || model == "" {
		return nil, errors.New("GEMINI_API_KEY and GEMINI_MODEL are required")
	}
	return NewGemini(apiKey, model, "https://generativelanguage.googleapis.com"), nil
}

func serve(ctx context.Context) error {
	gemini, err := geminiFromEnv()
	if err != nil {
		return err
	}
	token := os.Getenv("AI_VERIFIER_TOKEN")
	if len(token) < 32 {
		return errors.New("AI_VERIFIER_TOKEN must have at least 32 characters")
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "3003"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           newHandler(token, gemini),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      screenTimeout + 5*time.Second,
		IdleTimeout:       60 * time.Second,
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- server.ListenAndServe() }()
	slog.Info("ai-verifier running", "port", port, "model", gemini.model, "prompt_version", promptVersion)

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}
	// A cut-off screening is safe: the API's queue tries it again.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}
