package auth

import (
	"context"
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"
)

type PermissionChecker interface {
	HasPermission(context.Context, int, string, string) (bool, error)
}

const claimsLocalKey = "auth.claims"

func (s *Service) Middleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		header := c.Get(fiber.HeaderAuthorization)
		if len(header) < len("Bearer ") || !strings.EqualFold(header[:len("Bearer ")], "Bearer ") {
			return fiber.NewError(fiber.StatusUnauthorized, "missing or invalid bearer token")
		}

		claims, err := s.ParseAccessToken(strings.TrimSpace(header[len("Bearer "):]))
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid or expired bearer token")
		}
		if err := s.ValidateSession(c.Context(), claims); err != nil {
			if errors.Is(err, ErrInvalidToken) {
				return fiber.NewError(fiber.StatusUnauthorized, "login session is no longer active")
			}
			return fiber.NewError(fiber.StatusServiceUnavailable, "authentication session validation is unavailable")
		}
		c.Locals(claimsLocalKey, claims)
		return c.Next()
	}
}

func (s *Service) Guard(featureName, permissionName string) fiber.Handler {
	return func(c fiber.Ctx) error {
		claims, ok := ClaimsFromContext(c)
		if !ok {
			return fiber.NewError(fiber.StatusUnauthorized, "authentication is required")
		}

		allowed, err := s.permissions.HasPermission(c.Context(), claims.UserID, featureName, permissionName)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "failed to check permissions")
		}
		if !allowed {
			return fiber.NewError(fiber.StatusForbidden, "permission denied")
		}
		return c.Next()
	}
}

func ClaimsFromContext(c fiber.Ctx) (Claims, bool) {
	claims, ok := c.Locals(claimsLocalKey).(Claims)
	return claims, ok
}
