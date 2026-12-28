package settings

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/wire"
	"github.com/umardev500/jnt-ops/internal/config"
	"github.com/umardev500/jnt-ops/internal/module"
)

func ProvideDefaultSessionPolicy(cfg *config.Config) bool {
	return cfg.Auth.SingleSessionPerUser
}

type Module struct {
	handler *Handler
	service *Service
}

func NewModule(handler *Handler, service *Service) *Module {
	return &Module{handler: handler, service: service}
}

func (m *Module) RegisterRoutes(router fiber.Router, guard module.Guard) {
	m.handler.RegisterRoutes(router, guard)
}

func (m *Module) Close() error { return m.service.Close() }

var ProviderSet = wire.NewSet(ProvideDefaultSessionPolicy, NewRepository, NewRedisCache, NewService, NewHandler, NewModule)

var _ module.Module = (*Module)(nil)
