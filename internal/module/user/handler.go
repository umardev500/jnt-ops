package user

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/platform/pagination"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router fiber.Router, guard func(string, string) fiber.Handler) {
	router.Get("/hello", h.Hello)
	router.Get("/users", guard("users", "read"), h.List)
	router.Get("/users/:id", guard("users", "read"), h.Get)
	router.Post("/users", guard("users", "create"), h.Create)
	router.Put("/users/:id", guard("users", "update"), h.Update)
	router.Delete("/users/:id", guard("users", "delete"), h.Delete)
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
	users, err := h.service.List(c.Context(), page)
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

func (h *Handler) Delete(c fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return err
	}
	if err := h.service.Delete(c.Context(), id); err != nil {
		return userError(err, "failed to delete user")
	}
	return c.SendStatus(fiber.StatusNoContent)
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
	case errors.Is(err, ErrInvalidInput):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	case ent.IsNotFound(err):
		return fiber.NewError(fiber.StatusNotFound, "user not found")
	case ent.IsConstraintError(err):
		return fiber.NewError(fiber.StatusConflict, "email already exists")
	default:
		return fiber.NewError(fiber.StatusInternalServerError, message)
	}
}
