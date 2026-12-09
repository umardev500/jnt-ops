package overview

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

func (m *Module) RegisterRoutes(router fiber.Router, guard module.Guard) {
	m.handler.RegisterRoutes(router, guard)
}

var _ module.Module = (*Module)(nil)
