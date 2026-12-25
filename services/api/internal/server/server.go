package server

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"
	"kheun-Lift-backend-go/services/api/internal/api/http/route"
	"kheun-Lift-backend-go/services/api/internal/config"
	"kheun-Lift-backend-go/services/api/internal/infra/db"

	"github.com/gin-gonic/gin"
)

// Run starts the HTTP server and blocks until it stops or a shutdown signal arrives.
func Run(appConfig config.Config) error {
	pool, err := db.NewPool(context.Background(), appConfig.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	router := gin.New()
	router.Use(gin.Recovery(), middleware.RequestLog())
	router.HandleMethodNotAllowed = true
	router.RedirectTrailingSlash = false
	if err := router.SetTrustedProxies(nil); err != nil {
		return err
	}
	// Railway's edge sets X-Real-IP; empty locally, so ClientIP stays the socket address.
	router.TrustedPlatform = appConfig.TrustedPlatformHeader

	appDependency := newDependency(appConfig, pool)
	route.Setup(router, appConfig.AppOrigin, appDependency.sessionFinder, appDependency.handlers)

	server := &http.Server{
		Addr:              ":" + appConfig.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Server running on http://localhost:%s", appConfig.Port)

	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if appDependency.liftVideoCheckWorker != nil {
		stopWorker := appDependency.liftVideoCheckWorker.Start(sigCtx)
		defer stopWorker() // runs before pool.Close above
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- server.ListenAndServe() }()

	select {
	case err := <-serveErr:
		return err
	case <-sigCtx.Done():
	}

	stop() // restore default signal handling so a second Ctrl+C force-quits
	log.Println("Shutting down")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	return server.Shutdown(shutdownCtx)
}
