package main

import "net/http"

func newHandler(token string, gemini *Gemini) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.Handle("POST /check", requireToken(token, checkHandler(gemini)))
	return mux
}
