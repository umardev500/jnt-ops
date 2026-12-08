package user

import "github.com/gofiber/fiber/v3"

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) RegisterRoutes(router fiber.Router) {
	router.Get("/hello", h.Hello)
}

func (h *Handler) Hello(c fiber.Ctx) error {
	message, err := h.service.Hello(c.Context())
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": message,
	})
}
