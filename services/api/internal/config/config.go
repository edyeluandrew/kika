package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds validated runtime configuration for the Kika API.
type Config struct {
	AppEnv             string
	HTTPAddr           string
	DatabaseURL        string
	LogLevel           string
	ShutdownTimeout    time.Duration
	DBMaxConns         int32
	DBMinConns         int32
	DBConnMaxLifetime    time.Duration
	DBHealthTimeout    time.Duration
	CORSAllowedOrigins []string

	JWTSecret              string
	AccessTokenTTL         time.Duration
	RefreshTokenTTL        time.Duration
	CookieSecure           bool
	CookieDomain           string
	AuthRateLimitPerMinute int
	AdminEmails            []string

	TMDBAPIKey      string
	YouTubeAPIKey   string
	WatchmodeAPIKey string
}

// Load reads environment variables, optionally from a .env file, and validates them.
func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		AppEnv:                 getString("APP_ENV", "development"),
		HTTPAddr:               getString("HTTP_ADDR", ":8080"),
		DatabaseURL:            strings.TrimSpace(os.Getenv("DATABASE_URL")),
		LogLevel:               strings.ToLower(getString("LOG_LEVEL", "info")),
		ShutdownTimeout:        getDuration("SHUTDOWN_TIMEOUT", 15*time.Second),
		DBMaxConns:             int32(getInt("DB_MAX_CONNS", 10)),
		DBMinConns:             int32(getInt("DB_MIN_CONNS", 1)),
		DBConnMaxLifetime:        getDuration("DB_CONN_MAX_LIFETIME", 30*time.Minute),
		DBHealthTimeout:        getDuration("DB_HEALTH_TIMEOUT", 15*time.Second),
		CORSAllowedOrigins:     splitCSV(getString("CORS_ALLOWED_ORIGINS", "http://localhost:3100")),
		JWTSecret:              strings.TrimSpace(os.Getenv("JWT_SECRET")),
		AccessTokenTTL:         getDuration("ACCESS_TOKEN_TTL", 15*time.Minute),
		RefreshTokenTTL:        getDuration("REFRESH_TOKEN_TTL", 720*time.Hour),
		CookieSecure:           getBool("COOKIE_SECURE", false),
		CookieDomain:           getString("COOKIE_DOMAIN", ""),
		AuthRateLimitPerMinute: getInt("AUTH_RATE_LIMIT_PER_MINUTE", 20),
		AdminEmails:            splitCSV(getString("ADMIN_EMAILS", "")),
		TMDBAPIKey:             strings.TrimSpace(os.Getenv("TMDB_API_KEY")),
		YouTubeAPIKey:          strings.TrimSpace(os.Getenv("YOUTUBE_API_KEY")),
		WatchmodeAPIKey:        strings.TrimSpace(os.Getenv("WATCHMODE_API_KEY")),
	}

	// Render/Heroku inject PORT — prefer it when present.
	if port := strings.TrimSpace(os.Getenv("PORT")); port != "" {
		cfg.HTTPAddr = ":" + port
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) validate() error {
	if c.DatabaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}

	switch c.AppEnv {
	case "development", "test", "staging", "production":
	default:
		return fmt.Errorf("APP_ENV must be one of development, test, staging, production")
	}

	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("LOG_LEVEL must be one of debug, info, warn, error")
	}

	if c.DBMaxConns < 1 {
		return fmt.Errorf("DB_MAX_CONNS must be >= 1")
	}
	if c.DBMinConns < 0 || c.DBMinConns > c.DBMaxConns {
		return fmt.Errorf("DB_MIN_CONNS must be between 0 and DB_MAX_CONNS")
	}
	if c.ShutdownTimeout <= 0 {
		return fmt.Errorf("SHUTDOWN_TIMEOUT must be > 0")
	}
	if len(c.JWTSecret) < 32 {
		return fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}
	if c.AccessTokenTTL <= 0 {
		return fmt.Errorf("ACCESS_TOKEN_TTL must be > 0")
	}
	if c.RefreshTokenTTL <= c.AccessTokenTTL {
		return fmt.Errorf("REFRESH_TOKEN_TTL must be greater than ACCESS_TOKEN_TTL")
	}
	if c.AuthRateLimitPerMinute < 1 {
		return fmt.Errorf("AUTH_RATE_LIMIT_PER_MINUTE must be >= 1")
	}
	if c.AppEnv == "production" && !c.CookieSecure {
		return fmt.Errorf("COOKIE_SECURE must be true in production")
	}

	return nil
}

func getString(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && strings.TrimSpace(value) != "" {
		return strings.TrimSpace(value)
	}
	return fallback
}

func getInt(key string, fallback int) int {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback
	}

	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return fallback
	}
	return value
}

func getBool(key string, fallback bool) bool {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback
	}

	value, err := strconv.ParseBool(strings.TrimSpace(raw))
	if err != nil {
		return fallback
	}
	return value
}

func getDuration(key string, fallback time.Duration) time.Duration {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback
	}

	value, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil {
		return fallback
	}
	return value
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
