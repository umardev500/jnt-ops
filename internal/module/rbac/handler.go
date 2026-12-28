package rbac

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/module"
	"github.com/umardev500/jnt-ops/internal/module/auth"
	"github.com/umardev500/jnt-ops/internal/platform/pagination"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router fiber.Router, guard module.Guard) {
	rbac := router.Group("/rbac")
	manage := guard("rbac", "manage")
	rbac.Get("/permissions", manage, h.ListPermissions)
	rbac.Get("/features", manage, h.ListFeatures)
	rbac.Patch("/features/:id", manage, h.SetFeatureEnabled)
	rbac.Get("/roles", manage, h.ListRoles)
	rbac.Get("/roles/:id", manage, h.GetRole)
	rbac.Post("/roles", manage, h.CreateRole)
	rbac.Put("/roles/:id", manage, h.UpdateRole)
	rbac.Put("/roles/:id/permissions", manage, h.SetRolePermissions)
	rbac.Patch("/roles/:id/restore", manage, h.RestoreRole)
	rbac.Delete("/roles/:id/hard", guard("rbac", "hard_delete"), h.HardDeleteRole)
	rbac.Delete("/roles/:id", manage, h.DeleteRole)
	rbac.Put("/users/:id/roles", manage, h.SetUserRoles)
}

func (h *Handler) ListPermissions(c fiber.Ctx) error {
	permissions, err := h.service.ListPermissionKeys(c.Context())
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to list RBAC permissions")
	}
	return c.JSON(permissions)
}

