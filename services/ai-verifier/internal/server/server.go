package server

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"kheun-Lift-backend-go/services/ai-verifier/internal/api/http/middleware"
	"kheun-Lift-backend-go/services/ai-verifier/internal/api/http/route"
	"kheun-Lift-backend-go/services/ai-verifier/internal/config"
	"kheun-Lift-backend-go/services/ai-verifier/internal/infra/gemini"
	videocheckusecase "kheun-Lift-backend-go/services/ai-verifier/internal/usecase/videocheck"

	"github.com/gin-gonic/gin"
)

// Run starts the HTTP server and blocks until it stops or a shutdown signal arrives.
func Run(appConfig config.Config) error {
	server := &http.Server{
		Addr:              ":" + appConfig.Port,
		Handler:           newRouter(appConfig),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      videocheckusecase.Timeout + 5*time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Server running on http://localhost:%s, model %s, prompt %s", appConfig.Port, appConfig.Gemini.Model, gemini.PromptVersion)

	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serveErr := make(chan error, 1)
	go func() { serveErr <- server.ListenAndServe() }()

	select {
	case err := <-serveErr:
		return err
	case <-sigCtx.Done():
	}

	stop() // restore default signal handling so a second Ctrl+C force-quits
	log.Println("Shutting down")
	// A cut-off video check is safe: the API's queue tries it again.
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	return server.Shutdown(shutdownCtx)
}

// newRouter is separate from Run so server_test.go can call it.
func newRouter(appConfig config.Config) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery(), middleware.RequestLog())
	router.HandleMethodNotAllowed = true
	router.RedirectTrailingSlash = false
	route.Setup(router, appConfig.Token, newDependency(appConfig))
	return router
}
