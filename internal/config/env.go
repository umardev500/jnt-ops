package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

func Load() (*Config, error) {
	// Load .env for local development
	// Existing system environment variables take precedence.
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("load .env: %w", err)
	}

	cfg := &Config{
		App: AppConfig{
			Name: getEnv("APP_NAME", "jnt-ops"),
			Port: getEnv("APP_PORT", "3001"),
			Env:  getEnv("APP_ENV", "development"),
		},
		DB: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "umardev"),
			Name:     getEnv("DB_NAME", "jnt_ops"),
			SSLMode:  getEnv("DB_SSL_MODE", "disable"),
		},
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists && value != "" {
		return value
	}

	return fallback
}

func (c *Config) Validate() error {
	if err := validatePort("APP_PORT", c.App.Port); err != nil {
		return err
	}

	if c.DB.Host == "" {
		return fmt.Errorf("DB_HOST is required")
	}

	if c.DB.User == "" {
		return fmt.Errorf("DB_USER is required")
	}

	if c.DB.Name == "" {
		return fmt.Errorf("DB_NAME is required")
	}
	if err := validatePort("DB_PORT", c.DB.Port); err != nil {
		return err
	}

	switch c.DB.SSLMode {
	case "disable", "allow", "prefer", "require", "verify-ca", "verify-full":
	default:
		return fmt.Errorf("DB_SSL_MODE has unsupported value %q", c.DB.SSLMode)
	}

	return nil
}

func validatePort(name, value string) error {
	port, err := strconv.Atoi(value)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("%s must be a port number between 1 and 65535", name)
	}
	return nil
}
