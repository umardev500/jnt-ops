package user

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/module"
	"github.com/umardev500/jnt-ops/internal/module/auth"
	"github.com/umardev500/jnt-ops/internal/platform/pagination"
	"github.com/umardev500/jnt-ops/internal/platform/upload"
)

type Handler struct {
	service *Service
}

const maxUserImportBytes = 5 << 20

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router fiber.Router, guard module.Guard) {
	router.Get("/hello", h.Hello)
	router.Get("/users/me", h.GetOwnProfile)
	router.Put("/users/me/profile", h.UpdateOwnProfile)
	router.Put("/users/me/password", h.ChangeOwnPassword)
	router.Put("/users/me/avatar", h.UploadOwnAvatar)
	router.Get("/users", guard("users", "read"), h.List)
	router.Get("/users/:id", guard("users", "read"), h.Get)
	router.Post("/users/import", guard("users", "create"), h.ImportCSV)
	router.Post("/users", guard("users", "create"), h.Create)
	router.Put("/users/:id", guard("users", "update"), h.Update)
	router.Patch("/users/:id", guard("users", "update"), h.Patch)
	router.Delete("/users/:id", guard("users", "delete"), h.Delete)
	router.Delete("/users/:id/hard", guard("users", "hard_delete"), h.HardDelete)
	router.Patch("/users/:id/restore", guard("users", "update"), h.Restore)
}

func (h *Handler) GetOwnProfile(c fiber.Ctx) error {
	claims, ok := auth.ClaimsFromContext(c)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "authentication is required")
	}
	profile, err := h.service.Get(c.Context(), claims.UserID)
	if err != nil {
		return userError(err, "failed to get profile")
	}
	return c.JSON(profile)
}

func (h *Handler) UpdateOwnProfile(c fiber.Ctx) error {
	claims, ok := auth.ClaimsFromContext(c)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "authentication is required")
	}
	var input ProfileInput
	if err := decodeBody(c, &input); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	profile, err := h.service.UpdateProfile(c.Context(), claims.UserID, input)
	if err != nil {
		return userError(err, "failed to update profile")
	}
	return c.JSON(profile)
}

func (h *Handler) ChangeOwnPassword(c fiber.Ctx) error {
	claims, ok := auth.ClaimsFromContext(c)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "authentication is required")
	}
	var input ChangePasswordInput
	if err := decodeBody(c, &input); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	if err := h.service.ChangePassword(c.Context(), claims.UserID, input); err != nil {
		return userError(err, "failed to change password")
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) UploadOwnAvatar(c fiber.Ctx) error {
	claims, ok := auth.ClaimsFromContext(c)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "authentication is required")
	}
	fileHeader, err := c.FormFile("avatar")
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "multipart file field 'avatar' is required")
	}
	if fileHeader.Size > upload.MaxAvatarSize {
		return fiber.NewError(fiber.StatusBadRequest, upload.ErrInvalidImage.Error())
	}
	file, err := fileHeader.Open()
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "unable to read uploaded avatar")
	}
	defer file.Close()
	profile, err := h.service.UploadAvatar(c.Context(), claims.UserID, file)
	if err != nil {
		return userError(err, "failed to upload profile picture")
	}
	return c.JSON(profile)
}

func (h *Handler) Hello(c fiber.Ctx) error {
	message, err := h.service.Hello(c.Context())
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to create greeting")
	}
	return c.JSON(fiber.Map{"message": message})
}

