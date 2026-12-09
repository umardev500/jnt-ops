package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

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
		Auth: AuthConfig{
			JWTSecret:       getEnv("AUTH_JWT_SECRET", "development-only-secret-change-before-deploy"),
			JWTIssuer:       getEnv("AUTH_JWT_ISSUER", "jnt-ops"),
			TokenTTL:        getDurationEnv("AUTH_TOKEN_TTL", 15*time.Minute),
			DevUserPassword: getEnv("AUTH_DEV_USER_PASSWORD", "dev-password-change-me"),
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
	if len(c.Auth.JWTSecret) < 32 {
		return fmt.Errorf("AUTH_JWT_SECRET must be at least 32 bytes")
	}
	if c.App.Env != "development" && c.Auth.JWTSecret == "development-only-secret-change-before-deploy" {
		return fmt.Errorf("AUTH_JWT_SECRET must be set outside development")
	}
	if c.Auth.JWTIssuer == "" {
		return fmt.Errorf("AUTH_JWT_ISSUER is required")
	}
	if c.Auth.TokenTTL <= 0 {
		return fmt.Errorf("AUTH_TOKEN_TTL must be positive")
	}
	if c.App.Env == "development" && len(c.Auth.DevUserPassword) < 8 {
		return fmt.Errorf("AUTH_DEV_USER_PASSWORD must be at least 8 characters")
	}

	switch c.DB.SSLMode {
	case "disable", "allow", "prefer", "require", "verify-ca", "verify-full":
	default:
		return fmt.Errorf("DB_SSL_MODE has unsupported value %q", c.DB.SSLMode)
	}

	return nil
}

func getDurationEnv(key string, fallback time.Duration) time.Duration {
	value, exists := os.LookupEnv(key)
	if !exists || value == "" {
		return fallback
	}
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0
	}
	return duration
}

func validatePort(name, value string) error {
	port, err := strconv.Atoi(value)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("%s must be a port number between 1 and 65535", name)
	}
	return nil
}
