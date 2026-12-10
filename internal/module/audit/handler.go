package audit

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/umardev500/jnt-ops/internal/module"
	"github.com/umardev500/jnt-ops/internal/platform/pagination"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router fiber.Router, guard module.Guard) {
	router.Get("/audit-logs", guard("audit", "read"), h.List)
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
	filters := Filters{
		Resource: strings.TrimSpace(c.Query("resource")),
		Action:   strings.TrimSpace(c.Query("action")),
	}
	if filters.Resource != "" && len(filters.Resource) > 100 || filters.Action != "" && len(filters.Action) > 100 {
		return fiber.NewError(fiber.StatusBadRequest, "resource and action filters must be 100 characters or fewer")
	}
	if value := c.Query("actor_id"); value != "" {
		filters.ActorID, err = parsePositiveInt(value, "actor_id")
		if err != nil {
			return err
		}
	}
	if value := c.Query("status_code"); value != "" {
		filters.StatusCode, err = strconv.Atoi(value)
		if err != nil || filters.StatusCode < 100 || filters.StatusCode > 599 {
			return fiber.NewError(fiber.StatusBadRequest, "status_code must be between 100 and 599")
		}
	}
	events, err := h.service.List(c.Context(), page, filters)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to list audit logs")
	}
	return c.JSON(events)
}

func parsePositiveInt(value, name string) (int, error) {
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return 0, fiber.NewError(fiber.StatusBadRequest, name+" must be a positive integer")
	}
	return parsed, nil
}
