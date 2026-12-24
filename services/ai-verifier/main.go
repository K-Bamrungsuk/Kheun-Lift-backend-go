// Command ai-verifier checks lift videos for the Go API. It has no database and no public domain.
package main

import (
	"context"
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

func serve(ctx context.Context) error {
	gemini, err := geminiFromEnv()
	if err != nil {
		return err
	}
	token, port, err := serverFromEnv()
	if err != nil {
		return err
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           newHandler(token, gemini),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      checkTimeout + 5*time.Second,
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
	// A cut-off video check is safe: the API's queue tries it again.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}
