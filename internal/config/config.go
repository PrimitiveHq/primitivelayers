// Package config provides environment-based configuration loading and validation
// for the PrimitiveLayers server.
package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
)

// Config holds all application configuration.
type Config struct {
	Port         int    `json:"port"`
	Host         string `json:"host"`
	DatabaseURL  string `json:"database_url"`
	LogLevel     string `json:"log_level"`
	Environment  string `json:"environment"`
	OTelEndpoint string `json:"otel_endpoint,omitempty"`
}

// Load reads configuration from environment variables with sensible defaults.
func Load() *Config {
	cfg := &Config{
		Port:         envInt("PL_PORT", 8080),
		Host:         envStr("PL_HOST", "0.0.0.0"),
		DatabaseURL:  envStr("PL_DATABASE_URL", ""),
		LogLevel:     envStr("PL_LOG_LEVEL", "info"),
		Environment:  envStr("PL_ENV", "development"),
		OTelEndpoint: envStr("PL_OTEL_ENDPOINT", ""),
	}
	if err := cfg.Validate(); err != nil {
		log.Printf("config validation error: %v", err)
	}
	return cfg
}

// Addr returns the listen address string.
func (c *Config) Addr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// Validate checks configuration values and returns an error for invalid settings.
func (c *Config) Validate() error {
	if v := os.Getenv("PL_PORT"); v != "" {
		if _, err := strconv.Atoi(v); err != nil {
			return fmt.Errorf("PL_PORT=%q is not a valid integer", v)
		}
	}

	if c.Port < 1 || c.Port > 65535 {
		log.Printf("Warning: PL_PORT=%d is out of range (1-65535), using default 8080", c.Port)
		c.Port = 8080
	}

	validLogLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
	if !validLogLevels[c.LogLevel] {
		log.Printf("Warning: PL_LOG_LEVEL=%q is not valid (debug, info, warn, error), using default \"info\"", c.LogLevel)
		c.LogLevel = "info"
	}

	validEnvs := map[string]bool{"development": true, "staging": true, "production": true}
	if !validEnvs[c.Environment] {
		log.Printf("Warning: PL_ENV=%q is not valid (development, staging, production), using default \"development\"", c.Environment)
		c.Environment = "development"
	}

	return nil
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
