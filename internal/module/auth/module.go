package auth

import (
	"github.com/gofiber/fiber/v3"
	"github.com/umardev500/jnt-ops/internal/module"
)

type Module struct {
	handler *Handler
}

func NewModule(handler *Handler) *Module {
	return &Module{handler: handler}
}

func (m *Module) RegisterPublicRoutes(router fiber.Router) {
	m.handler.RegisterRoutes(router)
}

func (m *Module) RegisterProtectedRoutes(router fiber.Router) {
	m.handler.RegisterProtectedRoutes(router)
}

func (m *Module) Middleware() fiber.Handler {
	return m.handler.service.Middleware()
}

func (m *Module) Guard(featureName, permissionName string) fiber.Handler {
	return m.handler.service.Guard(featureName, permissionName)
}

var _ module.Guard = (*Module)(nil).Guard
