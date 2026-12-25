package route

import (
	"net/http"

	videocheckhandler "kheun-Lift-backend-go/services/ai-verifier/internal/api/http/handler/videocheck"
	"kheun-Lift-backend-go/services/ai-verifier/internal/api/http/middleware"
	"kheun-Lift-backend-go/services/ai-verifier/internal/api/http/response"
)

func New(token string, videoCheckHandler *videocheckhandler.Handler) http.Handler {
	router := http.NewServeMux()
	router.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	router.Handle("POST /check", middleware.RequireToken(token, http.HandlerFunc(videoCheckHandler.Check)))
	return router
}
