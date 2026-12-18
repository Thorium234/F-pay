package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv              string
	HTTPAddr            string
	DatabaseURL         string
	JWTSecret           string
	JWTTTL              time.Duration
	BootstrapAdminEmail string
	BootstrapAdminPass  string
	BootstrapAdminName  string
	CORSAllowedOrigins  []string
	LogLevel            string
}

func Load() (Config, error) {
	_ = godotenv.Load()

	cfg := Config{
		AppEnv:              getEnv("APP_ENV", "development"),
		HTTPAddr:            getEnv("HTTP_ADDR", ":8080"),
		DatabaseURL:         strings.TrimSpace(os.Getenv("DATABASE_URL")),
		JWTSecret:           os.Getenv("JWT_SECRET"),
		BootstrapAdminEmail: getEnv("BOOTSTRAP_ADMIN_EMAIL", "admin@fpay.local"),
		BootstrapAdminPass:  getEnv("BOOTSTRAP_ADMIN_PASSWORD", "ChangeMe123!"),
		BootstrapAdminName:  getEnv("BOOTSTRAP_ADMIN_NAME", "Platform Admin"),
		CORSAllowedOrigins:  splitCSV(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")),
		LogLevel:            getEnv("LOG_LEVEL", "info"),
	}
	ttlMin, err := strconv.Atoi(getEnv("JWT_TTL_MINUTES", "480"))
	if err != nil || ttlMin <= 0 {
		return Config{}, fmt.Errorf("invalid JWT_TTL_MINUTES")
	}
	cfg.JWTTTL = time.Duration(ttlMin) * time.Minute

	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.JWTSecret == "" {
		if cfg.AppEnv == "development" {
			cfg.JWTSecret = "dev-only-insecure-secret-change-me-32bytes-min"
		} else {
			return Config{}, fmt.Errorf("JWT_SECRET is required outside development")
		}
	}
	if len(cfg.JWTSecret) < 32 {
		return Config{}, fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}
	return cfg, nil
}

func getEnv(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func splitCSV(v string) []string {
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
