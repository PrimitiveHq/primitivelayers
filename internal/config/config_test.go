package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoad_Defaults(t *testing.T) {
	// Clear all PL_ env vars
	for _, key := range []string{"PL_PORT", "PL_HOST", "PL_DATABASE_URL", "PL_LOG_LEVEL", "PL_ENV"} {
		t.Setenv(key, "")
		os.Unsetenv(key)
	}

	cfg := Load()
	assert.Equal(t, 8080, cfg.Port)
	assert.Equal(t, "0.0.0.0", cfg.Host)
	assert.Equal(t, "", cfg.DatabaseURL)
	assert.Equal(t, "info", cfg.LogLevel)
	assert.Equal(t, "development", cfg.Environment)
}

func TestLoad_FromEnv(t *testing.T) {
	t.Setenv("PL_PORT", "9090")
	t.Setenv("PL_HOST", "127.0.0.1")
	t.Setenv("PL_DATABASE_URL", "postgres://localhost/test")
	t.Setenv("PL_LOG_LEVEL", "debug")
	t.Setenv("PL_ENV", "production")

	cfg := Load()
	assert.Equal(t, 9090, cfg.Port)
	assert.Equal(t, "127.0.0.1", cfg.Host)
	assert.Equal(t, "postgres://localhost/test", cfg.DatabaseURL)
	assert.Equal(t, "debug", cfg.LogLevel)
	assert.Equal(t, "production", cfg.Environment)
}

func TestAddr(t *testing.T) {
	cfg := &Config{Host: "localhost", Port: 3000}
	assert.Equal(t, "localhost:3000", cfg.Addr())
}

func TestValidate_InvalidPort(t *testing.T) {
	cfg := &Config{Port: 0, LogLevel: "info", Environment: "development"}
	err := cfg.Validate()
	assert.NoError(t, err)
	assert.Equal(t, 8080, cfg.Port)
}

func TestValidate_PortTooHigh(t *testing.T) {
	cfg := &Config{Port: 70000, LogLevel: "info", Environment: "development"}
	err := cfg.Validate()
	assert.NoError(t, err)
	assert.Equal(t, 8080, cfg.Port)
}

func TestValidate_InvalidLogLevel(t *testing.T) {
	cfg := &Config{Port: 8080, LogLevel: "verbose", Environment: "development"}
	err := cfg.Validate()
	assert.NoError(t, err)
	assert.Equal(t, "info", cfg.LogLevel)
}

func TestValidate_InvalidEnvironment(t *testing.T) {
	cfg := &Config{Port: 8080, LogLevel: "info", Environment: "test"}
	err := cfg.Validate()
	assert.NoError(t, err)
	assert.Equal(t, "development", cfg.Environment)
}

func TestValidate_ValidSettings(t *testing.T) {
	cfg := &Config{Port: 3000, LogLevel: "warn", Environment: "staging"}
	err := cfg.Validate()
	assert.NoError(t, err)
	assert.Equal(t, 3000, cfg.Port)
	assert.Equal(t, "warn", cfg.LogLevel)
	assert.Equal(t, "staging", cfg.Environment)
}

func TestValidate_InvalidPortEnv(t *testing.T) {
	t.Setenv("PL_PORT", "notanumber")
	cfg := &Config{Port: 8080, LogLevel: "info", Environment: "development"}
	err := cfg.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not a valid integer")
}

func TestEnvInt_ValidValue(t *testing.T) {
	t.Setenv("TEST_INT", "42")
	assert.Equal(t, 42, envInt("TEST_INT", 0))
}

func TestEnvInt_InvalidValue(t *testing.T) {
	t.Setenv("TEST_INT", "notanumber")
	assert.Equal(t, 99, envInt("TEST_INT", 99))
}

func TestEnvInt_Unset(t *testing.T) {
	os.Unsetenv("TEST_INT_UNSET")
	assert.Equal(t, 55, envInt("TEST_INT_UNSET", 55))
}

func TestEnvStr_Set(t *testing.T) {
	t.Setenv("TEST_STR", "hello")
	assert.Equal(t, "hello", envStr("TEST_STR", "default"))
}

func TestEnvStr_Unset(t *testing.T) {
	os.Unsetenv("TEST_STR_UNSET")
	assert.Equal(t, "fallback", envStr("TEST_STR_UNSET", "fallback"))
}
