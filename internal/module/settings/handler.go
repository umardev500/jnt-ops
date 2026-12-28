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
	router.Get("/settings", guard("auth", "manage"), h.List)
	router.Get("/settings/session-policy", guard("auth", "manage"), h.GetSessionPolicy)
	router.Put("/settings/session-policy", guard("auth", "manage"), h.UpdateSessionPolicy)
	router.Put("/settings/auth/:name", guard("auth", "manage"), h.UpdateAuthBoolean)
	router.Put("/settings/scanners/:name", guard("scanners", "update"), h.UpdateScannerBoolean)
}

func (h *Handler) List(c fiber.Ctx) error {
	settings, err := h.service.List(c.Context())
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to list settings")
	}
	return c.JSON(settings)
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

func (h *Handler) UpdateAuthBoolean(c fiber.Ctx) error {
	return h.updateBoolean(c, "auth")
}

func (h *Handler) UpdateScannerBoolean(c fiber.Ctx) error {
	return h.updateBoolean(c, "scanners")
}

func (h *Handler) updateBoolean(c fiber.Ctx, category string) error {
	var input UpdateBooleanSettingInput
	decoder := json.NewDecoder(bytes.NewReader(c.Body()))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || input.Value == nil {
		return fiber.NewError(fiber.StatusBadRequest, "value must be a boolean")
	}
	claims, ok := auth.ClaimsFromContext(c)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "authentication is required")
	}
	key := category + "." + c.Params("name")
	setting, err := h.service.UpdateBoolean(c.Context(), key, *input.Value, claims.UserID)
	if errors.Is(err, ErrSettingNotFound) {
		return fiber.NewError(fiber.StatusNotFound, "setting not found")
	}
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to update setting")
	}
	return c.JSON(setting)
}
