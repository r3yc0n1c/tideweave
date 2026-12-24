package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Env                string
	Port               string
	DatabaseURL        string
	GoogleClientID     string
	GoogleClientSecret string
	PublicBaseURL      string
	FrontendOrigin     string
	JWTSecret          string
	MeteredAPIKey      string
}

func Load() (Config, error) {
	cfg := Config{
		Env:                envOr("APP_ENV", "development"),
		Port:               envOr("PORT", "51337"),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		GoogleClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		PublicBaseURL:      os.Getenv("PUBLIC_BASE_URL"),
		FrontendOrigin:     os.Getenv("FRONTEND_ORIGIN"),
		JWTSecret:          os.Getenv("JWT_SECRET"),
		MeteredAPIKey:      os.Getenv("METERED_API_KEY"),
	}

	if strings.EqualFold(cfg.Env, "production") {
		required := []struct{ name, value string }{
			{"DATABASE_URL", cfg.DatabaseURL},
			{"GOOGLE_CLIENT_ID", cfg.GoogleClientID},
			{"GOOGLE_CLIENT_SECRET", cfg.GoogleClientSecret},
			{"PUBLIC_BASE_URL", cfg.PublicBaseURL},
			{"FRONTEND_ORIGIN", cfg.FrontendOrigin},
			{"JWT_SECRET", cfg.JWTSecret},
		}
		var missing []string
		for _, r := range required {
			if r.value == "" {
				missing = append(missing, r.name)
			}
		}
		if len(missing) > 0 {
			return Config{}, fmt.Errorf("missing required env vars: %s", strings.Join(missing, ", "))
		}
		if len(cfg.JWTSecret) < 32 {
			return Config{}, fmt.Errorf("JWT_SECRET must be at least 32 characters")
		}
	}

	if cfg.FrontendOrigin == "" {
		cfg.FrontendOrigin = "http://localhost:31337"
	}

	return cfg, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
