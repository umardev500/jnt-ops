package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

func Load() (*Config, error) {
	// Load .env for local development
	// Existing system environment variables take precedence.
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("load .env: %w", err)
	}

	singleSessionPerUser, err := getBoolEnv("AUTH_SINGLE_SESSION_PER_USER", false)
	if err != nil {
		return nil, err
	}
	redisDB, err := getIntEnv("REDIS_DB", 0)
	if err != nil {
		return nil, err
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
		Redis: RedisConfig{
			Address:  getEnv("REDIS_ADDR", "localhost:6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       redisDB,
		},
		Auth: AuthConfig{
			JWTSecret:               getEnv("AUTH_JWT_SECRET", "development-only-secret-change-before-deploy"),
			JWTIssuer:               getEnv("AUTH_JWT_ISSUER", "jnt-ops"),
			TokenTTL:                getDurationEnv("AUTH_TOKEN_TTL", 60*time.Minute),
			RefreshTokenTTL:         getDurationEnv("AUTH_REFRESH_TOKEN_TTL", 30*24*time.Hour),
			DevUserPassword:         getEnv("AUTH_DEV_USER_PASSWORD", "dev-password-change-me"),
			SingleSessionPerUser: singleSessionPerUser,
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
	if c.Auth.RefreshTokenTTL <= 0 {
		return fmt.Errorf("AUTH_REFRESH_TOKEN_TTL must be positive")
	}
	if c.Redis.DB < 0 {
		return fmt.Errorf("REDIS_DB cannot be negative")
	}
	if strings.TrimSpace(c.Redis.Address) == "" {
		return fmt.Errorf("REDIS_ADDR is required")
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

func getBoolEnv(key string, fallback bool) (bool, error) {
	value, exists := os.LookupEnv(key)
	if !exists || value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s must be true or false", key)
	}
	return parsed, nil
}

func getIntEnv(key string, fallback int) (int, error) {
	value, exists := os.LookupEnv(key)
	if !exists || value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", key)
	}
	return parsed, nil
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
