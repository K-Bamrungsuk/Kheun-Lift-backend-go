// Command eval measures how often the model is right, using the labelled videos in eval/clips.csv.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := runEval(ctx, os.Args[1:]); err != nil {
		slog.Error("eval stopped", "error", err)
		os.Exit(1)
	}
}