func (h *Handler) ListFeatures(c fiber.Ctx) error {
	page, err := pagination.Parse(c.Query("limit"), c.Query("cursor"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	page.Search, err = pagination.ParseSearch(c.Query("q"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	var enabled *bool
	if value := c.Query("enabled"); value != "" {
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "enabled must be true or false")
		}
		enabled = &parsed
	}
	features, err := h.service.ListFeatures(c.Context(), page, enabled)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to list RBAC features")
	}
	return c.JSON(features)
}

func (h *Handler) SetFeatureEnabled(c fiber.Ctx) error {
	id, err := parseID(c.Params("id"), "feature")
	if err != nil {
		return err
	}

	var request struct {
		Enabled *bool `json:"enabled"`
	}
	if err := decodeBody(c, &request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	if request.Enabled == nil {
		return fiber.NewError(fiber.StatusBadRequest, "enabled is required")
	}

	feature, err := h.service.SetFeatureEnabled(c.Context(), id, *request.Enabled)
	if err != nil {
		return rbacError(err, "failed to update feature")
	}
	return c.JSON(feature)
}

func (h *Handler) ListRoles(c fiber.Ctx) error {
	page, err := pagination.Parse(c.Query("limit"), c.Query("cursor"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	page.Search, err = pagination.ParseSearch(c.Query("q"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	includePermissions := true
	if value := c.Query("include_permissions"); value != "" {
		includePermissions, err = strconv.ParseBool(value)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "include_permissions must be true or false")
		}
	}
	deleted := false
	if value := c.Query("deleted"); value != "" {
		deleted, err = strconv.ParseBool(value)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "deleted must be true or false")
		}
	}
	roles, err := h.service.ListRoles(c.Context(), page, includePermissions, deleted)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to list RBAC roles")
	}
	return c.JSON(roles)
}

func (h *Handler) GetRole(c fiber.Ctx) error {
	id, err := parseID(c.Params("id"), "role")
	if err != nil {
		return err
	}

	role, err := h.service.GetRole(c.Context(), id)
	if err != nil {
		return rbacError(err, "failed to get RBAC role")
	}
	return c.JSON(role)
}

func (h *Handler) CreateRole(c fiber.Ctx) error {
	var request RoleInput
	if err := decodeBody(c, &request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}

	role, err := h.service.CreateRole(c.Context(), request)
	if err != nil {
		return rbacError(err, "failed to create RBAC role")
	}
	return c.Status(fiber.StatusCreated).JSON(role)
}

func (h *Handler) UpdateRole(c fiber.Ctx) error {
	id, err := parseID(c.Params("id"), "role")
	if err != nil {
		return err
	}

	var request RoleInput
	if err := decodeBody(c, &request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}

	role, err := h.service.UpdateRole(c.Context(), id, request)
	if err != nil {
		return rbacError(err, "failed to update RBAC role")
	}
	return c.JSON(role)
}

func (h *Handler) SetRolePermissions(c fiber.Ctx) error {
	id, err := parseID(c.Params("id"), "role")
	if err != nil {
		return err
	}

	var request struct {
		PermissionIDs *[]int `json:"permission_ids"`
	}
	if err := decodeBody(c, &request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	if request.PermissionIDs == nil {
		return fiber.NewError(fiber.StatusBadRequest, "permission_ids is required")
	}

	role, err := h.service.SetRolePermissions(c.Context(), id, *request.PermissionIDs)
	if err != nil {
		return rbacError(err, "failed to assign permissions to RBAC role")
	}
	return c.JSON(role)
}

func (h *Handler) DeleteRole(c fiber.Ctx) error {
	id, err := parseID(c.Params("id"), "role")
	if err != nil {
		return err
	}
	claims, ok := auth.ClaimsFromContext(c)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "missing or invalid bearer token")
	}
	if err := h.service.DeleteRole(c.Context(), id, claims.UserID); err != nil {
		return rbacError(err, "failed to delete RBAC role")
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) HardDeleteRole(c fiber.Ctx) error {
	id, err := parseID(c.Params("id"), "role")
	if err != nil {
		return err
	}
	if err := h.service.HardDeleteRole(c.Context(), id); err != nil {
		return rbacError(err, "failed to hard delete RBAC role")
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) RestoreRole(c fiber.Ctx) error {
	id, err := parseID(c.Params("id"), "role")
	if err != nil {
		return err
	}
	role, err := h.service.RestoreRole(c.Context(), id)
	if err != nil {
		return rbacError(err, "failed to restore RBAC role")
	}
	return c.JSON(role)
}

func (h *Handler) SetUserRoles(c fiber.Ctx) error {
	userID, err := parseID(c.Params("id"), "user")
	if err != nil {
		return err
	}

	var request struct {
		RoleIDs *[]int `json:"role_ids"`
	}
	if err := decodeBody(c, &request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	if request.RoleIDs == nil {
		return fiber.NewError(fiber.StatusBadRequest, "role_ids is required")
	}

	roles, err := h.service.SetUserRoles(c.Context(), userID, *request.RoleIDs)
	if err != nil {
		return rbacError(err, "failed to assign roles to user")
	}
	return c.JSON(fiber.Map{
		"user_id": userID,
		"roles":   roles,
	})
}

func parseID(value, entity string) (int, error) {
	id, err := strconv.Atoi(value)
	if err != nil || id <= 0 {
		return 0, fiber.NewError(fiber.StatusBadRequest, entity+" id must be a positive integer")
	}
	return id, nil
}

func decodeBody(c fiber.Ctx, destination any) error {
	decoder := json.NewDecoder(bytes.NewReader(c.Body()))
	decoder.DisallowUnknownFields()
	return decoder.Decode(destination)
}

func rbacError(err error, message string) error {
	switch {
	case errors.Is(err, ErrInvalidInput), errors.Is(err, ErrPermissionNotFound), errors.Is(err, ErrRoleNotFound):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	case ent.IsNotFound(err):
		return fiber.NewError(fiber.StatusNotFound, "RBAC resource not found")
	case ent.IsConstraintError(err):
		return fiber.NewError(fiber.StatusConflict, "RBAC resource conflicts with an existing record")
	default:
		return fiber.NewError(fiber.StatusInternalServerError, message)
	}
}
