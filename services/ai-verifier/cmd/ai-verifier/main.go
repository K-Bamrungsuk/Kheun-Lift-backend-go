// Command ai-verifier checks lift videos for the Go API. It has no database and no public domain.
package main

import (
	"log/slog"
	"os"

	"kheun-Lift-backend-go/services/ai-verifier/internal/config"
	"kheun-Lift-backend-go/services/ai-verifier/internal/server"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if err := run(); err != nil {
		slog.Error("ai-verifier stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	appConfig, err := config.Load()
	if err != nil {
		return err
	}
	return server.Run(appConfig)
}