func (h *Handler) List(c fiber.Ctx) error {
	page, err := pagination.Parse(c.Query("limit"), c.Query("cursor"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	page.Search, err = pagination.ParseSearch(c.Query("q"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	filters := ListFilters{}
	if value := c.Query("deleted"); value != "" {
		deleted, parseErr := strconv.ParseBool(value)
		if parseErr != nil {
			return fiber.NewError(fiber.StatusBadRequest, "deleted must be true or false")
		}
		filters.Deleted = &deleted
	}
	if value := c.Query("role_id"); value != "" {
		filters.RoleID, err = strconv.Atoi(value)
		if err != nil || filters.RoleID <= 0 {
			return fiber.NewError(fiber.StatusBadRequest, "role_id must be a positive integer")
		}
	}
	users, err := h.service.List(c.Context(), page, filters)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to list users")
	}
	return c.JSON(users)
}

func (h *Handler) Get(c fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return err
	}
	user, err := h.service.Get(c.Context(), id)
	if err != nil {
		return userError(err, "failed to get user")
	}
	return c.JSON(user)
}

func (h *Handler) Create(c fiber.Ctx) error {
	var input UserInput
	if err := decodeBody(c, &input); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	user, err := h.service.Create(c.Context(), input)
	if err != nil {
		return userError(err, "failed to create user")
	}
	return c.Status(fiber.StatusCreated).JSON(user)
}

func (h *Handler) ImportCSV(c fiber.Ctx) error {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "multipart file field 'file' is required")
	}
	if fileHeader.Size > maxUserImportBytes {
		return fiber.NewError(fiber.StatusBadRequest, "CSV file must be 5 MB or smaller")
	}
	file, err := fileHeader.Open()
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "unable to read CSV file")
	}
	defer file.Close()

	rows, err := parseUserCSV(file)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	result, err := h.service.Import(c.Context(), rows)
	if err != nil {
		return userError(err, "failed to import users from CSV")
	}
	return c.Status(fiber.StatusCreated).JSON(result)
}

func (h *Handler) Update(c fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return err
	}
	var input UserInput
	if err := decodeBody(c, &input); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	user, err := h.service.Update(c.Context(), id, input)
	if err != nil {
		return userError(err, "failed to update user")
	}
	return c.JSON(user)
}

func (h *Handler) Patch(c fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return err
	}
	var input PatchInput
	if err := decodeBody(c, &input); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	user, err := h.service.Patch(c.Context(), id, input)
	if err != nil {
		return userError(err, "failed to patch user")
	}
	return c.JSON(user)
}

func (h *Handler) Delete(c fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return err
	}
	claims, ok := auth.ClaimsFromContext(c)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "authentication is required")
	}
	if err := h.service.Delete(c.Context(), id, claims.UserID); err != nil {
		return userError(err, "failed to delete user")
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) HardDelete(c fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return err
	}
	if err := h.service.HardDelete(c.Context(), id); err != nil {
		return userError(err, "failed to permanently delete user")
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) Restore(c fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return err
	}
	item, err := h.service.Restore(c.Context(), id)
	if err != nil {
		return userError(err, "failed to restore user")
	}
	return c.JSON(item)
}

func parseID(value string) (int, error) {
	id, err := strconv.Atoi(value)
	if err != nil || id <= 0 {
		return 0, fiber.NewError(fiber.StatusBadRequest, "user id must be a positive integer")
	}
	return id, nil
}

func decodeBody(c fiber.Ctx, destination any) error {
	decoder := json.NewDecoder(bytes.NewReader(c.Body()))
	decoder.DisallowUnknownFields()
	return decoder.Decode(destination)
}

func userError(err error, message string) error {
	switch {
	case errors.Is(err, ErrInvalidCurrentPassword):
		return fiber.NewError(fiber.StatusUnauthorized, err.Error())
	case errors.Is(err, ErrInvalidInput):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	case errors.Is(err, ErrInvalidCSV):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	case errors.Is(err, upload.ErrInvalidImage):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	case ent.IsNotFound(err):
		return fiber.NewError(fiber.StatusNotFound, "user not found")
	case ent.IsConstraintError(err):
		constraint := strings.ToLower(err.Error())
		switch {
		case strings.Contains(constraint, "username"):
			return fiber.NewError(fiber.StatusConflict, "username already exists")
		case strings.Contains(constraint, "email"):
			return fiber.NewError(fiber.StatusConflict, "email already exists")
		default:
			return fiber.NewError(fiber.StatusConflict, "username or email already exists")
		}
	default:
		return fiber.NewError(fiber.StatusInternalServerError, message)
	}
}
