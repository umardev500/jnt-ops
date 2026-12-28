package settings

import (
	"bytes"
	"encoding/json"
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/umardev500/jnt-ops/internal/module"
	"github.com/umardev500/jnt-ops/internal/module/auth"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) RegisterRoutes(router fiber.Router, guard module.Guard) {
	router.Get("/settings/session-policy", guard("settings", "manage"), h.GetSessionPolicy)
	router.Put("/settings/session-policy", guard("settings", "manage"), h.UpdateSessionPolicy)
}

func (h *Handler) GetSessionPolicy(c fiber.Ctx) error {
	policy, err := h.service.GetSessionPolicy(c.Context())
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to load session policy")
	}
	return c.JSON(policy)
}

func (h *Handler) UpdateSessionPolicy(c fiber.Ctx) error {
	var input UpdateSessionPolicyInput
	decoder := json.NewDecoder(bytes.NewReader(c.Body()))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "single_session_per_user must be a boolean")
	}
	claims, ok := auth.ClaimsFromContext(c)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "authentication is required")
	}
	policy, err := h.service.UpdateSessionPolicy(c.Context(), input, claims.UserID)
	if err != nil {
		if errors.Is(err, ErrSettingNotFound) {
			return fiber.NewError(fiber.StatusNotFound, "session policy not found")
		}
		return fiber.NewError(fiber.StatusInternalServerError, "failed to update session policy")
	}
	return c.JSON(policy)
}
