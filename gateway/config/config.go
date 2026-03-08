package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	// Server
	Port string

	// Database
	DatabaseDSN string

	// Redis
	RedisURL string

	// JWT
	JWTSecret           string
	JWTAccessExpiryMin  int
	JWTRefreshExpiryDay int

	// AES-256 master key (32 bytes, hex-encoded 64 chars)
	EncryptionKey string

	// SMTP
	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	SMTPFrom     string

	// Alert channels
	WebhookURL string

	// Migrations source URL (golang-migrate format, e.g. file:///database/migrations)
	MigrationsPath string

	// Provider upstream URLs
	Providers map[string]string

	// Rate limits (defaults, per-key overrides stored in DB)
	DefaultRPM       int64
	DefaultRPH       int64
	DefaultDailyCost float64
}

// Load reads config from environment variables, returning an error if required vars are missing.
func Load() (*Config, error) {
	c := &Config{
		Port:                getEnv("PORT", "8080"),
		DatabaseDSN:         mustEnv("DATABASE_DSN"),
		RedisURL:            getEnv("REDIS_URL", "redis://localhost:6379/0"),
		JWTSecret:           mustEnv("JWT_SECRET"),
		JWTAccessExpiryMin:  getEnvInt("JWT_ACCESS_EXPIRY_MIN", 15),
		JWTRefreshExpiryDay: getEnvInt("JWT_REFRESH_EXPIRY_DAY", 7),
		EncryptionKey:       mustEnv("ENCRYPTION_KEY"),
		SMTPHost:            getEnv("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort:            getEnvInt("SMTP_PORT", 587),
		SMTPUsername:        getEnv("SMTP_USERNAME", ""),
		SMTPPassword:        getEnv("SMTP_PASSWORD", ""),
		SMTPFrom:            getEnv("SMTP_FROM", ""),
		WebhookURL:          getEnv("WEBHOOK_URL", ""),
		DefaultRPM:          int64(getEnvInt("DEFAULT_RPM", 60)),
		DefaultRPH:          int64(getEnvInt("DEFAULT_RPH", 1000)),
		DefaultDailyCost:    getEnvFloat("DEFAULT_DAILY_COST_LIMIT", 10.0),
		MigrationsPath:      getEnv("MIGRATIONS_PATH", "file:///database/migrations"),
		Providers:           loadProviders(),
	}

	if len(c.EncryptionKey) != 64 {
		return nil, fmt.Errorf("ENCRYPTION_KEY must be exactly 64 hex characters (32 bytes AES-256), got %d", len(c.EncryptionKey))
	}

	return c, nil
}

// loadProviders reads provider base URLs from environment variables.
func loadProviders() map[string]string {
	return map[string]string{
		"openai":    getEnv("PROVIDER_OPENAI_URL", "https://api.openai.com"),
		"anthropic": getEnv("PROVIDER_ANTHROPIC_URL", "https://api.anthropic.com"),
		"gemini":    getEnv("PROVIDER_GEMINI_URL", "https://generativelanguage.googleapis.com"),
		"generic":   getEnv("PROVIDER_GENERIC_URL", ""),
	}
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic(fmt.Sprintf("required environment variable %q is not set", key))
	}
	return v
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil {
			return n
		}
	}
	return fallback
}

func getEnvFloat(key string, fallback float64) float64 {
	if v := os.Getenv(key); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err == nil {
			return f
		}
	}
	return fallback
}
