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
	router.Post("/auth/refresh", h.Refresh)
}

func (h *Handler) Refresh(c fiber.Ctx) error {
	var input RefreshInput
	decoder := json.NewDecoder(bytes.NewReader(c.Body()))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || input.RefreshToken == "" {
		return fiber.NewError(fiber.StatusBadRequest, "refresh_token is required")
	}
	token, err := h.service.Refresh(c.Context(), input.RefreshToken)
	if err != nil {
		if errors.Is(err, ErrInvalidToken) {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid or expired refresh token")
		}
		return fiber.NewError(fiber.StatusInternalServerError, "failed to refresh token")
	}
	return c.JSON(token)
}

func (h *Handler) RegisterProtectedRoutes(router fiber.Router) {
	router.Get("/auth/me", h.Me)
}

func (h *Handler) Me(c fiber.Ctx) error {
	claims, ok := ClaimsFromContext(c)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "authentication is required")
	}
	currentUser, err := h.service.CurrentUser(c.Context(), claims.UserID)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return fiber.NewError(fiber.StatusUnauthorized, "authenticated user no longer exists")
		}
		return fiber.NewError(fiber.StatusInternalServerError, "failed to load current user")
	}
	return c.JSON(currentUser)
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
