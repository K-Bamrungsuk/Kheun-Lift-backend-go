package middleware

import (
	"crypto/subtle"
	"log/slog"
	"net/http"

	"kheun-Lift-backend-go/services/ai-verifier/internal/api/http/response"
)

func RequireToken(token string, next http.Handler) http.Handler {
	want := []byte("Bearer " + token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), want) != 1 {
			slog.Warn("wrong or missing token", "request_id", r.Header.Get("X-Request-ID"))
			response.Error(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next.ServeHTTP(w, r)
	})
}
