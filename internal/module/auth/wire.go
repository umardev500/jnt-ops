package auth

import (
	"github.com/google/wire"
	"github.com/umardev500/jnt-ops/internal/config"
)

func ProvideConfig(cfg *config.Config) config.AuthConfig {
	return cfg.Auth
}

var ProviderSet = wire.NewSet(ProvideConfig, NewRepository, NewSessionStore, NewService, NewHandler, NewModule)
