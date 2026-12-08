package user

import (
	"github.com/gofiber/fiber/v3"
	"github.com/umardev500/jnt-ops/internal/module"
)

type Module struct {
	Handler *Handler
}

func NewModule(h *Handler) *Module {
	return &Module{
		Handler: h,
	}
}

func (m *Module) RegisterRoutes(router fiber.Router) {
	// Register user routes here
}

var _ module.Module = (*Module)(nil)
