package auth

import (
	"bytes"
	"encoding/json"
	"errors"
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

func (h *Handler) RegisterProtectedRoutes(router fiber.Router, guard module.Guard) {
	router.Get("/auth/me", h.Me)
	router.Get("/auth/me/sessions", h.ListOwnSessions)
	router.Post("/auth/logout", h.Logout)
	router.Get("/auth/sessions", guard("users", "manage_sessions"), h.ListAllSessions)
	router.Get("/auth/users/:userId/sessions", guard("users", "manage_sessions"), h.ListUserSessions)
	router.Delete("/auth/users/:userId/sessions/:sessionId", guard("users", "manage_sessions"), h.ForceLogout)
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

	token, err := h.service.Login(c.Context(), input.Username, input.Password, c.IP(), c.Get(fiber.HeaderUserAgent))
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

func (h *Handler) Logout(c fiber.Ctx) error {
	claims, ok := ClaimsFromContext(c)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "authentication is required")
	}
	if err := h.service.Logout(c.Context(), claims); err != nil {
		return sessionError(err, "failed to log out")
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) ListOwnSessions(c fiber.Ctx) error {
	claims, ok := ClaimsFromContext(c)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "authentication is required")
	}
	return h.listSessions(c, claims.UserID)
}

func (h *Handler) ListUserSessions(c fiber.Ctx) error {
	userID, err := parseSessionUserID(c.Params("userId"))
	if err != nil {
		return err
	}
	return h.listSessions(c, userID)
}

func (h *Handler) ListAllSessions(c fiber.Ctx) error {
	userID := 0
	if value := c.Query("user_id"); value != "" {
		parsed, err := parseSessionUserID(value)
		if err != nil {
			return err
		}
		userID = parsed
	}
	return h.listSessions(c, userID)
}

func (h *Handler) listSessions(c fiber.Ctx, userID int) error {
	page, err := pagination.Parse(c.Query("limit"), c.Query("cursor"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	filters := SessionFilters{Query: strings.TrimSpace(c.Query("q"))}
	if len(filters.Query) > 100 {
		return fiber.NewError(fiber.StatusBadRequest, "q must be 100 characters or fewer")
	}
	if value := c.Query("active"); value != "" {
		active, err := strconv.ParseBool(value)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "active must be true or false")
		}
		filters.Active = &active
	}
	sessions, err := h.service.ListSessions(c.Context(), userID, page, filters)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to list login sessions")
	}
	return c.JSON(sessions)
}

func (h *Handler) ForceLogout(c fiber.Ctx) error {
	userID, err := parseSessionUserID(c.Params("userId"))
	if err != nil {
		return err
	}
	claims, ok := ClaimsFromContext(c)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "authentication is required")
	}
	if err := h.service.ForceLogout(c.Context(), userID, claims.UserID, c.Params("sessionId")); err != nil {
		return sessionError(err, "failed to force user logout")
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func parseSessionUserID(value string) (int, error) {
	userID, err := strconv.Atoi(value)
	if err != nil || userID <= 0 {
		return 0, fiber.NewError(fiber.StatusBadRequest, "user id must be a positive integer")
	}
	return userID, nil
}

func sessionError(err error, message string) error {
	switch {
	case errors.Is(err, ErrInvalidToken):
		return fiber.NewError(fiber.StatusUnauthorized, "login session is not active")
	case errors.Is(err, ErrSessionNotFound):
		return fiber.NewError(fiber.StatusNotFound, "active login session not found")
	default:
		return fiber.NewError(fiber.StatusInternalServerError, message)
	}
}
