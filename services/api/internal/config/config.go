package config

import (
	"errors"
	"os"
)

// R2Config holds the Cloudflare R2 settings for profile images.
type R2Config struct {
	AccountID       string
	AccessKeyID     string
	SecretAccessKey string
	Bucket          string
	PublicURL       string
	KeySecret       string // hides user ids in the public image links
}

// AIVerifierConfig holds the lift video check settings. An empty URL turns the check off.
type AIVerifierConfig struct {
	URL        string
	Token      string
	AutoReject bool
}

// Config holds every environment value the API reads.
type Config struct {
	DatabaseURL           string
	Port                  string
	AppOrigin             string
	CookieSecure          bool
	CookieDomain          string
	TrustedPlatformHeader string
	R2                    R2Config
	ResendAPIKey          string
	EmailFrom             string
	AIVerifier            AIVerifierConfig
}

// Load reads the environment once and checks the required values.
func Load() (Config, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}

	appOrigin := os.Getenv("APP_ORIGIN")
	if appOrigin == "" {
		return Config{}, errors.New("APP_ORIGIN is required, e.g. http://localhost:3002")
	}

	aiVerifierURL := os.Getenv("AI_VERIFIER_URL")
	aiVerifierToken := os.Getenv("AI_VERIFIER_TOKEN")
	if aiVerifierURL != "" && len(aiVerifierToken) < 32 {
		return Config{}, errors.New("AI_VERIFIER_TOKEN must have at least 32 characters when AI_VERIFIER_URL is set")
	}

	r2Bucket := os.Getenv("R2_BUCKET")
	profileImageKeySecret := os.Getenv("PROFILE_IMAGE_KEY_SECRET")
	if r2Bucket != "" && len(profileImageKeySecret) < 32 {
		return Config{}, errors.New("PROFILE_IMAGE_KEY_SECRET must have at least 32 characters when R2_BUCKET is set")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "3001"
	}

	return Config{
		DatabaseURL:           databaseURL,
		Port:                  port,
		AppOrigin:             appOrigin,
		CookieSecure:          os.Getenv("COOKIE_SECURE") != "false",
		CookieDomain:          os.Getenv("COOKIE_DOMAIN"),
		TrustedPlatformHeader: os.Getenv("TRUSTED_PLATFORM_HEADER"),
		R2: R2Config{
			AccountID:       os.Getenv("R2_ACCOUNT_ID"),
			AccessKeyID:     os.Getenv("R2_ACCESS_KEY_ID"),
			SecretAccessKey: os.Getenv("R2_SECRET_ACCESS_KEY"),
			Bucket:          r2Bucket,
			PublicURL:       os.Getenv("R2_PUBLIC_URL"),
			KeySecret:       profileImageKeySecret,
		},
		ResendAPIKey: os.Getenv("RESEND_API_KEY"),
		EmailFrom:    os.Getenv("EMAIL_FROM"),
		AIVerifier: AIVerifierConfig{
			URL:        aiVerifierURL,
			Token:      aiVerifierToken,
			AutoReject: os.Getenv("AI_AUTO_REJECT") != "false",
		},
	}, nil
}
