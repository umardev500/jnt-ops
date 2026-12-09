package config

import "time"

type Config struct {
	App  AppConfig
	DB   DatabaseConfig
	Auth AuthConfig
}

type AuthConfig struct {
	JWTSecret       string
	JWTIssuer       string
	TokenTTL        time.Duration
	DevUserPassword string
}

type AppConfig struct {
	Name string
	Port string
	Env  string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}
