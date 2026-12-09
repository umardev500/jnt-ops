package overview

import (
	"github.com/gofiber/fiber/v3"
	"github.com/umardev500/jnt-ops/internal/module"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router fiber.Router, guard module.Guard) {
	router.Get("/overview", guard("dashboard", "read"), h.Get)
}

func (h *Handler) Get(c fiber.Ctx) error {
	result, err := h.service.Get(c.Context())
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to load dashboard overview")
	}
	return c.JSON(result)
}
