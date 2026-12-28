package config

import "time"

type Config struct {
	App   AppConfig
	DB    DatabaseConfig
	Redis RedisConfig
	Auth  AuthConfig
}

type AuthConfig struct {
	JWTSecret               string
	JWTIssuer               string
	TokenTTL                time.Duration
	RefreshTokenTTL         time.Duration
	DevUserPassword         string
	SingleSessionPerUser    bool
}

type RedisConfig struct {
	Address  string
	Password string
	DB       int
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
