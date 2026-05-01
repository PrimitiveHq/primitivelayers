package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds all application configuration.
type Config struct {
	Port        int    `json:"port"`
	Host        string `json:"host"`
	DatabaseURL string `json:"database_url"`
	LogLevel    string `json:"log_level"`
	Environment string `json:"environment"`
}

// Load reads configuration from environment variables with sensible defaults.
func Load() *Config {
	return &Config{
		Port:        envInt("PL_PORT", 8080),
		Host:        envStr("PL_HOST", "0.0.0.0"),
		DatabaseURL: envStr("PL_DATABASE_URL", "postgres://postgres:postgres@localhost:5432/primitivelayers?sslmode=disable"),
		LogLevel:    envStr("PL_LOG_LEVEL", "info"),
		Environment: envStr("PL_ENV", "development"),
	}
}

// Addr returns the listen address string.
func (c *Config) Addr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

func envStr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
