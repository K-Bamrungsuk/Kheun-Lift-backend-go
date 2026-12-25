// Command eval measures how often the model is right, using the labelled videos in eval/clips.csv.
//
// clips.csv is the answer key: one YouTube video per row and what a person saw in it. The app never reads it.
// Only video_url, content (training or unrelated) and split (tune or test) are required:
//
//	https://www.youtube.com/watch?v=abcdefghijk,training,,,,,,test
//
// To test: add rows, then run "make eval-ai-verifier SPLIT=test" at the repo root. It calls Gemini.
// If unrelated_video shows any false alarm, set AI_AUTO_REJECT=false.
package main

import (
	"context"
	"log"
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
		log.Fatal(err)
	}
}
