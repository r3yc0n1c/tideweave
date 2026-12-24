package config

import "testing"

func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"APP_ENV", "PORT", "DATABASE_URL", "GOOGLE_CLIENT_ID",
		"GOOGLE_CLIENT_SECRET", "PUBLIC_BASE_URL", "FRONTEND_ORIGIN",
		"JWT_SECRET", "METERED_API_KEY",
	} {
		t.Setenv(k, "")
	}
}

func setProdEnv(t *testing.T) {
	t.Helper()
	t.Setenv("APP_ENV", "production")
	t.Setenv("DATABASE_URL", "postgres://u:p@host/db")
	t.Setenv("GOOGLE_CLIENT_ID", "id")
	t.Setenv("GOOGLE_CLIENT_SECRET", "secret")
	t.Setenv("PUBLIC_BASE_URL", "https://api.example.com")
	t.Setenv("FRONTEND_ORIGIN", "https://example.com")
	t.Setenv("JWT_SECRET", "0123456789abcdef0123456789abcdef")
}

func TestLoadDevDefaults(t *testing.T) {
	clearEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Port != "51337" {
		t.Errorf("Port = %q, want 51337", cfg.Port)
	}
	if cfg.FrontendOrigin != "http://localhost:31337" {
		t.Errorf("FrontendOrigin = %q, want http://localhost:31337", cfg.FrontendOrigin)
	}
}

func TestLoadProdValid(t *testing.T) {
	clearEnv(t)
	setProdEnv(t)

	if _, err := Load(); err != nil {
		t.Fatalf("Load() error = %v", err)
	}
}

func TestLoadProdRequiresEnv(t *testing.T) {
	for _, key := range []string{
		"DATABASE_URL", "GOOGLE_CLIENT_ID", "GOOGLE_CLIENT_SECRET",
		"PUBLIC_BASE_URL", "FRONTEND_ORIGIN", "JWT_SECRET",
	} {
		t.Run(key, func(t *testing.T) {
			clearEnv(t)
			setProdEnv(t)
			t.Setenv(key, "")

			if _, err := Load(); err == nil {
				t.Fatalf("Load() with missing %s: want error, got nil", key)
			}
		})
	}
}

func TestLoadProdRejectsShortJWTSecret(t *testing.T) {
	clearEnv(t)
	setProdEnv(t)
	t.Setenv("JWT_SECRET", "too-short")

	if _, err := Load(); err == nil {
		t.Fatal("Load() with short JWT_SECRET: want error, got nil")
	}
}
