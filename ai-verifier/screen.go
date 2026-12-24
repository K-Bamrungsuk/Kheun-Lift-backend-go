package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"time"
)

// Two Gemini calls at most. The API must wait longer than this.
const screenTimeout = 2 * geminiTimeout

type ScreenRequest struct {
	VideoURL string `json:"videoUrl"`
	Claim
}

type ScreenResult struct {
	Flags         []string    `json:"flags"`
	Observation   Observation `json:"observation"`
	Model         string      `json:"model"`
	PromptVersion string      `json:"promptVersion"`
}

func newHandler(token string, gemini *Gemini) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.Handle("POST /screen", requireToken(token, screenHandler(gemini)))
	return mux
}

func requireToken(token string, next http.Handler) http.Handler {
	want := []byte("Bearer " + token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), want) != 1 {
			slog.Warn("wrong or missing token", "request_id", r.Header.Get("X-Request-ID"))
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func screenHandler(gemini *Gemini) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input ScreenRequest
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil || !input.valid() {
			writeError(w, http.StatusBadRequest, "invalid_request")
			return
		}
		videoURL, ok := youtubeURL(input.VideoURL)
		if !ok {
			writeError(w, http.StatusUnprocessableEntity, "unsupported_video")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), screenTimeout)
		defer cancel()
		start := time.Now()
		log := slog.With("request_id", r.Header.Get("X-Request-ID"))
		observation, unrelated, err := gemini.Screen(ctx, videoURL)
		if err != nil {
			code := "internal"
			if geminiErr, ok := errors.AsType[*GeminiError](err); ok {
				code = geminiErr.Code
			}
			log.Error("screen", "code", code, "error", err, "ms", time.Since(start).Milliseconds())
			writeError(w, http.StatusServiceUnavailable, code)
			return
		}
		result := ScreenResult{
			Flags:         Flags(input.Claim, observation, unrelated),
			Observation:   observation,
			Model:         gemini.model,
			PromptVersion: promptVersion,
		}
		log.Info("screen", "flags", result.Flags, "ms", time.Since(start).Milliseconds())
		writeJSON(w, http.StatusOK, result)
	}
}

func (claim Claim) valid() bool {
	return slices.Contains([]string{"squat", "bench_press", "deadlift"}, claim.Exercise) &&
		claim.WeightKg > 0 && claim.WeightKg <= 1000 && claim.Reps > 0 && claim.Reps <= 100
}

var youtubePattern = regexp.MustCompile(`^https?://(?:(?:www|m)\.)?(?:youtube\.com/(?:watch\?(?:[^#]*&)?v=|embed/|shorts/|live/)|youtu\.be/)([\w-]{11})(?:[?&#/]|$)`)

// youtubeURL rebuilds the link from the video id, so no other part of the user's text reaches Gemini.
func youtubeURL(raw string) (string, bool) {
	match := youtubePattern.FindStringSubmatch(raw)
	if match == nil {
		return "", false
	}
	return "https://www.youtube.com/watch?v=" + match[1], true
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"code": code})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("write response", "error", err)
	}
}
