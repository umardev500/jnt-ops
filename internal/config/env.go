package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

func Load() (*Config, error) {
	// Load .env for local development
	// Existing system environment variables take precedence.
	_ = godotenv.Load()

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
	if c.App.Port == "" {
		return fmt.Errorf("APP_PORT is required")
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

	return nil
}
