package config

import (
	"errors"
	"os"
)

type Config struct {
	Port   string
	Token  string
	Gemini GeminiConfig
}

type GeminiConfig struct {
	APIKey  string
	Model   string
	BaseURL string
}

func Load() (Config, error) {
	geminiConfig, err := LoadGemini()
	if err != nil {
		return Config{}, err
	}
	token := os.Getenv("AI_VERIFIER_TOKEN")
	if len(token) < 32 {
		return Config{}, errors.New("AI_VERIFIER_TOKEN must have at least 32 characters")
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "3003"
	}
	return Config{Port: port, Token: token, Gemini: geminiConfig}, nil
}

// LoadGemini is separate because eval needs only Gemini, not the token or port.
func LoadGemini() (GeminiConfig, error) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return GeminiConfig{}, errors.New("GEMINI_API_KEY is required")
	}
	model := os.Getenv("GEMINI_MODEL")
	if model == "" {
		return GeminiConfig{}, errors.New("GEMINI_MODEL is required, e.g. gemini-3.5-flash-lite")
	}
	return GeminiConfig{APIKey: apiKey, Model: model, BaseURL: "https://generativelanguage.googleapis.com"}, nil
}
