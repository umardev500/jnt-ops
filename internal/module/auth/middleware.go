package auth

import (
	"strings"

	"github.com/gofiber/fiber/v3"
)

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
		c.Locals(claimsLocalKey, claims)
		return c.Next()
	}
}

func ClaimsFromContext(c fiber.Ctx) (Claims, bool) {
	claims, ok := c.Locals(claimsLocalKey).(Claims)
	return claims, ok
}
