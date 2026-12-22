// Package config loads payment-gateway configuration from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Environment string
	Version     string
	LogLevel    string

	Server ServerConfig
	DB     DatabaseConfig

	AccountServiceURL  string
	LedgerServiceURL   string
	FeeServiceURL      string
	RailServiceURL   string
	NotificationURL    string

	IdempotencyTTL time.Duration
	RailTimeout    time.Duration
	RailMaxRetries int
	RailPollEvery  time.Duration
}

type ServerConfig struct {
	Port         int
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

type DatabaseConfig struct {
	URL string
}

func Load() (*Config, error) {
	cfg := &Config{
		Environment: getEnv("ENVIRONMENT", "development"),
		Version:     getEnv("VERSION", "1.0.0"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),

		Server: ServerConfig{
			Port:         getEnvAsInt("SERVER_PORT", 8093),
			ReadTimeout:  getEnvAsDuration("SERVER_READ_TIMEOUT", 30*time.Second),
			WriteTimeout: getEnvAsDuration("SERVER_WRITE_TIMEOUT", 30*time.Second),
		},

		DB: DatabaseConfig{
			URL: getEnv("DATABASE_URL", ""),
		},

		AccountServiceURL: getEnv("ACCOUNT_SERVICE_URL", "http://localhost:8090"),
		LedgerServiceURL:  getEnv("LEDGER_SERVICE_URL", "http://localhost:8091"),
		FeeServiceURL:     getEnv("FEE_SERVICE_URL", "http://localhost:8092"),
		RailServiceURL:  getEnv("RAIL_SERVICE_URL", "http://localhost:8080"),
		NotificationURL:   getEnv("NOTIFICATION_SERVICE_URL", "http://localhost:8081"),

		IdempotencyTTL: getEnvAsDuration("IDEMPOTENCY_TTL_SECONDS", 24*time.Hour),
		RailTimeout:    getEnvAsDuration("RAIL_TIMEOUT_MS", 15*time.Second),
		RailMaxRetries: getEnvAsInt("RAIL_MAX_RETRIES", 2),
		RailPollEvery:  getEnvAsDuration("RAIL_POLL_EVERY_MS", 500*time.Millisecond),
	}

	if cfg.Server.Port <= 0 || cfg.Server.Port > 65535 {
		return nil, fmt.Errorf("invalid server port: %d", cfg.Server.Port)
	}
	if cfg.DB.URL == "" {
		return nil, fmt.Errorf("DATABASE_URL must be set explicitly; see .env.example for the demo workflow")
	}
	return cfg, nil
}

func getEnv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func getEnvAsInt(key string, def int) int {
	if v, ok := os.LookupEnv(key); ok {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return def
}

func getEnvAsDuration(key string, def time.Duration) time.Duration {
	if v, ok := os.LookupEnv(key); ok {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}
