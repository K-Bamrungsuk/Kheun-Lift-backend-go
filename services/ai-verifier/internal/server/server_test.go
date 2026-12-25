package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"kheun-Lift-backend-go/services/ai-verifier/internal/api/http/response"
	"kheun-Lift-backend-go/services/ai-verifier/internal/config"
)

const testToken = "test-token-with-at-least-32-characters"

const (
	catVideo  = `{"summary":"แมว","content":"unrelated","liftVisible":false,"exercise":"other","reps":null,"weightKg":null,"spotterTouch":"no"}`
	liftVideo = `{"summary":"squat","content":"training","liftVisible":true,"exercise":"squat","reps":3,"weightKg":null,"spotterTouch":"no"}`
)

// fakeGemini answers each call with the next text; an empty text is a 429.
func fakeGemini(t *testing.T, answers ...string) (geminiConfig config.GeminiConfig, requests *[]string) {
	requests = &[]string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*requests = append(*requests, string(body))
		if len(*requests) > len(answers) || answers[len(*requests)-1] == "" {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		response.JSON(w, http.StatusOK, map[string]any{"status": "completed", "steps": []any{
			map[string]any{"type": "thought", "content": []any{map[string]any{"type": "text", "text": "not JSON"}}},
			map[string]any{"type": "model_output", "content": []any{map[string]any{"type": "text", "text": answers[len(*requests)-1]}}},
		}})
	}))
	t.Cleanup(server.Close)
	return config.GeminiConfig{APIKey: "key", Model: "model", BaseURL: server.URL}, requests
}

func TestCheckVideo(t *testing.T) {
	const video = "https://youtu.be/abcdefghijk?si=user-text"
	tests := []struct {
		name       string
		token      string
		video      string
		answers    []string
		wantStatus int
		wantCode   string
		wantFlags  []string
		wantCalls  int
	}{
		{name: "wrong token", token: "wrong", video: video, wantStatus: 401, wantCode: "unauthorized"},
		{name: "not YouTube", token: testToken, video: "https://evil.test/youtube.com/watch?v=abcdefghijk", wantStatus: 422, wantCode: "unsupported_video"},
		{name: "matching lift", token: testToken, video: video, answers: []string{liftVideo}, wantStatus: 200, wantFlags: []string{}, wantCalls: 1},
		{name: "unrelated twice", token: testToken, video: video, answers: []string{catVideo, `{"shows":"แมว","trainingVisible":"no"}`}, wantStatus: 200, wantFlags: []string{"unrelated_video"}, wantCalls: 2},
		{name: "second look finds a lift", token: testToken, video: video, answers: []string{catVideo, `{"shows":"คนยก","trainingVisible":"yes"}`}, wantStatus: 200, wantFlags: []string{"video_unclear"}, wantCalls: 2},
		{name: "second look is unsure", token: testToken, video: video, answers: []string{catVideo, `{"shows":"","trainingVisible":"unclear"}`}, wantStatus: 200, wantFlags: []string{"video_unclear"}, wantCalls: 2},
		{name: "second look fails", token: testToken, video: video, answers: []string{catVideo, ""}, wantStatus: 200, wantFlags: []string{"video_unclear"}, wantCalls: 2},
		{name: "quota used up", token: testToken, video: video, answers: []string{""}, wantStatus: 503, wantCode: "gemini_429", wantCalls: 1},
		{name: "answer outside the schema", token: testToken, video: video, answers: []string{`{}`}, wantStatus: 503, wantCode: "gemini_bad_response", wantCalls: 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			geminiConfig, requests := fakeGemini(t, test.answers...)
			body, _ := json.Marshal(map[string]any{"videoUrl": test.video, "exercise": "squat", "weightKg": 187.5, "reps": 3})
			request := httptest.NewRequest(http.MethodPost, "/check", strings.NewReader(string(body)))
			request.Header.Set("Authorization", "Bearer "+test.token)
			recorder := httptest.NewRecorder()
			newRouter(config.Config{Token: testToken, Gemini: geminiConfig}).ServeHTTP(recorder, request)

			var got struct {
				Code  string   `json:"code"`
				Flags []string `json:"flags"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if recorder.Code != test.wantStatus || got.Code != test.wantCode || !slices.Equal(got.Flags, test.wantFlags) {
				t.Errorf("got %d %q %v, want %d %q %v", recorder.Code, got.Code, got.Flags, test.wantStatus, test.wantCode, test.wantFlags)
			}
			if len(*requests) != test.wantCalls {
				t.Errorf("Gemini called %d times, want %d", len(*requests), test.wantCalls)
			}
			for _, sent := range *requests {
				if strings.Contains(sent, "187.5") || strings.Contains(sent, "user-text") || !strings.Contains(sent, `"store":false`) {
					t.Errorf("request leaks the claim or link text, or allows storage: %s", sent)
				}
			}
		})
	}
}
