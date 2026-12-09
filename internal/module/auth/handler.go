package auth

import (
	"bytes"
	"encoding/json"
	"errors"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router fiber.Router) {
	router.Post("/auth/login", h.Login)
}

func (h *Handler) Login(c fiber.Ctx) error {
	var input LoginInput
	decoder := json.NewDecoder(bytes.NewReader(c.Body()))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}

	token, err := h.service.Login(c.Context(), input.Username, input.Password)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidLoginInput):
			return fiber.NewError(fiber.StatusBadRequest, "username and password are required")
		case errors.Is(err, ErrInvalidCredentials):
			return fiber.NewError(fiber.StatusUnauthorized, "username or password is incorrect")
		default:
			return fiber.NewError(fiber.StatusInternalServerError, "failed to authenticate")
		}
	}
	return c.JSON(token)
}
