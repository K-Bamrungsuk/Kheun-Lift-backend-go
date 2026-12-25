package main

import (
	"log"
	"log/slog"
	"os"

	"kheun-Lift-backend-go/services/api/internal/config"
	"kheun-Lift-backend-go/services/api/internal/server"
)

func main() {
	// Also turns every log.Printf in the app into JSON.
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	appConfig, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if err := server.Run(appConfig); err != nil {
		log.Fatal(err)
	}
}
