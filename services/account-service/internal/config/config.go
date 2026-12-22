// Package config loads account-service configuration from environment variables.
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

	HoldDefaultTTLSeconds  int
	HoldSweepInterval      time.Duration
	OptimisticLockRetries  int
}

type ServerConfig struct {
	Port         int
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

type DatabaseConfig struct {
	URL string
}

// Load reads configuration from environment with sensible defaults.
func Load() (*Config, error) {
	cfg := &Config{
		Environment: getEnv("ENVIRONMENT", "development"),
		Version:     getEnv("VERSION", "1.0.0"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),

		Server: ServerConfig{
			Port:         getEnvAsInt("SERVER_PORT", 8090),
			ReadTimeout:  getEnvAsDuration("SERVER_READ_TIMEOUT", 30*time.Second),
			WriteTimeout: getEnvAsDuration("SERVER_WRITE_TIMEOUT", 30*time.Second),
		},

		DB: DatabaseConfig{
			URL: getEnv("DATABASE_URL", ""),
		},

		HoldDefaultTTLSeconds: getEnvAsInt("HOLD_DEFAULT_TTL_SECONDS", 300),
		HoldSweepInterval:     getEnvAsDuration("HOLD_SWEEP_INTERVAL_SECONDS", 30*time.Second),
		OptimisticLockRetries: getEnvAsInt("OPTIMISTIC_LOCK_MAX_RETRIES", 3),
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) Validate() error {
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}
	if c.DB.URL == "" {
		return fmt.Errorf("DATABASE_URL must be set explicitly; see .env.example for the demo workflow")
	}
	if c.HoldDefaultTTLSeconds <= 0 {
		return fmt.Errorf("HOLD_DEFAULT_TTL_SECONDS must be > 0")
	}
	return nil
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
