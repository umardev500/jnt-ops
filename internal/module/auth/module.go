package auth

import (
	"github.com/gofiber/fiber/v3"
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

func (m *Module) Middleware() fiber.Handler {
	return m.handler.service.Middleware()
}
