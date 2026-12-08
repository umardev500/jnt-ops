package user

import (
	"github.com/gofiber/fiber/v3"
	"github.com/umardev500/jnt-ops/internal/module"
)

type Module struct {
	handler *Handler
}

func NewModule(h *Handler) *Module {
	return &Module{
		handler: h,
	}
}

func (m *Module) RegisterRoutes(router fiber.Router) {
	m.handler.RegisterRoutes(router)
}

var _ module.Module = (*Module)(nil)
