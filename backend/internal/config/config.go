// Package config loads and validates runtime configuration from the environment.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Thorium234/F-pay/backend/internal/secure"
)

// Config holds validated runtime configuration.
type Config struct {
	AppEnv               string
	HTTPAddr             string
	DatabaseURL          string
	JWTSecret            string
	FieldEncryptionKey   string
	JWTIssuer            string
	JWTAudience          string
	AccessTokenTTL       time.Duration
	RefreshTokenTTL      time.Duration
	SMSProvider          string
	SMSWorkerInterval    time.Duration
	SMSWorkerBatchSize   int
	SMSBackoffBase       time.Duration
	LoginRateLimitPerMin int
}

// Load reads configuration from the environment and fails on missing critical values.
func Load() (Config, error) {
	cfg := Config{
		AppEnv:               envOr("APP_ENV", "development"),
		HTTPAddr:             envOr("HTTP_ADDR", ":8080"),
		DatabaseURL:          strings.TrimSpace(os.Getenv("DATABASE_URL")),
		JWTSecret:            os.Getenv("JWT_SECRET"),
		FieldEncryptionKey:   strings.TrimSpace(os.Getenv("FIELD_ENCRYPTION_KEY")),
		JWTIssuer:            envOr("JWT_ISSUER", "fpay-api"),
		JWTAudience:          envOr("JWT_AUDIENCE", "fpay"),
		SMSProvider:          envOr("SMS_PROVIDER", "log"),
		AccessTokenTTL:       time.Duration(envInt("ACCESS_TOKEN_TTL_SECONDS", 900)) * time.Second,
		RefreshTokenTTL:      time.Duration(envInt("REFRESH_TOKEN_TTL_HOURS", 168)) * time.Hour,
		SMSWorkerInterval:    time.Duration(envInt("SMS_WORKER_INTERVAL_MS", 1000)) * time.Millisecond,
		SMSWorkerBatchSize:   envInt("SMS_WORKER_BATCH_SIZE", 20),
		SMSBackoffBase:       time.Duration(envInt("SMS_BACKOFF_BASE_SECONDS", 30)) * time.Second,
		LoginRateLimitPerMin: envInt("LOGIN_RATE_LIMIT_PER_MIN", 10),
	}

	var errs []string
	if cfg.DatabaseURL == "" {
		errs = append(errs, "DATABASE_URL is required")
	}
	if len(cfg.JWTSecret) < 32 {
		errs = append(errs, "JWT_SECRET is required and must be at least 32 characters")
	}
	if cfg.FieldEncryptionKey != "" {
		if _, err := secure.LoadMasterKey(cfg.FieldEncryptionKey); err != nil {
			errs = append(errs, "FIELD_ENCRYPTION_KEY must be base64-encoded 32 bytes")
		}
	} else if cfg.IsProduction() {
		errs = append(errs, "FIELD_ENCRYPTION_KEY is required in production")
	}
	if cfg.AccessTokenTTL <= 0 {
		errs = append(errs, "ACCESS_TOKEN_TTL_SECONDS must be positive")
	}
	if cfg.RefreshTokenTTL <= 0 {
		errs = append(errs, "REFRESH_TOKEN_TTL_HOURS must be positive")
	}
	if cfg.SMSWorkerInterval <= 0 {
		errs = append(errs, "SMS_WORKER_INTERVAL_MS must be positive")
	}
	if cfg.SMSWorkerBatchSize <= 0 || cfg.SMSWorkerBatchSize > 200 {
		errs = append(errs, "SMS_WORKER_BATCH_SIZE must be between 1 and 200")
	}
	if cfg.SMSProvider != "log" {
		errs = append(errs, fmt.Sprintf("SMS_PROVIDER %q is not supported; the only adapter available is \"log\"", cfg.SMSProvider))
	}
	if cfg.LoginRateLimitPerMin <= 0 {
		errs = append(errs, "LOGIN_RATE_LIMIT_PER_MIN must be positive")
	}
	if len(errs) > 0 {
		return Config{}, errors.New(strings.Join(errs, "; "))
	}
	return cfg, nil
}

// IsProduction reports whether the app runs in production mode.
func (c Config) IsProduction() bool { return c.AppEnv == "production" }

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return v
}
