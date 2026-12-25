package route

import (
	"kheun-Lift-backend-go/services/ai-verifier/internal/api/http/handler/healthcheck"
	videocheckhandler "kheun-Lift-backend-go/services/ai-verifier/internal/api/http/handler/videocheck"
	appmiddleware "kheun-Lift-backend-go/services/ai-verifier/internal/api/http/middleware"

	"github.com/gin-gonic/gin"
)

// Handlers holds every handler, built in server/dependency.go.
type Handlers struct {
	VideoCheck *videocheckhandler.Handler
}

func Setup(router *gin.Engine, token string, handlers Handlers) {
	router.GET("/health", healthcheck.Handle)

	// Routes requiring the token shared with the API
	protected := router.Group("")
	protected.Use(appmiddleware.RequireToken(token))

	protected.POST("/check", handlers.VideoCheck.Check)
}
