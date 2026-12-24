package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"time"
)

type CheckRequest struct {
	VideoURL string `json:"videoUrl"`
	Claim
}

type CheckResult struct {
	Flags         []string    `json:"flags"`
	Observation   Observation `json:"observation"`
	Model         string      `json:"model"`
	PromptVersion string      `json:"promptVersion"`
}

func checkHandler(gemini *Gemini) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input CheckRequest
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

		ctx, cancel := context.WithTimeout(r.Context(), checkTimeout)
		defer cancel()
		start := time.Now()
		log := slog.With("request_id", r.Header.Get("X-Request-ID"))
		observation, unrelated, err := gemini.CheckVideo(ctx, videoURL)
		if errors.Is(err, errNotConfirmed) {
			// No return: the observation is still good, so answer 200 without unrelated_video.
			log.Warn("unrelated video not confirmed, leaving it to an admin", "error", err)
		} else if err != nil {
			code := "internal"
			if geminiErr, ok := errors.AsType[*GeminiError](err); ok {
				code = geminiErr.Code
			}
			log.Error("video check", "code", code, "error", err, "ms", time.Since(start).Milliseconds())
			writeError(w, http.StatusServiceUnavailable, code)
			return
		}
		result := CheckResult{
			Flags:         Flags(input.Claim, observation, unrelated),
			Observation:   observation,
			Model:         gemini.model,
			PromptVersion: promptVersion,
		}
		log.Info("video check", "flags", result.Flags, "ms", time.Since(start).Milliseconds())
		writeJSON(w, http.StatusOK, result)
	}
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
