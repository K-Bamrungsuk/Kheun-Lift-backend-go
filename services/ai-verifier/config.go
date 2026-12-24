package main

import (
	"errors"
	"os"
)

// geminiFromEnv is separate because eval needs only Gemini, not the token or port.
func geminiFromEnv() (*Gemini, error) {
	apiKey, model := os.Getenv("GEMINI_API_KEY"), os.Getenv("GEMINI_MODEL")
	if apiKey == "" || model == "" {
		return nil, errors.New("GEMINI_API_KEY and GEMINI_MODEL are required")
	}
	return NewGemini(apiKey, model, "https://generativelanguage.googleapis.com"), nil
}

func serverFromEnv() (token, port string, err error) {
	token = os.Getenv("AI_VERIFIER_TOKEN")
	if len(token) < 32 {
		return "", "", errors.New("AI_VERIFIER_TOKEN must have at least 32 characters")
	}
	port = os.Getenv("PORT")
	if port == "" {
		port = "3003"
	}
	return token, port, nil
}
