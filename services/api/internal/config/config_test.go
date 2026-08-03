package config

import (
	"testing"
	"time"
)

func TestLoadRequiresDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("APP_ENV", "test")
	t.Setenv("JWT_SECRET", "dev-only-secret-key-at-least-32-chars!!")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error when DATABASE_URL is missing")
	}
}

func TestLoadRequiresJWTSecret(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://kika:kika@localhost:5433/kika?sslmode=disable")
	t.Setenv("APP_ENV", "test")
	t.Setenv("JWT_SECRET", "too-short")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error when JWT_SECRET is too short")
	}
}

func TestLoadSucceedsWithDefaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://kika:kika@localhost:5433/kika?sslmode=disable")
	t.Setenv("APP_ENV", "test")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("SHUTDOWN_TIMEOUT", "10s")
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:3100,http://127.0.0.1:3100")
	t.Setenv("JWT_SECRET", "dev-only-secret-key-at-least-32-chars!!")
	t.Setenv("ACCESS_TOKEN_TTL", "15m")
	t.Setenv("REFRESH_TOKEN_TTL", "720h")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.HTTPAddr != ":9090" {
		t.Fatalf("expected HTTP_ADDR :9090, got %s", cfg.HTTPAddr)
	}
	if cfg.ShutdownTimeout != 10*time.Second {
		t.Fatalf("unexpected shutdown timeout: %s", cfg.ShutdownTimeout)
	}
	if len(cfg.CORSAllowedOrigins) != 2 {
		t.Fatalf("expected 2 CORS origins, got %d", len(cfg.CORSAllowedOrigins))
	}
	if cfg.AccessTokenTTL != 15*time.Minute {
		t.Fatalf("unexpected access ttl: %s", cfg.AccessTokenTTL)
	}
}

func TestLoadPrefersPORTOverHTTPAddr(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://kika:kika@localhost:5433/kika?sslmode=disable")
	t.Setenv("APP_ENV", "test")
	t.Setenv("JWT_SECRET", "dev-only-secret-key-at-least-32-chars!!")
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("PORT", "10000")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.HTTPAddr != ":10000" {
		t.Fatalf("expected PORT to win, got %s", cfg.HTTPAddr)
	}
}
